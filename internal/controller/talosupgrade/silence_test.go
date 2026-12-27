package talosupgrade

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	tupprv1alpha1 "github.com/home-operations/tuppr/api/v1alpha1"
	"github.com/home-operations/tuppr/internal/alerting"
	"github.com/home-operations/tuppr/internal/controller/upgradeaudit"
)

type mockSilencer struct {
	ensureCalls  int
	expireCalls  int
	ensureIDs    []string
	lastMatchers []alerting.Matcher
	expiredIDs   []string
	returnIDs    []string
	ensureErr    error
	expireErr    error
}

func (m *mockSilencer) Ensure(_ context.Context, id string, matchers []alerting.Matcher, _ time.Duration, _, _ string) (string, error) {
	m.ensureCalls++
	m.ensureIDs = append(m.ensureIDs, id)
	m.lastMatchers = matchers
	if m.ensureErr != nil {
		return "", m.ensureErr
	}
	if len(m.returnIDs) > 0 {
		next := m.returnIDs[0]
		m.returnIDs = m.returnIDs[1:]
		return next, nil
	}
	return id, nil
}

func (m *mockSilencer) Expire(_ context.Context, id string, _ time.Duration) error {
	m.expireCalls++
	m.expiredIDs = append(m.expiredIDs, id)
	return m.expireErr
}

func withSilences(tu *tupprv1alpha1.TalosUpgrade) {
	tu.Spec.Silences = []tupprv1alpha1.SilenceSpec{
		{
			Matchers: []tupprv1alpha1.SilenceMatcher{
				{Name: "alertname", Value: "^(CephMonDown|CephOSDDown)$", MatchType: "=~"},
			},
		},
	}
}

const (
	testSilenceID  = "sil-1"
	testSilenceID2 = "sil-2"
)

func withHeldSilence(tu *tupprv1alpha1.TalosUpgrade) {
	tu.Status.AlertSilenceIDs = []string{testSilenceID}
}

func withSilencesSince(t time.Time) func(*tupprv1alpha1.TalosUpgrade) {
	return func(tu *tupprv1alpha1.TalosUpgrade) {
		since := metav1.NewTime(t)
		tu.Status.AlertSilencesSince = &since
	}
}

func newSilenceReconciler(t *testing.T, tu *tupprv1alpha1.TalosUpgrade, silencer alerting.Silencer) *Reconciler {
	t.Helper()
	scheme := newTestScheme()
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})
	r.Silencer = silencer
	return r
}

func TestSyncAlertSilences_NilSilencerWarnsOnce(t *testing.T) {
	tu := newTalosUpgrade("test", withSilences, withPhase(tupprv1alpha1.JobPhaseUpgrading))
	r := newSilenceReconciler(t, tu, nil)
	recorder := record.NewFakeRecorder(4)
	r.Recorder = recorder

	// The warning is latched: repeated reconciles emit it exactly once.
	r.syncAlertSilences(context.Background(), tu, false)
	r.syncAlertSilences(context.Background(), tu, false)

	events := drainEvents(recorder)
	if len(events) != 1 || !strings.Contains(events[0], "SilencesNotConfigured") {
		t.Fatalf("expected exactly one SilencesNotConfigured event, got %v", events)
	}
}

func TestSyncAlertSilences_NilSilencerClearsStaleIDs(t *testing.T) {
	// Operator redeployed without silences while a run held IDs: the silences
	// lapsed at their TTL, so the stale status entries are cleared.
	tu := newTalosUpgrade("test", withSilences,
		withPhase(tupprv1alpha1.JobPhaseUpgrading), withHeldSilence)
	r := newSilenceReconciler(t, tu, nil)

	r.syncAlertSilences(context.Background(), tu, false)

	if stored := getTalosUpgrade(t, r.Client, "test"); len(stored.Status.AlertSilenceIDs) != 0 {
		t.Fatalf("stale silence IDs not cleared: %v", stored.Status.AlertSilenceIDs)
	}
}

func drainEvents(recorder *record.FakeRecorder) []string {
	var events []string
	for {
		select {
		case e := <-recorder.Events:
			events = append(events, e)
		default:
			return events
		}
	}
}

func TestSyncAlertSilences_NoCreateDuringInitialHealthCheck(t *testing.T) {
	tu := newTalosUpgrade("test", withSilences, withPhase(tupprv1alpha1.JobPhaseHealthChecking))
	silencer := &mockSilencer{}
	r := newSilenceReconciler(t, tu, silencer)

	r.syncAlertSilences(context.Background(), tu, false)

	if silencer.ensureCalls != 0 {
		t.Fatalf("expected no silence during the initial health check, got %d Ensure calls", silencer.ensureCalls)
	}
}

func TestSyncAlertSilences_CreatesOnceInFlight(t *testing.T) {
	tu := newTalosUpgrade("test", withSilences, withPhase(tupprv1alpha1.JobPhaseUpgrading))
	silencer := &mockSilencer{returnIDs: []string{testSilenceID}}
	r := newSilenceReconciler(t, tu, silencer)

	r.syncAlertSilences(context.Background(), tu, false)

	if silencer.ensureCalls != 1 || silencer.ensureIDs[0] != "" {
		t.Fatalf("expected one create (empty id), got %d calls with ids %v", silencer.ensureCalls, silencer.ensureIDs)
	}
	if len(silencer.lastMatchers) != 1 || !silencer.lastMatchers[0].IsRegex || !silencer.lastMatchers[0].IsEqual {
		t.Fatalf("matchers not converted: %+v", silencer.lastMatchers)
	}
	stored := getTalosUpgrade(t, r.Client, "test")
	if !slices.Equal(stored.Status.AlertSilenceIDs, []string{testSilenceID}) {
		t.Fatalf("silence IDs not persisted: %v", stored.Status.AlertSilenceIDs)
	}
}

func TestSyncAlertSilences_OneLeasePerEntry(t *testing.T) {
	tu := newTalosUpgrade("test", withSilences, withPhase(tupprv1alpha1.JobPhaseUpgrading))
	tu.Spec.Silences = append(tu.Spec.Silences, tupprv1alpha1.SilenceSpec{
		Matchers: []tupprv1alpha1.SilenceMatcher{
			{Name: "namespace", Value: "rook-ceph", MatchType: "="},
		},
	})
	silencer := &mockSilencer{returnIDs: []string{testSilenceID, testSilenceID2}}
	r := newSilenceReconciler(t, tu, silencer)

	r.syncAlertSilences(context.Background(), tu, false)

	if silencer.ensureCalls != 2 {
		t.Fatalf("expected one Ensure per silences entry, got %d", silencer.ensureCalls)
	}
	stored := getTalosUpgrade(t, r.Client, "test")
	if !slices.Equal(stored.Status.AlertSilenceIDs, []string{testSilenceID, testSilenceID2}) {
		t.Fatalf("silence IDs not persisted per entry: %v", stored.Status.AlertSilenceIDs)
	}

	// Parking the run releases every lease.
	tu.Status.Phase = tupprv1alpha1.JobPhasePending
	r.syncAlertSilences(context.Background(), tu, false)
	if !slices.Equal(silencer.expiredIDs, []string{testSilenceID, testSilenceID2}) {
		t.Fatalf("expected both silences expired, got %v", silencer.expiredIDs)
	}
	if stored := getTalosUpgrade(t, r.Client, "test"); len(stored.Status.AlertSilenceIDs) != 0 || stored.Status.AlertSilencesSince != nil {
		t.Fatalf("silence IDs/since not cleared: %v / %v", stored.Status.AlertSilenceIDs, stored.Status.AlertSilencesSince)
	}
}

func TestSyncAlertSilences_ReplacedSilenceEmitsRecreatedEvent(t *testing.T) {
	// Alertmanager lost the silence (restart, lapse): Ensure mints a new ID
	// and the move is surfaced as an event.
	tu := newTalosUpgrade("test", withSilences,
		withPhase(tupprv1alpha1.JobPhaseUpgrading), withHeldSilence, withSilencesSince(time.Now()))
	silencer := &mockSilencer{returnIDs: []string{testSilenceID2}}
	r := newSilenceReconciler(t, tu, silencer)
	recorder := record.NewFakeRecorder(4)
	r.Recorder = recorder

	r.syncAlertSilences(context.Background(), tu, false)

	if !slices.Equal(tu.Status.AlertSilenceIDs, []string{testSilenceID2}) {
		t.Fatalf("replacement ID not persisted: %v", tu.Status.AlertSilenceIDs)
	}
	if events := drainEvents(recorder); len(events) != 1 || !strings.Contains(events[0], "SilenceRecreated") {
		t.Fatalf("expected a SilenceRecreated event, got %v", events)
	}
}

func TestSyncAlertSilences_ExtendsThroughInterBatchHealthCheck(t *testing.T) {
	// Once held, the silence keeps being extended even while the phase dips
	// back into HealthChecking between batches - no mid-run alert gap.
	tu := newTalosUpgrade("test", withSilences,
		withPhase(tupprv1alpha1.JobPhaseHealthChecking), withHeldSilence)
	silencer := &mockSilencer{}
	r := newSilenceReconciler(t, tu, silencer)

	r.syncAlertSilences(context.Background(), tu, false)

	if silencer.ensureCalls != 1 || silencer.ensureIDs[0] != testSilenceID {
		t.Fatalf("expected extension of %s, got %d calls with ids %v", testSilenceID, silencer.ensureCalls, silencer.ensureIDs)
	}
	if !slices.Equal(tu.Status.AlertSilenceIDs, []string{testSilenceID}) {
		t.Fatalf("silence IDs changed: %v", tu.Status.AlertSilenceIDs)
	}
}

func TestSyncAlertSilences_Pending(t *testing.T) {
	tests := []struct {
		name string
		opts []func(*tupprv1alpha1.TalosUpgrade)
		// reason is the Progressing reason the Pending phase is entered with.
		reason   string
		wantHeld bool
	}{
		{
			name:     "handoff after a batch keeps the hold",
			opts:     []func(*tupprv1alpha1.TalosUpgrade){withCompletedNodes(fakeNodeA)},
			wantHeld: true,
		},
		{
			name: "handoff after the pre-hooks keeps the hold",
			opts: []func(*tupprv1alpha1.TalosUpgrade){
				withHooks([]tupprv1alpha1.HookSpec{{Name: "pre"}}, nil), withPreHooksDone,
			},
			wantHeld: true,
		},
		{
			name:   "park between batches releases the hold",
			opts:   []func(*tupprv1alpha1.TalosUpgrade){withCompletedNodes(fakeNodeA)},
			reason: upgradeaudit.ReasonNodeUnreachable,
		},
		{
			name:     "retry of a Job that could not be created keeps the hold",
			reason:   upgradeaudit.ReasonCreateJob,
			wantHeld: true,
		},
		{
			name: "no run progress releases the hold",
		},
		{
			name: "unobserved spec edit releases the hold",
			opts: []func(*tupprv1alpha1.TalosUpgrade){withCompletedNodes(fakeNodeA), withGeneration(2, 1)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := append([]func(*tupprv1alpha1.TalosUpgrade){
				withSilences, withPhase(tupprv1alpha1.JobPhaseUpgrading), withHeldSilence,
			}, tt.opts...)
			tu := newTalosUpgrade("test", opts...)
			silencer := &mockSilencer{}
			r := newSilenceReconciler(t, tu, silencer)
			if err := r.setPendingWithReason(context.Background(), tu, tt.reason, "test"); err != nil {
				t.Fatalf("set Pending: %v", err)
			}

			r.syncAlertSilences(context.Background(), tu, false)

			if tt.wantHeld {
				if silencer.expireCalls != 0 || !slices.Equal(silencer.ensureIDs, []string{testSilenceID}) {
					t.Fatalf("expected extension of %s and no expiry, got %d Expire calls and Ensure ids %v",
						testSilenceID, silencer.expireCalls, silencer.ensureIDs)
				}
			} else if silencer.ensureCalls != 0 || !slices.Equal(silencer.expiredIDs, []string{testSilenceID}) {
				t.Fatalf("expected expiry of %s and no extension, got %d Ensure calls and expired ids %v",
					testSilenceID, silencer.ensureCalls, silencer.expiredIDs)
			}
			wantIDs := []string(nil)
			if tt.wantHeld {
				wantIDs = []string{testSilenceID}
			}
			if stored := getTalosUpgrade(t, r.Client, "test"); !slices.Equal(stored.Status.AlertSilenceIDs, wantIDs) {
				t.Fatalf("silence IDs = %v, want %v", stored.Status.AlertSilenceIDs, wantIDs)
			}
		})
	}
}

func TestSyncAlertSilences_ExpiresWhenSuspended(t *testing.T) {
	tu := newTalosUpgrade("test", withSilences,
		withPhase(tupprv1alpha1.JobPhaseUpgrading), withHeldSilence)
	silencer := &mockSilencer{}
	r := newSilenceReconciler(t, tu, silencer)

	r.syncAlertSilences(context.Background(), tu, true)

	if silencer.expireCalls != 1 {
		t.Fatalf("expected expire on suspend, got %d calls", silencer.expireCalls)
	}
}

func TestSyncAlertSilences_ExpireFailureStillClearsIDs(t *testing.T) {
	tu := newTalosUpgrade("test", withSilences,
		withPhase(tupprv1alpha1.JobPhaseCompleted), withHeldSilence)
	silencer := &mockSilencer{expireErr: errors.New("am down")}
	r := newSilenceReconciler(t, tu, silencer)

	r.syncAlertSilences(context.Background(), tu, false)

	if stored := getTalosUpgrade(t, r.Client, "test"); len(stored.Status.AlertSilenceIDs) != 0 {
		t.Fatalf("silence IDs should clear even when expire fails (leases lapse): %v", stored.Status.AlertSilenceIDs)
	}
}

func TestSyncAlertSilences_MaxDurationStopsExtending(t *testing.T) {
	tu := newTalosUpgrade("test", withSilences,
		withPhase(tupprv1alpha1.JobPhaseUpgrading), withHeldSilence,
		withSilencesSince(time.Now().Add(-5*time.Hour))) // hold older than the 4h default cap
	silencer := &mockSilencer{}
	r := newSilenceReconciler(t, tu, silencer)
	recorder := record.NewFakeRecorder(4)
	r.Recorder = recorder

	r.syncAlertSilences(context.Background(), tu, false)
	r.syncAlertSilences(context.Background(), tu, false)

	if silencer.ensureCalls != 0 {
		t.Fatalf("expected no extension past maxDuration, got %d Ensure calls", silencer.ensureCalls)
	}
	if !slices.Equal(tu.Status.AlertSilenceIDs, []string{testSilenceID}) {
		t.Fatalf("capped silence ID should stay for later expiry: %v", tu.Status.AlertSilenceIDs)
	}
	// The cap warning is latched: repeated reconciles emit it exactly once.
	if events := drainEvents(recorder); len(events) != 1 || !strings.Contains(events[0], "SilenceMaxDurationReached") {
		t.Fatalf("expected exactly one SilenceMaxDurationReached event, got %v", events)
	}
}

func TestSyncAlertSilences_ParkedRunGetsFreshMaxDurationBudget(t *testing.T) {
	// A run resumed after a long MaintenanceWindow park has no hold (IDs and
	// alertSilencesSince were cleared at park), so silences are re-created
	// regardless of how long ago the RUN started.
	tu := newTalosUpgrade("test", withSilences, withPhase(tupprv1alpha1.JobPhaseUpgrading))
	started := metav1.NewTime(time.Now().Add(-9 * time.Hour)) // run started long ago
	tu.Status.StartedAt = &started
	silencer := &mockSilencer{returnIDs: []string{testSilenceID}}
	r := newSilenceReconciler(t, tu, silencer)

	r.syncAlertSilences(context.Background(), tu, false)

	if silencer.ensureCalls != 1 {
		t.Fatalf("expected the resumed run to re-create its silence, got %d Ensure calls", silencer.ensureCalls)
	}
	stored := getTalosUpgrade(t, r.Client, "test")
	if stored.Status.AlertSilencesSince == nil {
		t.Fatal("expected alertSilencesSince to start a fresh hold budget")
	}
}

func TestSyncAlertSilences_EnsureErrorNeverGatesTheRun(t *testing.T) {
	tu := newTalosUpgrade("test", withSilences, withPhase(tupprv1alpha1.JobPhaseUpgrading))
	silencer := &mockSilencer{ensureErr: errors.New("am down")}
	r := newSilenceReconciler(t, tu, silencer)

	r.syncAlertSilences(context.Background(), tu, false)

	if stored := getTalosUpgrade(t, r.Client, "test"); !slices.Equal(stored.Status.AlertSilenceIDs, []string{""}) {
		t.Fatalf("expected only a placeholder to persist on Ensure failure: %v", stored.Status.AlertSilenceIDs)
	}
}

func TestSyncAlertSilences_FailedCreateRetriedAfterInFlightPhase(t *testing.T) {
	// Alertmanager was down for the whole in-flight phase: the hold is still
	// recorded, so the inter-batch health check creates the silence.
	tu := newTalosUpgrade("test", withSilences, withPhase(tupprv1alpha1.JobPhaseUpgrading))
	silencer := &mockSilencer{ensureErr: errors.New("am down")}
	r := newSilenceReconciler(t, tu, silencer)
	r.syncAlertSilences(context.Background(), tu, false)

	silencer.ensureErr = nil
	silencer.returnIDs = []string{testSilenceID}
	tu.Status.Phase = tupprv1alpha1.JobPhaseHealthChecking
	r.syncAlertSilences(context.Background(), tu, false)

	stored := getTalosUpgrade(t, r.Client, "test")
	if !slices.Equal(stored.Status.AlertSilenceIDs, []string{testSilenceID}) {
		t.Fatalf("silence not created after the in-flight phase: %v", stored.Status.AlertSilenceIDs)
	}
}

func TestSyncAlertSilences_NoSilencesSpecExpiresLeftover(t *testing.T) {
	// silences removed from the spec mid-run: the held silence is released.
	tu := newTalosUpgrade("test", withPhase(tupprv1alpha1.JobPhaseUpgrading), withHeldSilence)
	silencer := &mockSilencer{}
	r := newSilenceReconciler(t, tu, silencer)

	r.syncAlertSilences(context.Background(), tu, false)

	if silencer.expireCalls != 1 {
		t.Fatalf("expected leftover silence expired, got %d calls", silencer.expireCalls)
	}
}

// orderSilencer records the state of the batch at each Ensure call.
type orderSilencer struct {
	mockSilencer
	client client.Client
	states []batchState
}

type batchState struct {
	cordoned, jobs int
}

func readBatchState(ctx context.Context, cl client.Client) (batchState, error) {
	nodes, jobs := &corev1.NodeList{}, &batchv1.JobList{}
	if err := errors.Join(cl.List(ctx, nodes), cl.List(ctx, jobs)); err != nil {
		return batchState{}, err
	}
	state := batchState{jobs: len(jobs.Items)}
	for i := range nodes.Items {
		if nodes.Items[i].Spec.Unschedulable {
			state.cordoned++
		}
	}
	return state, nil
}

func (o *orderSilencer) Ensure(ctx context.Context, id string, matchers []alerting.Matcher, ttl time.Duration, createdBy, comment string) (string, error) {
	state, err := readBatchState(ctx, o.client)
	if err != nil {
		return "", err
	}
	o.states = append(o.states, state)
	return o.mockSilencer.Ensure(ctx, id, matchers, ttl, createdBy, comment)
}

// A batch drains and starts its Jobs inside one reconcile, so the silence must
// exist before the first disruption and be checked again before each drain.
func TestTalosReconcile_SilencesHeldBeforeBatchDisruption(t *testing.T) {
	freshRun := []func(*tupprv1alpha1.TalosUpgrade){withPhase(tupprv1alpha1.JobPhasePending)}
	resumedRun := []func(*tupprv1alpha1.TalosUpgrade){withPhase(tupprv1alpha1.JobPhaseMaintenanceWindow), withCompletedNodes(fakeNodeA)}
	tupprDrains := []batchState{{cordoned: 0}, {cordoned: 1}, {cordoned: 2}}
	tests := []struct {
		name        string
		opts        []func(*tupprv1alpha1.TalosUpgrade)
		tupprDrains bool
		want        []batchState
	}{
		{name: "run without pre-hooks, tuppr drains", opts: freshRun, tupprDrains: true, want: tupprDrains},
		{name: "resume after a park, tuppr drains", opts: resumedRun, tupprDrains: true, want: tupprDrains},
		{name: "run without pre-hooks, talosctl drains", opts: freshRun, want: []batchState{{}}},
		{name: "resume after a park, talosctl drains", opts: resumedRun, want: []batchState{{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			tu := newTalosUpgrade(testUpgradeName, append(tt.opts, withFinalizer, withSilences, withParallelism(2))...)
			tu.Spec.Policy.WaitForVolumeDetach = tt.tupprDrains
			tc := &mockTalosClient{
				nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion, testNodeIP2: testV110Talos, testNodeIP3: testV110Talos},
				installImages: map[string]string{testNodeIP2: testFactoryInstaller, testNodeIP3: testFactoryInstaller},
			}
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(tu, newNode(fakeNodeA, testNodeIP1), newNode(fakeNodeB, testNodeIP2), newNode(fakeNodeC, testNodeIP3)).
				WithStatusSubresource(tu).
				WithIndex(&corev1.Pod{}, "spec.nodeName", func(obj client.Object) []string {
					return []string{obj.(*corev1.Pod).Spec.NodeName}
				}).Build()
			r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
			silencer := &orderSilencer{client: cl, mockSilencer: mockSilencer{returnIDs: []string{testSilenceID}}}
			r.Silencer = silencer

			reconcileTalos(t, r, testUpgradeName)

			if !slices.Equal(silencer.states, tt.want) {
				t.Fatalf("expected batch states %+v at the Ensure calls, got %+v", tt.want, silencer.states)
			}
			if silencer.ensureIDs[0] != "" || slices.ContainsFunc(silencer.ensureIDs[1:], func(id string) bool { return id != testSilenceID }) {
				t.Fatalf("expected one silence created and then kept, got Ensure calls for %q", silencer.ensureIDs)
			}
			final, err := readBatchState(context.Background(), cl)
			if err != nil {
				t.Fatalf("read batch state: %v", err)
			}
			if want := (batchState{cordoned: tt.want[len(tt.want)-1].cordoned, jobs: 2}); final != want {
				t.Fatalf("expected %+v after the pass, got %+v", want, final)
			}
			if ids := getTalosUpgrade(t, cl, testUpgradeName).Status.AlertSilenceIDs; !slices.Equal(ids, []string{testSilenceID}) {
				t.Fatalf("expected the silence ID in status, got %v", ids)
			}
		})
	}
}

// Every retry of a rejected Job drains again. The hold must survive the
// retries: a new one each time would never reach maxDuration.
func TestTalosReconcile_RejectedJobKeepsOneSilence(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer, withSilences, withPhase(tupprv1alpha1.JobPhasePending))
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, newNode(fakeNodeA, testNodeIP1)).WithStatusSubresource(tu).
		WithInterceptorFuncs(interceptor.Funcs{
			Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				if _, isJob := obj.(*batchv1.Job); isJob {
					return errors.New("exceeded quota")
				}
				return c.Create(ctx, obj, opts...)
			},
		}).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	silencer := &mockSilencer{returnIDs: []string{testSilenceID}}
	r.Silencer = silencer

	reconcileTalos(t, r, testUpgradeName)
	first := getTalosUpgrade(t, cl, testUpgradeName).Status
	if first.Phase != tupprv1alpha1.JobPhasePending || first.AlertSilencesSince == nil {
		t.Fatalf("expected Pending with a silence hold, got %s since %v", first.Phase, first.AlertSilencesSince)
	}
	reconcileTalos(t, r, testUpgradeName)

	second := getTalosUpgrade(t, cl, testUpgradeName).Status
	if silencer.expireCalls != 0 || !slices.Equal(second.AlertSilenceIDs, []string{testSilenceID}) {
		t.Fatalf("expected %s kept, got %d Expire calls and IDs %v", testSilenceID, silencer.expireCalls, second.AlertSilenceIDs)
	}
	if !second.AlertSilencesSince.Equal(first.AlertSilencesSince) {
		t.Fatalf("expected the hold to keep its start %v, got %v", first.AlertSilencesSince, second.AlertSilencesSince)
	}
}

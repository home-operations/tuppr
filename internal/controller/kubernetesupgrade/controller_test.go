package kubernetesupgrade

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	ctrlmetrics "sigs.k8s.io/controller-runtime/pkg/metrics"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	tupprv1alpha1 "github.com/home-operations/tuppr/api/v1alpha1"
	"github.com/home-operations/tuppr/internal/constants"
	"github.com/home-operations/tuppr/internal/controller/upgradeaudit"
	"github.com/home-operations/tuppr/internal/healthcheck"
	"github.com/home-operations/tuppr/internal/metrics"
)

const (
	fakeCrtl       = "ctrl-1"
	testNamespace  = "default"
	testNodeIP     = "10.0.0.1"
	testJobNameStr = "test-upgrade-ctrl-1-abcd1234"
	testNameStr    = "test"
	testV1330      = "v1.33.0"
)

type mockTalosClient struct {
	nodeVersions  map[string]string
	getVersionErr error
}

func (m *mockTalosClient) GetNodeVersion(ctx context.Context, nodeIP string) (string, error) {
	if m.getVersionErr != nil {
		return "", m.getVersionErr
	}
	if v, ok := m.nodeVersions[nodeIP]; ok {
		return v, nil
	}
	return "", fmt.Errorf("node %s not found", nodeIP)
}

type mockHealthChecker struct {
	err error
}

func (m *mockHealthChecker) CheckHealth(ctx context.Context, healthChecks []tupprv1alpha1.HealthCheckSpec) error {
	return m.err
}

type mockVersionGetter struct {
	version string
	err     error
}

func (m *mockVersionGetter) GetCurrentKubernetesVersion(ctx context.Context) (string, error) {
	return m.version, m.err
}

type fixedClock struct {
	t time.Time
}

func (f *fixedClock) Now() time.Time {
	return f.t
}

func newTestScheme() *runtime.Scheme {
	s := runtime.NewScheme()
	_ = tupprv1alpha1.AddToScheme(s)
	_ = corev1.AddToScheme(s)
	_ = batchv1.AddToScheme(s)
	return s
}

func newKubernetesUpgrade(name string, opts ...func(*tupprv1alpha1.KubernetesUpgrade)) *tupprv1alpha1.KubernetesUpgrade {
	ku := &tupprv1alpha1.KubernetesUpgrade{
		ObjectMeta: metav1.ObjectMeta{
			Name:       name,
			Generation: 1,
		},
		Spec: tupprv1alpha1.KubernetesUpgradeSpec{
			Kubernetes: tupprv1alpha1.KubernetesSpec{
				Version: testK8sVersion,
			},
		},
	}
	for _, opt := range opts {
		opt(ku)
	}
	return ku
}

func withK8sFinalizer(ku *tupprv1alpha1.KubernetesUpgrade) {
	controllerutil.AddFinalizer(ku, KubernetesUpgradeFinalizer)
}

func withK8sPhase(phase tupprv1alpha1.JobPhase) func(*tupprv1alpha1.KubernetesUpgrade) {
	return func(ku *tupprv1alpha1.KubernetesUpgrade) {
		ku.Status.Phase = phase
		ku.Status.ObservedGeneration = ku.Generation
	}
}

func withK8sAnnotation(key, value string) func(*tupprv1alpha1.KubernetesUpgrade) {
	return func(ku *tupprv1alpha1.KubernetesUpgrade) {
		if ku.Annotations == nil {
			ku.Annotations = map[string]string{}
		}
		ku.Annotations[key] = value
	}
}

func withK8sGeneration(gen, observed int64) func(*tupprv1alpha1.KubernetesUpgrade) {
	return func(ku *tupprv1alpha1.KubernetesUpgrade) {
		ku.Generation = gen
		ku.Status.ObservedGeneration = observed
	}
}

func newControllerNode(name, ip string) *corev1.Node {
	return &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
			Labels: map[string]string{
				"node-role.kubernetes.io/control-plane": "",
			},
		},
		Status: corev1.NodeStatus{
			Addresses: []corev1.NodeAddress{
				{Type: corev1.NodeInternalIP, Address: ip},
			},
		},
	}
}

func newControllerNodeWithVersion(name, ip, version string) *corev1.Node {
	n := newControllerNode(name, ip)
	n.Status.NodeInfo.KubeletVersion = version
	return n
}

func newK8sReconciler(cl client.Client, vg VersionGetter, tc TalosClient, hc HealthCheckRunner) *Reconciler {
	return &Reconciler{
		Client:              cl,
		Scheme:              newTestScheme(),
		TalosConfigSecret:   "test-talosconfig",
		ControllerNamespace: testNamespace,
		TalosClient:         tc,
		HealthChecker:       hc,
		MetricsReporter:     metrics.NewReporter(),
		VersionGetter:       vg,
		Now:                 &fixedClock{time.Now()},
	}
}

func getK8sUpgrade(t *testing.T, cl client.Client, name string) *tupprv1alpha1.KubernetesUpgrade { //nolint:unparam
	t.Helper()
	var ku tupprv1alpha1.KubernetesUpgrade
	if err := cl.Get(context.Background(), types.NamespacedName{Name: name}, &ku); err != nil {
		t.Fatalf("failed to get KubernetesUpgrade %q: %v", name, err)
	}
	return &ku
}

func reconcileK8s(t *testing.T, r *Reconciler, name string) ctrl.Result { //nolint:unparam
	t.Helper()
	result, err := r.Reconcile(context.Background(), reconcile.Request{
		NamespacedName: types.NamespacedName{Name: name},
	})
	if err != nil {
		t.Fatalf("Reconcile() returned unexpected error: %v", err)
	}
	return result
}

func TestK8sReconcile_AddsFinalizer(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade")
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testV1330}, &mockTalosClient{}, &mockHealthChecker{})

	reconcileK8s(t, r, "test-upgrade")

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if !controllerutil.ContainsFinalizer(updated, KubernetesUpgradeFinalizer) {
		t.Fatal("expected finalizer to be added")
	}
}

func TestK8sReconcile_SuspendAnnotation(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseUpgrading),
		withK8sAnnotation(constants.SuspendAnnotation, "maintenance"),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 30*time.Minute {
		t.Fatalf("expected 30m requeue, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending, got: %s", updated.Status.Phase)
	}
	if updated.Status.Message == "" {
		t.Fatal("expected non-empty suspension message")
	}
}

func TestK8sReconcile_PartialUpgrade_PreventsCompletion(t *testing.T) {
	scheme := newTestScheme()

	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseUpgrading),
	)

	// Node A is upgraded
	nodeA := newControllerNodeWithVersion("ctrl-1", testNodeIP, testK8sVersion)
	// Node B is still on old version
	nodeB := newControllerNodeWithVersion("ctrl-2", "10.0.0.2", testV1330)

	vg := &mockVersionGetter{version: testK8sVersion}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, nodeA, nodeB).WithStatusSubresource(ku).Build()

	tc := &mockTalosClient{nodeVersions: map[string]string{"10.0.0.2": testV1330}}
	r := newK8sReconciler(cl, vg, tc, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")

	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue (job creation), got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")

	if updated.Status.Phase == tupprv1alpha1.JobPhaseCompleted {
		t.Fatal("Regression! Controller marked upgrade as Completed despite Node B being old version")
	}

	if updated.Status.ControllerNode != "ctrl-2" {
		t.Fatalf("expected controller to target ctrl-2, got %s", updated.Status.ControllerNode)
	}
}

func TestK8sReconcile_ResetKeepsConcurrentSuspend(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseFailed),
		withK8sAnnotation(constants.ResetAnnotation, "true"),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).
		WithInterceptorFuncs(interceptor.Funcs{
			SubResourcePatch: func(ctx context.Context, c client.Client, subResourceName string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
				edited := &tupprv1alpha1.KubernetesUpgrade{}
				if err := c.Get(ctx, client.ObjectKeyFromObject(obj), edited); err != nil {
					return err
				}
				edited.Annotations[constants.SuspendAnnotation] = "true"
				if err := c.Update(ctx, edited); err != nil {
					return err
				}
				return c.SubResource(subResourceName).Patch(ctx, obj, patch, opts...)
			},
		}).Build()
	reconcileK8s(t, newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{}), "test-upgrade")

	annotations := getK8sUpgrade(t, cl, "test-upgrade").Annotations
	if _, exists := annotations[constants.SuspendAnnotation]; !exists {
		t.Fatal("expected the suspend annotation added during the reset to survive")
	}
	if _, exists := annotations[constants.ResetAnnotation]; exists {
		t.Fatal("expected reset annotation to be removed")
	}
}

func TestK8sReconcile_RejectedResetRemovalWritesStatusOnce(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseFailed),
		withK8sAnnotation(constants.ResetAnnotation, "true"),
	)
	statusWrites := 0
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).
		WithInterceptorFuncs(interceptor.Funcs{
			Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
				return errors.New("rejected by the webhook")
			},
			SubResourcePatch: func(ctx context.Context, c client.Client, subResourceName string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
				statusWrites++
				return c.SubResource(subResourceName).Patch(ctx, obj, patch, opts...)
			},
		}).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	for range 3 {
		if _, err := r.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKeyFromObject(ku)}); err == nil {
			t.Fatal("expected the rejected annotation removal to be returned")
		}
	}
	if statusWrites != 1 {
		t.Fatalf("expected one status write, got %d", statusWrites)
	}
}

func TestK8sReconcile_ResetAnnotation(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseFailed),
		withK8sAnnotation(constants.ResetAnnotation, "true"),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if _, exists := updated.Annotations[constants.ResetAnnotation]; exists {
		t.Fatal("expected reset annotation to be removed")
	}
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase reset to Pending, got: %s", updated.Status.Phase)
	}
}

func TestK8sReconcile_SpecChangeWhileSuspendedRestartsRun(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseFailed),
		withK8sGeneration(2, 1),
		withK8sAnnotation(constants.SuspendAnnotation, "true"),
	)
	ku.Status.CompletionCycles = upgradeaudit.MaxCompletionCycles
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	reconcileK8s(t, r, "test-upgrade")
	reconcileK8s(t, r, "test-upgrade")

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.CompletionCycles != 0 {
		t.Fatalf("expected the spec change to clear completionCycles, got: %d", updated.Status.CompletionCycles)
	}
	if updated.Status.ObservedGeneration != 2 || !strings.Contains(updated.Status.Message, "suspended") {
		t.Fatalf("expected the new generation observed and the run suspended, got: %d %q", updated.Status.ObservedGeneration, updated.Status.Message)
	}

	// Every status write wakes the controller again.
	reconcileK8s(t, r, "test-upgrade")
	if again := getK8sUpgrade(t, cl, "test-upgrade"); again.ResourceVersion != updated.ResourceVersion {
		t.Fatal("expected no further writes while suspended")
	}
}

func TestK8sReconcile_ResetSurvivesFailedStatusWrite(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseFailed),
		withK8sAnnotation(constants.ResetAnnotation, "true"),
	)
	failing := true
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).
		WithInterceptorFuncs(interceptor.Funcs{
			SubResourcePatch: func(ctx context.Context, c client.Client, subResourceName string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
				if failing {
					return errors.New("status write failed")
				}
				return c.SubResource(subResourceName).Patch(ctx, obj, patch, opts...)
			},
		}).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	if _, err := r.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKeyFromObject(ku)}); err == nil {
		t.Fatal("expected the failed status write to be returned")
	}
	failing = false
	reconcileK8s(t, r, "test-upgrade")

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected the reset applied on the retry, got %s", updated.Status.Phase)
	}
	if _, exists := updated.Annotations[constants.ResetAnnotation]; exists {
		t.Fatal("expected reset annotation to be removed")
	}
}

func TestK8sReconcile_GenerationChange(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sGeneration(2, 1),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase reset to Pending, got: %s", updated.Status.Phase)
	}
	if updated.Status.ObservedGeneration != 2 {
		t.Fatalf("expected observedGeneration=2, got: %d", updated.Status.ObservedGeneration)
	}
	if !strings.Contains(updated.Status.Message, "Spec updated") {
		t.Fatalf("expected generation change message, got: %s", updated.Status.Message)
	}
}

func TestK8sReconcile_BlockedByTalosUpgrade(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	tu := newTalosUpgrade("talos-upgrade",
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, tu).WithStatusSubresource(ku, tu).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 2*time.Minute {
		t.Fatalf("expected 2m requeue, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending while blocked, got: %s", updated.Status.Phase)
	}
	if updated.Status.Message == "" {
		t.Fatal("expected blocking message in status")
	}
}

func TestK8sReconcile_DoesNotFlickerWhileBlockedByCoordination(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	tu := newTalosUpgrade("talos-upgrade",
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, tu).WithStatusSubresource(ku, tu).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	for i := 0; i < 3; i++ {
		reconcileK8s(t, r, "test-upgrade")
		updated := getK8sUpgrade(t, cl, "test-upgrade")
		if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
			t.Fatalf("reconcile %d: expected Pending throughout, got: %s", i, updated.Status.Phase)
		}
		cond := findK8sCondition(updated.Status.Conditions, tupprv1alpha1.ConditionTypeProgressing)
		if cond == nil {
			t.Fatalf("reconcile %d: missing Progressing condition", i)
			return
		}
		if cond.Status != metav1.ConditionFalse {
			t.Fatalf("reconcile %d: expected Progressing=False, got %s", i, cond.Status)
		}
		if cond.Reason != upgradeaudit.ReasonWaitingForOtherUpgrade {
			t.Fatalf("reconcile %d: expected Reason=%s, got %s", i, upgradeaudit.ReasonWaitingForOtherUpgrade, cond.Reason)
		}
	}
}

func findK8sCondition(conditions []metav1.Condition, condType string) *metav1.Condition { //nolint:unparam
	for i := range conditions {
		if conditions[i].Type == condType {
			return &conditions[i]
		}
	}
	return nil
}

func TestK8sReconcile_AlreadyAtTargetVersion(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newControllerNodeWithVersion("ctrl-1", testNodeIP, testK8sVersion)

	vg := &mockVersionGetter{version: testK8sVersion}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, node).WithStatusSubresource(ku).Build()

	r := newK8sReconciler(cl, vg, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")

	if result.RequeueAfter != time.Hour {
		t.Fatalf("expected 1h requeue when at target, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase Completed, got: %s", updated.Status.Phase)
	}
	if updated.Status.CurrentVersion != testK8sVersion {
		t.Fatalf("expected currentVersion to be advanced to target, got: %s", updated.Status.CurrentVersion)
	}
}

// A run that finds every node at the target with no Job left (it was garbage
// collected, or the nodes were upgraded out of band) records the version it
// upgraded from, not the one it just observed.
func TestK8sReconcile_CompletionWithoutJobRecordsSourceVersion(t *testing.T) {
	scheme := newTestScheme()
	startedAt := metav1.NewTime(time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC))
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseUpgrading),
		func(ku *tupprv1alpha1.KubernetesUpgrade) {
			ku.Status.CurrentVersion = testV1330
			ku.Status.TargetVersion = testK8sVersion
			ku.Status.StartedAt = &startedAt
		},
	)
	node := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testK8sVersion)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, node).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, &mockTalosClient{}, &mockHealthChecker{})

	reconcileK8s(t, r, "test-upgrade")

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase Completed, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.History) != 1 {
		t.Fatalf("expected one history entry, got %+v", updated.Status.History)
	}
	if entry := updated.Status.History[0]; entry.FromVersion != testV1330 || entry.ToVersion != testK8sVersion {
		t.Fatalf("expected history %s -> %s, got %s -> %s", testV1330, testK8sVersion, entry.FromVersion, entry.ToVersion)
	}
}

// A run that completes while its checks were failing (the nodes were upgraded
// out of band) doesn't keep the failure streak.
func TestK8sReconcile_CompletionEndsHealthCheckStreak(t *testing.T) {
	scheme := newTestScheme()
	since := metav1.NewTime(time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC))
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseHealthChecking),
		func(ku *tupprv1alpha1.KubernetesUpgrade) {
			ku.Status.HealthChecksFailingSince = &since
		},
	)
	node := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testK8sVersion)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, node).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, &mockTalosClient{}, &mockHealthChecker{})

	reconcileK8s(t, r, "test-upgrade")

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase Completed, got: %s", updated.Status.Phase)
	}
	if updated.Status.HealthChecksFailingSince != nil {
		t.Fatalf("expected the failure streak cleared on completion, got %v", updated.Status.HealthChecksFailingSince)
	}
}

// Leaving HealthChecking clears the streak even when the in-memory copy, read
// from a cache that lags the last status write, doesn't show one.
func TestK8sSetPhase_ClearsStreakTheCacheMissed(t *testing.T) {
	since := metav1.NewTime(time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC))
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseHealthChecking),
		func(ku *tupprv1alpha1.KubernetesUpgrade) {
			ku.Status.HealthChecksFailingSince = &since
		},
	)
	cl := fake.NewClientBuilder().WithScheme(newTestScheme()).
		WithObjects(ku).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	stale := getK8sUpgrade(t, cl, "test-upgrade")
	stale.Status.HealthChecksFailingSince = nil
	if err := r.setPhaseWithUpdates(context.Background(), stale, tupprv1alpha1.JobPhasePending, "", "", "Spec updated", nil); err != nil {
		t.Fatalf("setPhaseWithUpdates: %v", err)
	}
	if got := getK8sUpgrade(t, cl, "test-upgrade").Status.HealthChecksFailingSince; got != nil {
		t.Fatalf("expected the failure streak cleared, got %v", got)
	}
}

func TestK8sReconcile_HealthCheckFailure(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testV1330)
	vg := &mockVersionGetter{version: testV1330} // needs upgrade
	hc := &mockHealthChecker{err: fmt.Errorf("cluster not healthy")}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, node).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, vg, &mockTalosClient{}, hc)

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != healthcheck.RetryInterval {
		t.Fatalf("expected %v requeue on health check failure, got: %v", healthcheck.RetryInterval, result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseHealthChecking {
		t.Fatalf("expected phase HealthChecking while health checks fail, got: %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, "health") {
		t.Fatalf("expected message about health checks, got: %s", updated.Status.Message)
	}
}

// A pass with unchanged versions and an unchanged health check failure writes
// nothing, so it doesn't trigger a second reconcile; the re-evaluation backs off.
func TestK8sReconcile_HealthCheckFailureStreak(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testV1330)
	vg := &mockVersionGetter{version: testV1330}
	hc := &mockHealthChecker{err: fmt.Errorf("cluster not healthy")}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, node).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, vg, &mockTalosClient{}, hc)
	start := time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC)
	clock := &fixedClock{t: start}
	r.Now = clock

	reconcileK8s(t, r, "test-upgrade")
	first := getK8sUpgrade(t, cl, "test-upgrade")
	if since := first.Status.HealthChecksFailingSince; since == nil || !since.Time.Equal(start) {
		t.Fatalf("expected the failure streak to start at %v, got %v", start, first.Status.HealthChecksFailingSince)
	}

	clock.t = start.Add(10 * time.Minute)
	if result := reconcileK8s(t, r, "test-upgrade"); result.RequeueAfter != healthcheck.RetryAfter(10*time.Minute) {
		t.Fatalf("expected the re-evaluation to back off to %v, got %v", healthcheck.RetryAfter(10*time.Minute), result.RequeueAfter)
	}
	if again := getK8sUpgrade(t, cl, "test-upgrade"); again.ResourceVersion != first.ResourceVersion {
		t.Fatal("expected no status write for unchanged versions and an unchanged failure")
	}

	hc.err = nil
	reconcileK8s(t, r, "test-upgrade")
	if since := getK8sUpgrade(t, cl, "test-upgrade").Status.HealthChecksFailingSince; since != nil {
		t.Fatalf("expected the failure streak cleared once checks pass, got %v", since)
	}
}

// Health checks that pass after the maintenance window closed don't start the
// upgrade: the window is re-checked even though a run waiting on checks is
// active (HealthChecking), which skips the gate at the top of the reconcile.
func TestK8sReconcile_HealthChecksPassingAfterWindowCloses(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
		func(ku *tupprv1alpha1.KubernetesUpgrade) {
			ku.Spec.Maintenance = &tupprv1alpha1.MaintenanceSpec{Windows: []tupprv1alpha1.WindowSpec{{
				Start: testCronDaily2, Duration: metav1.Duration{Duration: 4 * time.Hour}, Timezone: testTimezoneUTC,
			}}}
		},
	)
	node := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testV1330)
	vg := &mockVersionGetter{version: testV1330}
	hc := &mockHealthChecker{err: fmt.Errorf("cluster not healthy")}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, node).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, vg, &mockTalosClient{}, hc)
	clock := &fixedClock{t: time.Date(2026, 10, 31, 5, 0, 0, 0, time.UTC)} // inside 02:00-06:00
	r.Now = clock

	reconcileK8s(t, r, "test-upgrade")
	if got := getK8sUpgrade(t, cl, "test-upgrade").Status.Phase; got != tupprv1alpha1.JobPhaseHealthChecking {
		t.Fatalf("expected HealthChecking inside the window, got %s", got)
	}

	clock.t = time.Date(2026, 10, 31, 7, 0, 0, 0, time.UTC) // window closed
	hc.err = nil
	reconcileK8s(t, r, "test-upgrade")

	if got := getK8sUpgrade(t, cl, "test-upgrade").Status.Phase; got != tupprv1alpha1.JobPhaseMaintenanceWindow {
		t.Fatalf("expected MaintenanceWindow once the window closed, got %s", got)
	}
	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList); err != nil {
		t.Fatalf("list jobs: %v", err)
	}
	if len(jobList.Items) != 0 {
		t.Fatalf("expected no upgrade job outside the window, got %d", len(jobList.Items))
	}
}

const (
	testKindNode    = "Node"
	testCronDaily2  = "0 2 * * *"
	testTimezoneUTC = "UTC"
)

// healthCheckWaitSamples counts tuppr_health_check_duration_seconds samples
// recorded for one upgrade.
func healthCheckWaitSamples(t *testing.T, upgradeName string) uint64 {
	t.Helper()
	families, err := ctrlmetrics.Registry.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	var n uint64
	for _, mf := range families {
		if mf.GetName() != "tuppr_health_check_duration_seconds" {
			continue
		}
		for _, m := range mf.GetMetric() {
			for _, l := range m.GetLabel() {
				if l.GetName() == "upgrade_name" && l.GetValue() == upgradeName {
					n += m.GetHistogram().GetSampleCount()
				}
			}
		}
	}
	return n
}

// The health check wait histogram only counts runs that had checks to wait on.
func TestK8sReconcile_HealthCheckWaitSampledOnlyWithChecks(t *testing.T) {
	tests := []struct {
		name   string
		checks []tupprv1alpha1.HealthCheckSpec
		want   uint64
	}{
		{name: "hc-wait-no-checks"},
		{name: "hc-wait-one-check", checks: []tupprv1alpha1.HealthCheckSpec{{APIVersion: "v1", Kind: testKindNode, Expr: "true"}}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			ku := newKubernetesUpgrade(tt.name, withK8sFinalizer, withK8sPhase(tupprv1alpha1.JobPhasePending), func(ku *tupprv1alpha1.KubernetesUpgrade) { ku.Spec.HealthChecks = tt.checks })
			node := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testV1330)
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(ku, node).WithStatusSubresource(ku).Build()
			r := newK8sReconciler(cl, &mockVersionGetter{version: testV1330}, &mockTalosClient{}, &mockHealthChecker{})

			reconcileK8s(t, r, tt.name)

			if got := healthCheckWaitSamples(t, tt.name); got != tt.want {
				t.Fatalf("expected %d health check wait sample(s), got %d", tt.want, got)
			}
		})
	}
}

func TestK8sReconcile_StartsUpgrade(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	ctrlNode := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testV1330)
	vg := &mockVersionGetter{version: testV1330}
	tc := &mockTalosClient{nodeVersions: map[string]string{testNodeIP: testV1330}}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, ctrlNode).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, vg, tc, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue after job creation, got: %v", result.RequeueAfter)
	}

	// Verify job was created
	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("expected 1 job, got: %d", len(jobList.Items))
	}
	if jobList.Items[0].Labels[targetNodeLabelKey] != fakeCrtl {
		t.Fatalf("expected job for ctrl-1, got: %s", jobList.Items[0].Labels[targetNodeLabelKey])
	}

	// Verify status updated to InProgress
	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseUpgrading {
		t.Fatalf("expected phase Upgrading, got: %s", updated.Status.Phase)
	}
	if updated.Status.ControllerNode != fakeCrtl {
		t.Fatalf("expected controllerNode=ctrl-1, got: %s", updated.Status.ControllerNode)
	}
}

func TestK8sReconcile_NoControllerNodeFailsWhenWorkerLags(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	workerLagging := newLaggingWorkerNode("10.0.0.2")
	vg := &mockVersionGetter{version: testV1330}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, workerLagging).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, vg, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")

	if result.RequeueAfter != 5*time.Minute {
		t.Fatalf("expected 5m requeue when no control plane nodes found, got: %v", result.RequeueAfter)
	}
	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed when no control plane node exists, got: %s", updated.Status.Phase)
	}
}

func TestK8sReconcile_VersionDetectionFailure(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	vg := &mockVersionGetter{err: fmt.Errorf("connection refused")}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, vg, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != time.Minute {
		t.Fatalf("expected 1m requeue, got: %v", result.RequeueAfter)
	}
}

func TestK8sReconcile_HandlesActiveJobRunning(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameStr,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:        kubernetesUpgradeAppName,
				targetNodeLabelKey: fakeCrtl,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Active: 1},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, job).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseUpgrading {
		t.Fatalf("expected phase Upgrading while job running, got: %s", updated.Status.Phase)
	}
	if updated.Status.JobName != testJobNameStr {
		t.Fatalf("expected jobName to be set, got: %s", updated.Status.JobName)
	}
}

func TestK8sReconcile_HandlesJobFailure(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseUpgrading),
		func(ku *tupprv1alpha1.KubernetesUpgrade) {
			// Entering an active phase always stamps StartedAt; a nil StartedAt
			// at terminal time means a no-op run and would skip the history entry.
			started := metav1.NewTime(time.Now().Add(-5 * time.Minute))
			ku.Status.StartedAt = &started
		},
	)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameStr,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:        kubernetesUpgradeAppName,
				targetNodeLabelKey: fakeCrtl,
			},
		},
		Spec: batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{
			Failed: 2,
			Conditions: []batchv1.JobCondition{{
				Type:   batchv1.JobFailed,
				Status: corev1.ConditionTrue,
			}},
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, job).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 10*time.Minute {
		t.Fatalf("expected 10m requeue, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed, got: %s", updated.Status.Phase)
	}
	if updated.Status.LastError == "" {
		t.Fatal("expected lastError to be set on failure")
	}
	if updated.Status.JobName == "" {
		t.Fatal("expected jobName to be preserved on failure")
	}
	if updated.Status.ObservedGeneration != ku.Generation {
		t.Fatalf("expected observedGeneration=%d after failure, got %d",
			ku.Generation, updated.Status.ObservedGeneration)
	}

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 0 {
		t.Fatalf("expected failed job to be cleaned up, got %d jobs", len(jobList.Items))
	}

	if len(updated.Status.History) != 1 {
		t.Fatalf("expected exactly 1 history entry after first failure, got %d", len(updated.Status.History))
	}
}

func TestK8sReconcile_FailedState_ResetsOnRetry(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		func(ku *tupprv1alpha1.KubernetesUpgrade) {
			ku.Status.Phase = tupprv1alpha1.JobPhaseFailed
			ku.Status.ObservedGeneration = ku.Generation - 1
			ku.Status.LastError = "Job failed permanently"
		},
	)
	// No job present (TTL cleaned it up before the 10-minute requeue fired)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue after generation-change reset, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase reset to Pending so upgrade is retried, got: %s", updated.Status.Phase)
	}
	if updated.Status.ObservedGeneration != ku.Generation {
		t.Fatalf("expected observedGeneration=%d after reset, got: %d", ku.Generation, updated.Status.ObservedGeneration)
	}
}

func TestK8sReconcile_HandlesJobSuccess(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseUpgrading),
		func(ku *tupprv1alpha1.KubernetesUpgrade) {
			ku.Status.CurrentVersion = testV1330
			ku.Status.TargetVersion = testK8sVersion
		},
	)
	node := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testK8sVersion)

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameStr,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:        kubernetesUpgradeAppName,
				targetNodeLabelKey: fakeCrtl,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}
	// Version now matches target after successful upgrade
	vg := &mockVersionGetter{version: testK8sVersion}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, node, job).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, vg, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != time.Hour {
		t.Fatalf("expected 1h requeue after success, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase Completed, got: %s", updated.Status.Phase)
	}
	if updated.Status.CurrentVersion != testK8sVersion {
		t.Fatalf("expected currentVersion to be advanced to target, got: %s", updated.Status.CurrentVersion)
	}
}

func TestK8sReconcile_JobSuccess_PartialUpgrade_ContinuesToNextNode(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	nodeA := newControllerNodeWithVersion("ctrl-1", testNodeIP, testK8sVersion)
	nodeB := newControllerNodeWithVersion("ctrl-2", "10.0.0.2", testV1330)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameStr,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:        kubernetesUpgradeAppName,
				targetNodeLabelKey: "ctrl-1",
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}
	vg := &mockVersionGetter{version: testK8sVersion}
	tc := &mockTalosClient{nodeVersions: map[string]string{"10.0.0.2": testV1330}}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, nodeA, nodeB, job).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, vg, tc, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 10*time.Second {
		t.Fatalf("expected 10s requeue to continue to next node, got: %v", result.RequeueAfter)
	}
	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase == tupprv1alpha1.JobPhaseCompleted {
		t.Fatal("controller marked upgrade Completed despite ctrl-2 still on old version")
	}
	if updated.Status.Phase != tupprv1alpha1.JobPhaseUpgrading {
		t.Fatalf("expected phase Upgrading, got: %s", updated.Status.Phase)
	}
	if updated.Status.JobName != "" {
		t.Fatalf("expected jobName cleared, got: %s", updated.Status.JobName)
	}

	result = reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue after creating job for ctrl-2, got: %v", result.RequeueAfter)
	}
	updated = getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.ControllerNode != "ctrl-2" {
		t.Fatalf("expected next job targeting ctrl-2, got: %s", updated.Status.ControllerNode)
	}
}

func TestK8sReconcile_JobSuccess_VerifyErrorRequeues(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameStr,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:        kubernetesUpgradeAppName,
				targetNodeLabelKey: fakeCrtl,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}
	vg := &mockVersionGetter{version: testV1330}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, job).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, vg, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue after verification error, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase == tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("verification error must not flip phase to Failed, got: %s", updated.Status.Phase)
	}
}

func TestK8sReconcile_Cleanup(t *testing.T) {
	scheme := newTestScheme()
	now := metav1.Now()
	ku := &tupprv1alpha1.KubernetesUpgrade{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "test-upgrade",
			Generation:        1,
			DeletionTimestamp: &now,
			Finalizers:        []string{KubernetesUpgradeFinalizer},
		},
		Spec: tupprv1alpha1.KubernetesUpgradeSpec{
			Kubernetes: tupprv1alpha1.KubernetesSpec{Version: testK8sVersion},
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result != (ctrl.Result{}) {
		t.Fatalf("expected empty result, got: %v", result)
	}

	// Object should be gone
	var updated tupprv1alpha1.KubernetesUpgrade
	err := cl.Get(context.Background(), types.NamespacedName{Name: "test-upgrade"}, &updated)
	if err == nil {
		t.Fatal("expected object to be deleted after cleanup")
	}
}

func TestK8sReconcile_InProgressBypassesCoordination(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	tu := newTalosUpgrade("talos-upgrade",
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testK8sVersion)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, tu, node).WithStatusSubresource(ku, tu).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter == 2*time.Minute {
		t.Fatal("InProgress upgrade should bypass coordination check, but got 2m requeue (blocked)")
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase == tupprv1alpha1.JobPhasePending {
		t.Fatal("expected phase to not be Pending (should have bypassed coordination)")
	}
}

func TestK8sReconcile_WaitsForTalosUpgradeTheCacheHasNotSeen(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	ctrlNode := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testV1330)
	cached := newTalosUpgrade("cluster", withFinalizer, withPhase(tupprv1alpha1.JobPhaseCompleted))
	live := newTalosUpgrade("cluster", withFinalizer, withPhase(tupprv1alpha1.JobPhaseHealthChecking))
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, cached, ctrlNode).WithStatusSubresource(ku, cached).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testV1330},
		&mockTalosClient{nodeVersions: map[string]string{testNodeIP: testV1330}}, &mockHealthChecker{})
	r.APIReader = fake.NewClientBuilder().WithScheme(scheme).WithObjects(ku.DeepCopy(), live).Build()

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 2*time.Minute {
		t.Fatalf("expected a 2m requeue while waiting, got: %v", result.RequeueAfter)
	}

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 0 {
		t.Fatalf("expected no upgrade job while the TalosUpgrade runs, got: %d", len(jobList.Items))
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending, got: %s", updated.Status.Phase)
	}
	cond := findK8sCondition(updated.Status.Conditions, tupprv1alpha1.ConditionTypeProgressing)
	if cond == nil || cond.Reason != upgradeaudit.ReasonWaitingForOtherUpgrade {
		t.Fatalf("expected Progressing reason %s, got: %+v", upgradeaudit.ReasonWaitingForOtherUpgrade, cond)
	}
}

func TestK8sReconcile_DoesNotStartFromAStaleActivePhase(t *testing.T) {
	scheme := newTestScheme()
	cached := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseHealthChecking),
	)
	live := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	ctrlNode := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testV1330)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(cached, ctrlNode).WithStatusSubresource(cached).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testV1330},
		&mockTalosClient{nodeVersions: map[string]string{testNodeIP: testV1330}}, &mockHealthChecker{})
	r.APIReader = fake.NewClientBuilder().WithScheme(scheme).WithObjects(
		live,
		newTalosUpgrade("cluster", withFinalizer, withPhase(tupprv1alpha1.JobPhaseHealthChecking)),
	).Build()

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != time.Second {
		t.Fatalf("expected a 1s requeue for the stale phase, got: %v", result.RequeueAfter)
	}

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 0 {
		t.Fatalf("expected no upgrade job from a stale active phase, got: %d", len(jobList.Items))
	}
}

func TestK8sFindControllerNode(t *testing.T) {
	scheme := newTestScheme()
	ctrlNode := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testV1330)
	upgradedNode := newControllerNodeWithVersion("ctrl-2", "10.0.0.3", testK8sVersion)

	workerNode := newWorkerNode("10.0.0.2")

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ctrlNode, upgradedNode, workerNode).Build()

	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	name, ip, err := r.findControllerNode(context.Background(), testK8sVersion)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if name != fakeCrtl || ip != testNodeIP {
		t.Fatalf("expected to pick node needing upgrade (ctrl-1), got: %s/%s", name, ip)
	}
}

func TestK8sFindControllerNode_NoControlPlane(t *testing.T) {
	scheme := newTestScheme()
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(newWorkerNode("10.0.0.2")).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	_, _, err := r.findControllerNode(context.Background(), testK8sVersion)
	if err == nil {
		t.Fatal("expected error when no control-plane node")
	}
}

func TestK8sBuildJob_VersionDetectionFailure(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade", withK8sFinalizer)
	tc := &mockTalosClient{getVersionErr: fmt.Errorf("connection refused")}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, newControllerNode(fakeCrtl, testNodeIP)).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, tc, &mockHealthChecker{})

	_, err := r.buildJob(context.Background(), ku, fakeCrtl, testNodeIP)
	if err == nil {
		t.Fatal("expected error when version detection fails, got nil")
	}
	if !strings.Contains(err.Error(), "failed to detect talosctl version") {
		t.Fatalf("expected version detection error message, got: %v", err)
	}
}

func TestKubernetesUpgradeReconciler_MaintenanceWindowBlocks(t *testing.T) {
	scheme := newTestScheme()
	now := time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC)

	// Window: every day at 02:00 UTC for 4 hours (outside current time)
	ku := newKubernetesUpgrade("test", func(ku *tupprv1alpha1.KubernetesUpgrade) {
		controllerutil.AddFinalizer(ku, KubernetesUpgradeFinalizer)
		ku.Spec.Maintenance = &tupprv1alpha1.MaintenanceSpec{
			Windows: []tupprv1alpha1.WindowSpec{
				{
					Start:    "0 2 * * *",
					Duration: metav1.Duration{Duration: 4 * time.Hour},
					Timezone: "UTC",
				},
			},
		}
		ku.Status.ObservedGeneration = ku.Generation
	})

	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(ku).WithStatusSubresource(ku).Build()
	r := &Reconciler{
		Client:              cl,
		Scheme:              scheme,
		ControllerNamespace: testNamespace,
		TalosConfigSecret:   "talosconfig",
		HealthChecker:       &mockHealthChecker{},
		TalosClient:         &mockTalosClient{},
		VersionGetter:       &mockVersionGetter{version: testK8sVersion},
		MetricsReporter:     metrics.NewReporter(),
		Now:                 &fixedClock{t: now},
	}

	result, err := r.Reconcile(context.Background(), reconcile.Request{
		NamespacedName: types.NamespacedName{Name: testNameStr},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter == 0 {
		t.Fatal("expected requeue when outside maintenance window")
	}

	// Verify status updated
	var updated tupprv1alpha1.KubernetesUpgrade
	if err := cl.Get(context.Background(), types.NamespacedName{Name: testNameStr}, &updated); err != nil {
		t.Fatalf("failed to get updated upgrade: %v", err)
	}
	if updated.Status.Phase != tupprv1alpha1.JobPhaseMaintenanceWindow {
		t.Fatalf("expected phase MaintenanceWindow, got %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, "Waiting for maintenance window") {
		t.Fatalf("expected message about waiting for window, got: %s", updated.Status.Message)
	}
	if updated.Status.NextMaintenanceWindow == nil {
		t.Fatal("expected nextMaintenanceWindow to be set")
	}
}

func TestKubernetesUpgradeReconciler_InvalidMaintenanceWindowIsReported(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test", func(ku *tupprv1alpha1.KubernetesUpgrade) {
		controllerutil.AddFinalizer(ku, KubernetesUpgradeFinalizer)
		ku.Spec.Maintenance = &tupprv1alpha1.MaintenanceSpec{Windows: []tupprv1alpha1.WindowSpec{{
			Start: "0 0 30 2 *", Duration: metav1.Duration{Duration: 4 * time.Hour}, Timezone: testTimezoneUTC,
		}}}
		ku.Status.ObservedGeneration = ku.Generation
	})

	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(ku).WithStatusSubresource(ku).Build()
	r := &Reconciler{
		Client:              cl,
		Scheme:              scheme,
		ControllerNamespace: testNamespace,
		HealthChecker:       &mockHealthChecker{},
		TalosClient:         &mockTalosClient{},
		VersionGetter:       &mockVersionGetter{version: testK8sVersion},
		MetricsReporter:     metrics.NewReporter(),
		Now:                 &fixedClock{t: time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC)},
	}

	if result := reconcileK8s(t, r, testNameStr); result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected a retry in 30s, got %v", result.RequeueAfter)
	}
	status := getK8sUpgrade(t, cl, testNameStr).Status
	if status.Phase != tupprv1alpha1.JobPhasePending || !strings.Contains(status.Message, "never fires") {
		t.Fatalf("expected Pending with the schedule error, got %s: %s", status.Phase, status.Message)
	}
}

func TestKubernetesUpgradeReconciler_MaintenanceWindowAllows(t *testing.T) {
	scheme := newTestScheme()
	now := time.Date(2025, 6, 15, 3, 0, 0, 0, time.UTC) // Inside window

	ku := newKubernetesUpgrade("test", func(ku *tupprv1alpha1.KubernetesUpgrade) {
		controllerutil.AddFinalizer(ku, KubernetesUpgradeFinalizer)
		ku.Spec.Maintenance = &tupprv1alpha1.MaintenanceSpec{
			Windows: []tupprv1alpha1.WindowSpec{
				{
					Start:    "0 2 * * *",
					Duration: metav1.Duration{Duration: 4 * time.Hour},
					Timezone: "UTC",
				},
			},
		}
		ku.Status.ObservedGeneration = ku.Generation
	})

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, newControllerNode(fakeCrtl, testNodeIP)).
		WithStatusSubresource(ku).Build()
	r := &Reconciler{
		Client:              cl,
		Scheme:              scheme,
		ControllerNamespace: testNamespace,
		TalosConfigSecret:   "talosconfig",
		HealthChecker:       &mockHealthChecker{},
		TalosClient: &mockTalosClient{
			nodeVersions: map[string]string{testNodeIP: "v1.11.0"},
		},
		VersionGetter:   &mockVersionGetter{version: testK8sVersion},
		MetricsReporter: metrics.NewReporter(),
		Now:             &fixedClock{t: now},
	}

	// Inside window — should proceed with upgrade logic
	result, err := r.Reconcile(context.Background(), reconcile.Request{
		NamespacedName: types.NamespacedName{Name: testNameStr},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter == 0 {
		t.Fatal("expected requeue for normal processing")
	}

	// Should NOT be blocked by maintenance window
	var updated tupprv1alpha1.KubernetesUpgrade
	if err := cl.Get(context.Background(), types.NamespacedName{Name: testNameStr}, &updated); err != nil {
		t.Fatalf("failed to get updated upgrade: %v", err)
	}
	if strings.Contains(updated.Status.Message, "Waiting for maintenance window") {
		t.Fatalf("should not be blocked by maintenance window inside window, message: %s", updated.Status.Message)
	}
}

func newTalosUpgrade(name string, opts ...func(*tupprv1alpha1.TalosUpgrade)) *tupprv1alpha1.TalosUpgrade {
	tu := &tupprv1alpha1.TalosUpgrade{
		ObjectMeta: metav1.ObjectMeta{
			Name:       name,
			Generation: 1,
		},
		Spec: tupprv1alpha1.TalosUpgradeSpec{
			Talos: tupprv1alpha1.TalosSpec{
				Version: "v1.12.0",
			},
		},
	}
	for _, opt := range opts {
		opt(tu)
	}
	return tu
}

func withFinalizer(tu *tupprv1alpha1.TalosUpgrade) {
	controllerutil.AddFinalizer(tu, "tuppr.home-operations.com/talos-finalizer")
}

func withPhase(phase tupprv1alpha1.JobPhase) func(*tupprv1alpha1.TalosUpgrade) {
	return func(tu *tupprv1alpha1.TalosUpgrade) {
		tu.Status.Phase = phase
		tu.Status.ObservedGeneration = tu.Generation
	}
}

func newWorkerNode(ip string) *corev1.Node {
	return &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: "worker-1",
		},
		Status: corev1.NodeStatus{
			Addresses: []corev1.NodeAddress{
				{Type: corev1.NodeInternalIP, Address: ip},
			},
		},
	}
}

func TestK8sReconcile_CompletedReentersOnLaggingNode(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseCompleted),
	)
	nodeAtTarget := newControllerNodeWithVersion("ctrl-1", testNodeIP, testK8sVersion)
	nodeLagging := newControllerNodeWithVersion("ctrl-2", "10.0.0.2", testV1330)

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, nodeAtTarget, nodeLagging).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 5*time.Second {
		t.Fatalf("expected 5s requeue after re-entering Pending, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending after detecting lagging node, got: %s", updated.Status.Phase)
	}
}

func TestK8sReconcile_CompletedStaysWhenNoDrift(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseCompleted),
	)
	node := newControllerNodeWithVersion("ctrl-1", testNodeIP, testK8sVersion)

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, node).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != time.Hour {
		t.Fatalf("expected 1h requeue when no drift, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase to remain Completed when no drift, got: %s", updated.Status.Phase)
	}
}

func TestK8sReconcile_FailedRemainsSticky(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseFailed),
	)
	node := newControllerNodeWithVersion("ctrl-1", testNodeIP, testV1330)

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, node).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 5*time.Minute {
		t.Fatalf("expected 5m requeue for sticky Failed state, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase to remain Failed (sticky), got: %s", updated.Status.Phase)
	}
}

func newLaggingWorkerNode(ip string) *corev1.Node {
	n := newWorkerNode(ip)
	n.Status.NodeInfo.KubeletVersion = testV1330
	return n
}

func TestK8sReconcile_CompletedReentersOnLaggingWorker(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseCompleted),
	)
	cpAtTarget := newControllerNodeWithVersion("ctrl-1", testNodeIP, testK8sVersion)
	workerLagging := newLaggingWorkerNode("10.0.0.5")

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, cpAtTarget, workerLagging).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 5*time.Second {
		t.Fatalf("expected 5s requeue after re-entering Pending, got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending after detecting lagging worker, got: %s", updated.Status.Phase)
	}
}

func TestK8sReconcile_PendingFromLaggingWorkerStartsUpgrade(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhasePending),
	)
	cpAtTarget := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testK8sVersion)
	workerLagging := newLaggingWorkerNode("10.0.0.5")
	tc := &mockTalosClient{nodeVersions: map[string]string{testNodeIP: testK8sVersion}}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, cpAtTarget, workerLagging).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, tc, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue after job creation, got: %v", result.RequeueAfter)
	}

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("expected upgrade job to be created when worker lags, got: %d jobs", len(jobList.Items))
	}
	if jobList.Items[0].Labels[targetNodeLabelKey] != fakeCrtl {
		t.Fatalf("expected job for %s (CP node), got: %s", fakeCrtl, jobList.Items[0].Labels[targetNodeLabelKey])
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseUpgrading {
		t.Fatalf("expected phase Upgrading (not flicker back to Completed) when worker lags, got: %s", updated.Status.Phase)
	}
}

func TestK8sReconcile_CompletedCyclesExhaustedTransitionsToFailed(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseCompleted),
		func(ku *tupprv1alpha1.KubernetesUpgrade) {
			ku.Status.CompletionCycles = upgradeaudit.MaxCompletionCycles
		},
	)
	cpAtTarget := newControllerNodeWithVersion("ctrl-1", testNodeIP, testK8sVersion)
	workerLagging := newLaggingWorkerNode("10.0.0.5")

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, cpAtTarget, workerLagging).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, &mockTalosClient{}, &mockHealthChecker{})

	reconcileK8s(t, r, "test-upgrade")

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed after exhausting completion cycles, got: %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, "never converged") {
		t.Fatalf("expected Failed message to mention non-convergence, got: %q", updated.Status.Message)
	}
}

func TestK8sReconcile_CompletedWithLaggingNodeIncrementsCycles(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseCompleted),
	)
	cpAtTarget := newControllerNodeWithVersion("ctrl-1", testNodeIP, testK8sVersion)
	workerLagging := newLaggingWorkerNode("10.0.0.5")

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, cpAtTarget, workerLagging).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, &mockTalosClient{}, &mockHealthChecker{})

	reconcileK8s(t, r, "test-upgrade")

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending after campaign restart, got: %s", updated.Status.Phase)
	}
	if updated.Status.CompletionCycles != 1 {
		t.Fatalf("expected completionCycles=1 after restart, got %d", updated.Status.CompletionCycles)
	}
}

func TestK8sReconcile_CompletedIgnoresEmptyKubeletVersion(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade",
		withK8sFinalizer,
		withK8sPhase(tupprv1alpha1.JobPhaseCompleted),
	)
	cpAtTarget := newControllerNodeWithVersion("ctrl-1", testNodeIP, testK8sVersion)
	freshWorker := newWorkerNode("10.0.0.5") // KubeletVersion not yet reported

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(ku, cpAtTarget, freshWorker).WithStatusSubresource(ku).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{version: testK8sVersion}, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileK8s(t, r, "test-upgrade")
	if result.RequeueAfter != time.Hour {
		t.Fatalf("expected 1h requeue (no false drift from empty KubeletVersion), got: %v", result.RequeueAfter)
	}

	updated := getK8sUpgrade(t, cl, "test-upgrade")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase to remain Completed, got: %s", updated.Status.Phase)
	}
}

func TestK8sFindControllerNode_FallbackWhenAllControlPlanesAtTarget(t *testing.T) {
	scheme := newTestScheme()
	cpAtTarget := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testK8sVersion)
	workerLagging := newLaggingWorkerNode("10.0.0.5")

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(cpAtTarget, workerLagging).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	name, ip, err := r.findControllerNode(context.Background(), testK8sVersion)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != fakeCrtl || ip != testNodeIP {
		t.Fatalf("expected fallback to ctrl-1 when only worker lags, got: %s/%s", name, ip)
	}
}

func TestNodeToKubernetesUpgrades_EnqueuesOnlyCompleted(t *testing.T) {
	scheme := newTestScheme()
	completed := newKubernetesUpgrade("completed-upgrade", withK8sPhase(tupprv1alpha1.JobPhaseCompleted))
	pending := newKubernetesUpgrade("pending-upgrade", withK8sPhase(tupprv1alpha1.JobPhasePending))
	failed := newKubernetesUpgrade("failed-upgrade", withK8sPhase(tupprv1alpha1.JobPhaseFailed))
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(completed, pending, failed).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	requests := r.nodeToKubernetesUpgrades(context.Background(), &corev1.Node{})
	if len(requests) != 1 {
		t.Fatalf("expected 1 reconcile request (Completed only), got: %d", len(requests))
	}
	if requests[0].Name != "completed-upgrade" {
		t.Fatalf("expected request for completed-upgrade, got: %s", requests[0].Name)
	}
}

func TestNodeToKubernetesUpgrades_EmptyWhenNoneCompleted(t *testing.T) {
	scheme := newTestScheme()
	pending := newKubernetesUpgrade("pending-upgrade", withK8sPhase(tupprv1alpha1.JobPhasePending))
	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(pending).Build()
	r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

	requests := r.nodeToKubernetesUpgrades(context.Background(), &corev1.Node{})
	if len(requests) != 0 {
		t.Fatalf("expected 0 requests when no Completed upgrades, got: %d", len(requests))
	}
}

func TestK8sReconcile_WaitsForJobOfParkedTalosUpgrade(t *testing.T) {
	scheme := newTestScheme()
	ku := newKubernetesUpgrade("test-upgrade", withK8sFinalizer, withK8sPhase(tupprv1alpha1.JobPhasePending))
	tu := &tupprv1alpha1.TalosUpgrade{
		ObjectMeta: metav1.ObjectMeta{Name: "workers", UID: "tu-uid"},
		Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tupprv1alpha1.JobPhaseMaintenanceWindow},
	}
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:            "workers-job",
			Namespace:       testNamespace,
			Labels:          map[string]string{appPartOfLabelKey: appPartOfTuppr},
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(tu, tupprv1alpha1.GroupVersion.WithKind("TalosUpgrade"))},
		},
		Status: batchv1.JobStatus{Active: 1},
	}
	node := newControllerNodeWithVersion(fakeCrtl, testNodeIP, testV1330)
	for name, cached := range map[string][]client.Object{
		"cached":               {ku, tu, node, job},
		"not yet in the cache": {ku, tu, node},
	} {
		t.Run(name, func(t *testing.T) {
			cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(cached...).WithStatusSubresource(ku, tu).Build()
			r := newK8sReconciler(cl, &mockVersionGetter{version: testV1330},
				&mockTalosClient{nodeVersions: map[string]string{testNodeIP: testV1330}}, &mockHealthChecker{})
			r.APIReader = fake.NewClientBuilder().WithScheme(scheme).WithObjects(ku, tu, job).Build()

			reconcileK8s(t, r, "test-upgrade")

			updated := getK8sUpgrade(t, cl, "test-upgrade")
			if cond := findK8sCondition(updated.Status.Conditions, tupprv1alpha1.ConditionTypeProgressing); cond == nil || cond.Reason != upgradeaudit.ReasonWaitingForOtherUpgrade {
				t.Fatalf("expected Reason=%s, got %s %q", upgradeaudit.ReasonWaitingForOtherUpgrade, updated.Status.Phase, updated.Status.Message)
			}
		})
	}
}

func TestK8sReconcile_ReportsReconcileErrorInStatus(t *testing.T) {
	tests := []struct {
		name       string
		failList   client.ObjectList
		errMsg     string
		wantReason string
	}{
		{name: "FindActiveJob", failList: &batchv1.JobList{}, errMsg: "simulated job list failure", wantReason: upgradeaudit.ReasonFindActiveJobs},
		{name: "CheckNodeVersions", failList: &corev1.NodeList{}, errMsg: "simulated node list failure", wantReason: upgradeaudit.ReasonCheckNodeVersions},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			// An active phase, because the coordination check lists Jobs too.
			ku := newKubernetesUpgrade("test-upgrade", withK8sFinalizer, withK8sPhase(tupprv1alpha1.JobPhaseHealthChecking))
			target := fmt.Sprintf("%T", tt.failList)
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(ku).WithStatusSubresource(ku).
				WithInterceptorFuncs(interceptor.Funcs{
					List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
						if fmt.Sprintf("%T", list) == target {
							return fmt.Errorf("%s", tt.errMsg)
						}
						return c.List(ctx, list, opts...)
					},
				}).Build()
			r := newK8sReconciler(cl, &mockVersionGetter{}, &mockTalosClient{}, &mockHealthChecker{})

			result := reconcileK8s(t, r, "test-upgrade")
			if result.RequeueAfter != 1*time.Minute {
				t.Fatalf("expected 1m requeue, got: %v", result.RequeueAfter)
			}

			updated := getK8sUpgrade(t, cl, "test-upgrade")
			if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
				t.Fatalf("expected phase Pending, got: %s", updated.Status.Phase)
			}
			cond := findK8sCondition(updated.Status.Conditions, tupprv1alpha1.ConditionTypeProgressing)
			if cond == nil {
				t.Fatal("missing Progressing condition")
				return
			}
			if cond.Reason != tt.wantReason {
				t.Fatalf("expected Reason=%s, got %s", tt.wantReason, cond.Reason)
			}
			if !strings.Contains(updated.Status.Message, tt.errMsg) {
				t.Fatalf("expected message to include the underlying error, got: %s", updated.Status.Message)
			}
		})
	}
}

func gatherProgressingSeries(t *testing.T, upgradeType, name string) (string, float64, bool) {
	t.Helper()
	families, err := ctrlmetrics.Registry.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	for _, mf := range families {
		if mf.GetName() != "tuppr_upgrade_progressing" {
			continue
		}
		for _, m := range mf.GetMetric() {
			labels := map[string]string{}
			for _, lp := range m.GetLabel() {
				labels[lp.GetName()] = lp.GetValue()
			}
			if labels["upgrade_type"] == upgradeType && labels["name"] == name {
				return labels["reason"], m.GetGauge().GetValue(), true
			}
		}
	}
	return "", 0, false
}

func TestSyncMetricsFromStatusReemitsProgressing(t *testing.T) {
	r := &Reconciler{MetricsReporter: metrics.NewReporter()}
	ku := &tupprv1alpha1.KubernetesUpgrade{
		ObjectMeta: metav1.ObjectMeta{Name: "reseed-kubernetes"},
		Status: tupprv1alpha1.KubernetesUpgradeStatus{
			Phase: tupprv1alpha1.JobPhasePending,
			Conditions: []metav1.Condition{{
				Type:   tupprv1alpha1.ConditionTypeProgressing,
				Status: metav1.ConditionFalse,
				Reason: upgradeaudit.ReasonSuspended,
			}},
		},
	}

	r.syncMetricsFromStatus(ku)

	reason, value, found := gatherProgressingSeries(t, metrics.UpgradeTypeKubernetes, "reseed-kubernetes")
	if !found {
		t.Fatal("expected tuppr_upgrade_progressing series after syncMetricsFromStatus")
	}
	if reason != upgradeaudit.ReasonSuspended || value != 0 {
		t.Fatalf("progressing = {reason: %s, value: %v}, want {%s, 0}", reason, value, upgradeaudit.ReasonSuspended)
	}
}

package coordination

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	tupprv1alpha1 "github.com/home-operations/tuppr/api/v1alpha1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/home-operations/tuppr/internal/controller/jobs"
)

const (
	talosUpgradeName    = "talos-upgrade"
	k8sUpgradeName      = "k8s-upgrade"
	talosWorkerWestName = "talos-worker-west"
	testNamespace       = "tuppr-system"
)

func newTestScheme() *runtime.Scheme {
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	_ = batchv1.AddToScheme(scheme)
	_ = tupprv1alpha1.AddToScheme(scheme)
	return scheme
}

func TestIsAnotherUpgradeActive(t *testing.T) {
	scheme := newTestScheme()

	tests := []struct {
		name            string
		currentName     string // Name of the resource being reconciled
		currentType     string
		existingObjects []client.Object
		wantBlocked     bool
		wantMessagePart string
	}{
		// --- Scenarios where Talos is checking (Cross-Type: K8s) ---
		{
			name:            "Talos checks: No K8s upgrade exists",
			currentName:     talosUpgradeName,
			currentType:     UpgradeTypeTalos,
			existingObjects: []client.Object{},
			wantBlocked:     false,
		},
		{
			name:        "Talos checks: K8s upgrade is Pending (Should NOT block)",
			currentName: talosUpgradeName,
			currentType: UpgradeTypeTalos,
			existingObjects: []client.Object{
				&tupprv1alpha1.KubernetesUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: k8sUpgradeName},
					Status:     tupprv1alpha1.KubernetesUpgradeStatus{Phase: tupprv1alpha1.JobPhasePending},
				},
			},
			wantBlocked: false,
		},
		{
			name:        "Talos checks: K8s upgrade is Upgrading (SHOULD block)",
			currentName: talosUpgradeName,
			currentType: UpgradeTypeTalos,
			existingObjects: []client.Object{
				&tupprv1alpha1.KubernetesUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: k8sUpgradeName},
					Status:     tupprv1alpha1.KubernetesUpgradeStatus{Phase: tupprv1alpha1.JobPhaseUpgrading},
				},
			},
			wantBlocked:     true,
			wantMessagePart: "Waiting for KubernetesUpgrade",
		},

		// --- Scenarios where Talos is checking (Same-Type: Queuing) ---
		{
			name:        "Talos checks: Another Talos plan is Upgrading (SHOULD block)",
			currentName: talosWorkerWestName,
			currentType: UpgradeTypeTalos,
			existingObjects: []client.Object{
				&tupprv1alpha1.TalosUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: "talos-worker-east"},
					Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tupprv1alpha1.JobPhaseUpgrading},
				},
			},
			wantBlocked:     true,
			wantMessagePart: "Waiting for another TalosUpgrade plan",
		},
		{
			name:        "Talos checks: Another Talos plan is Pending (Should NOT block - race resolved by controller order)",
			currentName: talosWorkerWestName,
			currentType: UpgradeTypeTalos,
			existingObjects: []client.Object{
				&tupprv1alpha1.TalosUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: "talos-worker-east"},
					Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tupprv1alpha1.JobPhasePending},
				},
			},
			wantBlocked: false,
		},
		{
			name:        "Talos checks: Self is Upgrading (Should NOT block)",
			currentName: talosWorkerWestName,
			currentType: UpgradeTypeTalos,
			existingObjects: []client.Object{
				&tupprv1alpha1.TalosUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: talosWorkerWestName},
					Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tupprv1alpha1.JobPhaseUpgrading},
				},
			},
			wantBlocked: false,
		},

		// --- Scenarios where Kubernetes is checking ---
		{
			name:            "K8s checks: No Talos upgrade exists",
			currentName:     k8sUpgradeName,
			currentType:     UpgradeTypeKubernetes,
			existingObjects: []client.Object{},
			wantBlocked:     false,
		},
		{
			name:        "K8s checks: Talos upgrade is Upgrading (SHOULD block)",
			currentName: k8sUpgradeName,
			currentType: UpgradeTypeKubernetes,
			existingObjects: []client.Object{
				&tupprv1alpha1.TalosUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: talosUpgradeName},
					Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tupprv1alpha1.JobPhaseUpgrading},
				},
			},
			wantBlocked:     true,
			wantMessagePart: "Waiting for TalosUpgrade",
		},
		{
			name:        "K8s checks: Talos upgrade is Pending (SHOULD block)",
			currentName: k8sUpgradeName,
			currentType: UpgradeTypeKubernetes,
			existingObjects: []client.Object{
				&tupprv1alpha1.TalosUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: talosUpgradeName},
					Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tupprv1alpha1.JobPhasePending},
				},
			},
			wantBlocked:     true,
			wantMessagePart: "Waiting for TalosUpgrade",
		},
		{
			name:        "K8s checks: Talos upgrade is Completed with an unobserved spec change (SHOULD block)",
			currentName: k8sUpgradeName,
			currentType: UpgradeTypeKubernetes,
			existingObjects: []client.Object{
				&tupprv1alpha1.TalosUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: talosUpgradeName, Generation: 2},
					Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tupprv1alpha1.JobPhaseCompleted, ObservedGeneration: 1},
				},
			},
			wantBlocked: true,
		},
		{
			name:        "K8s checks: Talos upgrade is Completed with its spec observed (Should NOT block)",
			currentName: k8sUpgradeName,
			currentType: UpgradeTypeKubernetes,
			existingObjects: []client.Object{
				&tupprv1alpha1.TalosUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: talosUpgradeName, Generation: 2},
					Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tupprv1alpha1.JobPhaseCompleted, ObservedGeneration: 2},
				},
			},
			wantBlocked: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tt.existingObjects...).Build()

			// Updated call with currentName
			blocked, msg, err := IsAnotherUpgradeActive(context.Background(), cl, testNamespace, tt.currentName, tt.currentType)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if blocked != tt.wantBlocked {
				t.Errorf("IsAnotherUpgradeActive() blocked = %v, want %v", blocked, tt.wantBlocked)
			}

			if tt.wantBlocked && !strings.Contains(msg, tt.wantMessagePart) {
				t.Errorf("expected message to contain %q, got %q", tt.wantMessagePart, msg)
			}
		})
	}
}

func TestClaim(t *testing.T) {
	scheme := newTestScheme()
	errClaim := errors.New("status write failed")

	tests := []struct {
		name         string
		currentPhase tupprv1alpha1.JobPhase
		cachedPhase  tupprv1alpha1.JobPhase
		otherPhase   tupprv1alpha1.JobPhase
		claimErr     error
		wantBlocked  bool
		wantClaimed  bool
		wantErr      error
	}{
		{
			name:         "claims when no other upgrade is active",
			currentPhase: tupprv1alpha1.JobPhasePending,
			cachedPhase:  tupprv1alpha1.JobPhasePending,
			otherPhase:   tupprv1alpha1.JobPhaseCompleted,
			wantClaimed:  true,
		},
		{
			name:         "does not claim while another upgrade is active",
			currentPhase: tupprv1alpha1.JobPhasePending,
			cachedPhase:  tupprv1alpha1.JobPhasePending,
			otherPhase:   tupprv1alpha1.JobPhaseUpgrading,
			wantBlocked:  true,
		},
		{
			name:         "returns the claim error",
			currentPhase: tupprv1alpha1.JobPhasePending,
			cachedPhase:  tupprv1alpha1.JobPhasePending,
			otherPhase:   tupprv1alpha1.JobPhaseCompleted,
			claimErr:     errClaim,
			wantClaimed:  true,
			wantErr:      errClaim,
		},
		{
			name:         "keeps a turn the caller already holds",
			currentPhase: tupprv1alpha1.JobPhaseHealthChecking,
			cachedPhase:  tupprv1alpha1.JobPhaseHealthChecking,
			otherPhase:   tupprv1alpha1.JobPhaseCompleted,
		},
		{
			name:         "keeps a held turn the cache has not seen",
			currentPhase: tupprv1alpha1.JobPhaseHealthChecking,
			cachedPhase:  tupprv1alpha1.JobPhasePending,
			otherPhase:   tupprv1alpha1.JobPhaseCompleted,
		},
		{
			name:         "rejects a cached active phase the caller no longer has",
			currentPhase: tupprv1alpha1.JobPhasePending,
			cachedPhase:  tupprv1alpha1.JobPhaseHealthChecking,
			otherPhase:   tupprv1alpha1.JobPhaseUpgrading,
			wantErr:      ErrStalePhase,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(
				&tupprv1alpha1.TalosUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: talosUpgradeName},
					Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tt.currentPhase},
				},
				&tupprv1alpha1.KubernetesUpgrade{
					ObjectMeta: metav1.ObjectMeta{Name: k8sUpgradeName},
					Status:     tupprv1alpha1.KubernetesUpgradeStatus{Phase: tt.otherPhase},
				},
			).Build()

			claimed := false
			blocked, _, err := Claim(context.Background(), cl, testNamespace, talosUpgradeName, UpgradeTypeTalos, tt.cachedPhase, func() error {
				claimed = true
				return tt.claimErr
			})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Claim() error = %v, want %v", err, tt.wantErr)
			}
			if blocked != tt.wantBlocked {
				t.Errorf("Claim() blocked = %v, want %v", blocked, tt.wantBlocked)
			}
			if claimed != tt.wantClaimed {
				t.Errorf("claim called = %v, want %v", claimed, tt.wantClaimed)
			}
		})
	}
}

func TestClaim_FailsWhenTheCallerIsGone(t *testing.T) {
	cl := fake.NewClientBuilder().WithScheme(newTestScheme()).Build()

	_, _, err := Claim(context.Background(), cl, testNamespace, k8sUpgradeName, UpgradeTypeKubernetes, tupprv1alpha1.JobPhasePending, func() error {
		t.Fatal("claim must not run for an upgrade that does not exist")
		return nil
	})
	if err == nil {
		t.Fatal("expected an error for a missing KubernetesUpgrade")
	}
}

// slowReader widens the gap between the check and the claim so that, without
// the lock in Claim, both callers pass the check before either one claims.
type slowReader struct {
	client.Reader
}

func (r slowReader) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	err := r.Reader.List(ctx, list, opts...)
	time.Sleep(5 * time.Millisecond)
	return err
}

func TestClaim_OnlyOneOfTwoConcurrentUpgradesClaims(t *testing.T) {
	scheme := newTestScheme()
	ctx := context.Background()

	tu := &tupprv1alpha1.TalosUpgrade{
		ObjectMeta: metav1.ObjectMeta{Name: talosUpgradeName},
		Status:     tupprv1alpha1.TalosUpgradeStatus{Phase: tupprv1alpha1.JobPhaseCompleted},
	}
	ku := &tupprv1alpha1.KubernetesUpgrade{
		ObjectMeta: metav1.ObjectMeta{Name: k8sUpgradeName},
		Status:     tupprv1alpha1.KubernetesUpgradeStatus{Phase: tupprv1alpha1.JobPhasePending},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tu, ku).WithStatusSubresource(tu, ku).Build()
	reader := slowReader{cl}

	var wg sync.WaitGroup
	blocked := make([]bool, 2)
	errs := make([]error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		blocked[0], _, errs[0] = Claim(ctx, reader, testNamespace, talosUpgradeName, UpgradeTypeTalos, tu.Status.Phase, func() error {
			claimed := tu.DeepCopy()
			claimed.Status.Phase = tupprv1alpha1.JobPhaseHealthChecking
			return cl.Status().Update(ctx, claimed)
		})
	}()
	go func() {
		defer wg.Done()
		blocked[1], _, errs[1] = Claim(ctx, reader, testNamespace, k8sUpgradeName, UpgradeTypeKubernetes, ku.Status.Phase, func() error {
			claimed := ku.DeepCopy()
			claimed.Status.Phase = tupprv1alpha1.JobPhaseHealthChecking
			return cl.Status().Update(ctx, claimed)
		})
	}()
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("Claim() %d returned unexpected error: %v", i, err)
		}
	}
	if blocked[0] == blocked[1] {
		t.Fatalf("expected exactly one upgrade to claim, got talos blocked = %v, kubernetes blocked = %v", blocked[0], blocked[1])
	}
}

func TestIsAnotherUpgradeActive_RunningJobs(t *testing.T) {
	const talosKind, k8sKind = "TalosUpgrade", "KubernetesUpgrade"
	succeeded := batchv1.JobStatus{Succeeded: 1}
	tests := []struct {
		name        string
		currentType string
		ownerKind   string
		ownerName   string
		namespace   string
		status      batchv1.JobStatus
		want        string
	}{
		{name: "Talos waits for a suspended KubernetesUpgrade's Job", currentType: UpgradeTypeTalos, ownerKind: k8sKind, ownerName: k8sUpgradeName, want: "KubernetesUpgrade 'k8s-upgrade'"},
		{name: "Talos waits for another plan's Job", currentType: UpgradeTypeTalos, ownerKind: talosKind, ownerName: talosWorkerWestName, want: "TalosUpgrade 'talos-worker-west'"},
		{name: "Kubernetes waits for a TalosUpgrade's Job", currentType: UpgradeTypeKubernetes, ownerKind: talosKind, ownerName: talosUpgradeName, want: "TalosUpgrade 'talos-upgrade'"},
		{name: "Talos ignores its own Job", currentType: UpgradeTypeTalos, ownerKind: talosKind, ownerName: talosUpgradeName},
		{name: "Kubernetes ignores its own Job", currentType: UpgradeTypeKubernetes, ownerKind: k8sKind, ownerName: k8sUpgradeName},
		{name: "a finished Job does not block", currentType: UpgradeTypeTalos, ownerKind: k8sKind, ownerName: k8sUpgradeName, status: succeeded},
		{name: "a Job in another namespace does not block", currentType: UpgradeTypeTalos, ownerKind: k8sKind, ownerName: k8sUpgradeName, namespace: "elsewhere"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			namespace := tt.namespace
			if namespace == "" {
				namespace = testNamespace
			}
			isController := true
			job := &batchv1.Job{
				ObjectMeta: metav1.ObjectMeta{
					Name:            "job",
					Namespace:       namespace,
					Labels:          map[string]string{jobs.AppPartOfLabelKey: jobs.AppPartOfTuppr},
					OwnerReferences: []metav1.OwnerReference{{Kind: tt.ownerKind, Name: tt.ownerName, UID: "uid", Controller: &isController}},
				},
				Status: tt.status,
			}
			currentName := talosUpgradeName
			if tt.currentType == UpgradeTypeKubernetes {
				currentName = k8sUpgradeName
			}
			cl := fake.NewClientBuilder().WithScheme(newTestScheme()).WithObjects(job).Build()

			blocked, message, err := IsAnotherUpgradeActive(context.Background(), cl, testNamespace, currentName, tt.currentType)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if blocked != (tt.want != "") || !strings.Contains(message, tt.want) {
				t.Fatalf("expected a wait for %q, got blocked=%t %q", tt.want, blocked, message)
			}
		})
	}
}

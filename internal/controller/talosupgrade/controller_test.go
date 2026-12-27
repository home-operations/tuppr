package talosupgrade

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tupprv1alpha1 "github.com/home-operations/tuppr/api/v1alpha1"
	"github.com/home-operations/tuppr/internal/constants"
	"github.com/home-operations/tuppr/internal/controller/nodeutil"
	"github.com/home-operations/tuppr/internal/controller/upgradeaudit"
	"github.com/home-operations/tuppr/internal/healthcheck"
	"github.com/home-operations/tuppr/internal/metrics"
	"github.com/home-operations/tuppr/internal/notification"
	"github.com/home-operations/tuppr/internal/talos"
	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	ctrlmetrics "sigs.k8s.io/controller-runtime/pkg/metrics"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
)

const (
	fakeNodeA = "node-a"
	fakeNodeB = "node-b"
	fakeNodeC = "node-c"

	fakeTalosVersion = "v1.12.0"

	testabc                 = "abc"
	testNamespace           = "default"
	testNodeIP1             = "10.0.0.1"
	testNodeIP2             = "10.0.0.2"
	testNodeIP3             = "10.0.0.3"
	testCustomSchematic     = "custom-schematic-id"
	testFactoryInstaller    = "factory.talos.dev/installer:v1.10.0"
	testFactoryHcloudAbcV11 = "factory.talos.dev/hcloud-installer/abc:v1.11.0"
	testFactoryAwsURL       = "factory.talos.dev/aws-installer"
	testInstallerV111       = "ghcr.io/siderolabs/installer:v1.11.0"
	testCronEvery2          = "0 2 * * *"
	testTimezoneUTC         = "UTC"
	testLabelTier           = "tier"
	testLabelBackend        = "backend"
	testNodeAlpha           = "node-alpha"
	testNodeBeta            = "node-beta"
	testNodeCharlie         = "node-charlie"
	testJobName1            = "test-upgrade-node-1-abcd1234"
	testJobNameNodeA        = "test-upgrade-node-a-12345"
	testJobNodeA            = "job-node-a"
	testUpgradeName         = "test-upgrade"
	testNameStr             = "test"
	testInstallerABC        = "factory.talos.dev/installer/abc:v1.10.0"
	testPlatformHcloud      = "hcloud"
	testPlatformContainer   = "container"
	testV114Talos           = "v1.14.0"
)

type mockTalosClient struct {
	nodeVersions      map[string]string
	nodeVersionErrs   map[string]error
	installImages     map[string]string
	extensions        map[string]talos.ExtensionInfo
	platforms         map[string]string
	checkReadyErr     error
	getVersionErr     error
	getInstallErr     error
	getExtensionsErr  error
	getPlatformErr    error
	patchCalls        []string
	patchImageErr     error
	pullCalls         []string
	pullImageRefs     map[string]string
	pullErrs          map[string]error
	pullErr           error
	machineReadyErrs  map[string]error
	machineReadyCalls []string
	etcdErr           error
	etcdBlock         bool
	etcdCalls         [][]string
}

func (m *mockTalosClient) GetNodeVersion(ctx context.Context, nodeIP string) (string, error) {
	if m.getVersionErr != nil {
		return "", m.getVersionErr
	}
	if err, ok := m.nodeVersionErrs[nodeIP]; ok {
		return "", err
	}
	if v, ok := m.nodeVersions[nodeIP]; ok {
		return v, nil
	}
	return "", fmt.Errorf("node %s not found", nodeIP)
}

func (m *mockTalosClient) CheckNodeReady(ctx context.Context, nodeIP, nodeName string) error {
	return m.checkReadyErr
}

func (m *mockTalosClient) GetNodeInstallImage(ctx context.Context, nodeIP string) (string, error) {
	if m.getInstallErr != nil {
		return "", m.getInstallErr
	}
	if img, ok := m.installImages[nodeIP]; ok {
		return img, nil
	}
	return "", fmt.Errorf("install image not found for %s", nodeIP)
}

func (m *mockTalosClient) GetNodeExtensions(ctx context.Context, nodeIP string) (talos.ExtensionInfo, error) {
	if m.getExtensionsErr != nil {
		return talos.ExtensionInfo{}, m.getExtensionsErr
	}
	if e, ok := m.extensions[nodeIP]; ok {
		return e, nil
	}
	return talos.ExtensionInfo{}, nil
}

func (m *mockTalosClient) GetNodePlatform(ctx context.Context, nodeIP string) (string, error) {
	if m.getPlatformErr != nil {
		return "", m.getPlatformErr
	}
	if platform, ok := m.platforms[nodeIP]; ok {
		return platform, nil
	}
	return "", fmt.Errorf("platform not found for %s", nodeIP)
}

func (m *mockTalosClient) PatchNodeInstallImage(ctx context.Context, nodeIP, newImage string) error {
	m.patchCalls = append(m.patchCalls, nodeIP)
	return m.patchImageErr
}

func (m *mockTalosClient) PullImage(ctx context.Context, nodeIP, imageRef string) error {
	m.pullCalls = append(m.pullCalls, nodeIP)
	if m.pullImageRefs == nil {
		m.pullImageRefs = map[string]string{}
	}
	m.pullImageRefs[nodeIP] = imageRef
	if err, ok := m.pullErrs[nodeIP]; ok {
		return err
	}
	return m.pullErr
}

func (m *mockTalosClient) CheckMachineReady(ctx context.Context, nodeIP string) error {
	m.machineReadyCalls = append(m.machineReadyCalls, nodeIP)
	return m.machineReadyErrs[nodeIP]
}

func (m *mockTalosClient) CheckEtcdHealthy(ctx context.Context, controlPlaneIPs []string) error {
	m.etcdCalls = append(m.etcdCalls, controlPlaneIPs)
	if m.etcdBlock {
		<-ctx.Done()
		return ctx.Err()
	}
	return m.etcdErr
}

type mockHealthChecker struct {
	err   error
	calls int
	got   []tupprv1alpha1.HealthCheckSpec
}

func (m *mockHealthChecker) CheckHealth(ctx context.Context, healthChecks []tupprv1alpha1.HealthCheckSpec) error {
	m.calls++
	m.got = healthChecks
	return m.err
}

type mockNotifier struct {
	calls       int
	lastTitle   string
	lastMessage string
	sendErr     error
}

func (m *mockNotifier) Send(title, message string) error {
	m.calls++
	m.lastTitle = title
	m.lastMessage = message
	return m.sendErr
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

// failedJobStatus mimics the job controller declaring the Job Failed.
func failedJobStatus(failed int32) batchv1.JobStatus {
	return batchv1.JobStatus{
		Failed: failed,
		Conditions: []batchv1.JobCondition{{
			Type:   batchv1.JobFailed,
			Status: corev1.ConditionTrue,
		}},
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
				Version: fakeTalosVersion,
			},
		},
	}
	for _, opt := range opts {
		opt(tu)
	}
	return tu
}

func withFinalizer(tu *tupprv1alpha1.TalosUpgrade) {
	controllerutil.AddFinalizer(tu, TalosUpgradeFinalizer)
}

func withPhase(phase tupprv1alpha1.JobPhase) func(*tupprv1alpha1.TalosUpgrade) {
	return func(tu *tupprv1alpha1.TalosUpgrade) {
		tu.Status.Phase = phase
		tu.Status.ObservedGeneration = tu.Generation
	}
}

func withAnnotation(key, value string) func(*tupprv1alpha1.TalosUpgrade) {
	return func(tu *tupprv1alpha1.TalosUpgrade) {
		if tu.Annotations == nil {
			tu.Annotations = map[string]string{}
		}
		tu.Annotations[key] = value
	}
}

func withGeneration(gen, observed int64) func(*tupprv1alpha1.TalosUpgrade) { //nolint:unparam
	return func(tu *tupprv1alpha1.TalosUpgrade) {
		tu.Generation = gen
		tu.Status.ObservedGeneration = observed
	}
}

func withFailedNodes(nodes ...string) func(*tupprv1alpha1.TalosUpgrade) {
	return func(tu *tupprv1alpha1.TalosUpgrade) {
		for _, n := range nodes {
			tu.Status.FailedNodes = append(tu.Status.FailedNodes, tupprv1alpha1.NodeUpgradeStatus{
				NodeName:  n,
				LastError: "test failure",
			})
		}
	}
}

func withCompletedNodes(nodes ...string) func(*tupprv1alpha1.TalosUpgrade) {
	return func(tu *tupprv1alpha1.TalosUpgrade) {
		tu.Status.CompletedNodes = nodes
	}
}

func withRebootingNodes(deadline time.Time, nodes ...string) func(*tupprv1alpha1.TalosUpgrade) {
	return func(tu *tupprv1alpha1.TalosUpgrade) {
		for _, n := range nodes {
			tu.Status.RebootingNodes = append(tu.Status.RebootingNodes, tupprv1alpha1.NodeRebootStatus{
				NodeName: n,
				Deadline: metav1.NewTime(deadline),
			})
		}
	}
}

//nolint:unparam
func withParallelism(p int32) func(*tupprv1alpha1.TalosUpgrade) {
	return func(tu *tupprv1alpha1.TalosUpgrade) {
		tu.Spec.Parallelism = &p
	}
}

func newNode(name, ip string) *corev1.Node {
	return &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
		},
		Status: corev1.NodeStatus{
			Addresses: []corev1.NodeAddress{
				{Type: corev1.NodeInternalIP, Address: ip},
			},
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionTrue},
			},
		},
	}
}

func newTalosReconciler(cl client.Client, scheme *runtime.Scheme, talosClient TalosClient, healthChecker HealthCheckRunner) *Reconciler {
	return &Reconciler{
		Client:              cl,
		Scheme:              scheme,
		TalosConfigSecret:   "test-talosconfig",
		ControllerNamespace: testNamespace,
		TalosClient:         talosClient,
		HealthChecker:       healthChecker,
		MetricsReporter:     metrics.NewReporter(),
		Now:                 &nodeutil.Clock{},
		ImageChecker:        &mockImageChecker{availableImages: nil},
		Renderer:            notification.DefaultRenderer(),
	}
}

func getTalosUpgrade(t *testing.T, cl client.Client, name string) *tupprv1alpha1.TalosUpgrade { //nolint:unparam
	t.Helper()
	var tu tupprv1alpha1.TalosUpgrade
	if err := cl.Get(context.Background(), types.NamespacedName{Name: name}, &tu); err != nil {
		t.Fatalf("failed to get TalosUpgrade %q: %v", name, err)
	}
	return &tu
}

func reconcileTalos(t *testing.T, r *Reconciler, name string) ctrl.Result { //nolint:unparam
	t.Helper()
	result, err := r.Reconcile(context.Background(), reconcile.Request{
		NamespacedName: types.NamespacedName{Name: name},
	})
	if err != nil {
		t.Fatalf("Reconcile() returned unexpected error: %v", err)
	}
	return result
}

func TestTalosReconcile_AddsFinalizer(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if !controllerutil.ContainsFinalizer(updated, TalosUpgradeFinalizer) {
		t.Fatal("expected finalizer to be added")
	}
}

func TestTalosReconcile_SuspendAnnotation(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
		withAnnotation(constants.SuspendAnnotation, "maintenance window"),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Minute {
		t.Fatalf("expected 30m requeue, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending, got: %s", updated.Status.Phase)
	}
	if updated.Status.Message == "" {
		t.Fatal("expected non-empty status message explaining suspension")
	}
}

func TestTalosReconcile_SpecChangeWhileSuspendedRestartsRun(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseCompleted),
		withGeneration(2, 1),
		withCompletedNodes(fakeNodeA),
		withAnnotation(constants.SuspendAnnotation, "true"),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)
	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if len(updated.Status.CompletedNodes) != 0 {
		t.Fatalf("expected the spec change to clear completedNodes, got: %v", updated.Status.CompletedNodes)
	}
	if updated.Status.ObservedGeneration != 2 || !strings.Contains(updated.Status.Message, "suspended") {
		t.Fatalf("expected the new generation observed and the run suspended, got: %d %q", updated.Status.ObservedGeneration, updated.Status.Message)
	}

	// Every status write wakes the controller again.
	reconcileTalos(t, r, testUpgradeName)
	if again := getTalosUpgrade(t, cl, testUpgradeName); again.ResourceVersion != updated.ResourceVersion {
		t.Fatal("expected no further writes while suspended")
	}
}

func TestTalosReconcile_ResetSurvivesFailedStatusWrite(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseFailed),
		withFailedNodes(fakeNodeA),
		withAnnotation(constants.ResetAnnotation, "true"),
	)
	failing := true
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).
		WithInterceptorFuncs(interceptor.Funcs{
			SubResourcePatch: func(ctx context.Context, c client.Client, subResourceName string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
				if failing {
					return errors.New("status write failed")
				}
				return c.SubResource(subResourceName).Patch(ctx, obj, patch, opts...)
			},
		}).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	if _, err := r.Reconcile(context.Background(), reconcile.Request{NamespacedName: types.NamespacedName{Name: testUpgradeName}}); err == nil {
		t.Fatal("expected the failed status write to be returned")
	}
	failing = false
	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending || len(updated.Status.FailedNodes) != 0 {
		t.Fatalf("expected the reset applied on the retry, got %s and %v", updated.Status.Phase, updated.Status.FailedNodes)
	}
	if _, exists := updated.Annotations[constants.ResetAnnotation]; exists {
		t.Fatal("expected reset annotation to be removed")
	}
}

// Nodes that already run the target version are recorded without a new phase or
// message, so a second reset can find both unchanged from the first one.
func TestTalosReconcile_SecondResetClearsProgress(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withCompletedNodes(fakeNodeA),
		withAnnotation(constants.ResetAnnotation, "true"),
	)
	tu.Status.Message = resetMessage
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()

	reconcileTalos(t, newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{}), testUpgradeName)

	if completed := getTalosUpgrade(t, cl, testUpgradeName).Status.CompletedNodes; len(completed) != 0 {
		t.Fatalf("expected completedNodes cleared, got: %v", completed)
	}
}

func TestTalosReconcile_ResetKeepsConcurrentSuspend(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseFailed),
		withAnnotation(constants.ResetAnnotation, "true"),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).
		WithInterceptorFuncs(interceptor.Funcs{
			SubResourcePatch: func(ctx context.Context, c client.Client, subResourceName string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
				edited := &tupprv1alpha1.TalosUpgrade{}
				if err := c.Get(ctx, client.ObjectKeyFromObject(obj), edited); err != nil {
					return err
				}
				edited.Annotations[constants.SuspendAnnotation] = "concurrent edit"
				if err := c.Update(ctx, edited); err != nil {
					return err
				}
				return c.SubResource(subResourceName).Patch(ctx, obj, patch, opts...)
			},
		}).Build()
	reconcileTalos(t, newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{}), testUpgradeName)

	annotations := getTalosUpgrade(t, cl, testUpgradeName).Annotations
	if _, exists := annotations[constants.SuspendAnnotation]; !exists {
		t.Fatal("expected the suspend annotation added during the reset to survive")
	}
	if _, exists := annotations[constants.ResetAnnotation]; exists {
		t.Fatal("expected reset annotation to be removed")
	}
}

func TestTalosReconcile_RejectedResetRemovalWritesStatusOnce(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseFailed),
		withAnnotation(constants.ResetAnnotation, "true"),
	)
	statusWrites := 0
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).
		WithInterceptorFuncs(interceptor.Funcs{
			Patch: func(context.Context, client.WithWatch, client.Object, client.Patch, ...client.PatchOption) error {
				return errors.New("rejected by the webhook")
			},
			SubResourcePatch: func(ctx context.Context, c client.Client, subResourceName string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
				statusWrites++
				return c.SubResource(subResourceName).Patch(ctx, obj, patch, opts...)
			},
		}).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	for range 3 {
		if _, err := r.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKeyFromObject(tu)}); err == nil {
			t.Fatal("expected the rejected annotation removal to be returned")
		}
	}
	if statusWrites != 1 {
		t.Fatalf("expected one status write, got %d", statusWrites)
	}
}

func TestTalosReconcile_ResetAnnotation(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseFailed),
		withAnnotation(constants.ResetAnnotation, upgradingLabelValue),
		withFailedNodes(fakeNodeA),
		withCompletedNodes(fakeNodeB),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if _, exists := updated.Annotations[constants.ResetAnnotation]; exists {
		t.Fatal("expected reset annotation to be removed")
	}
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase reset to Pending, got: %s", updated.Status.Phase)
	}
	if updated.Status.Message != "Reset requested via annotation" {
		t.Fatalf("expected reset message, got: %s", updated.Status.Message)
	}
	if len(updated.Status.CompletedNodes) != 0 {
		t.Fatalf("expected completedNodes to be cleared, got: %v", updated.Status.CompletedNodes)
	}
	if len(updated.Status.FailedNodes) != 0 {
		t.Fatalf("expected failedNodes to be cleared, got: %v", updated.Status.FailedNodes)
	}
}

func TestTalosReconcile_NodeVersionOverride(t *testing.T) {
	scheme := newTestScheme()
	// Global target is fakeTalosVersion (v1.12.0)
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)

	// Node is already at v1.12.0 (matches global), so normally wouldn't upgrade.
	// But we add an annotation requesting v1.12.1
	node := newNode(fakeNodeA, testNodeIP1)
	node.Annotations = map[string]string{
		constants.VersionAnnotation: testV121,
	}

	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: fakeTalosVersion}, // Node is at v1.12.0
		// The controller will fetch the current image to get the base
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/installer/b55fbf4fdc6aec0c43e108cc8bde16d5533fbdeec3cb114ff3913ed9e8d019fe:v1.12.0"},
	}

	// We must mock that the specific overridden image is available
	ic := &mockImageChecker{
		availableImages: map[string]bool{
			"factory.talos.dev/installer/b55fbf4fdc6aec0c43e108cc8bde16d5533fbdeec3cb114ff3913ed9e8d019fe:v1.12.1": true,
		},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	r.ImageChecker = ic

	// Run Reconcile
	result := reconcileTalos(t, r, testUpgradeName)

	// Expect job creation (30s requeue)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue (job creation), got: %v", result.RequeueAfter)
	}

	// Verify the job uses the OVERRIDDEN version
	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatal("expected 1 job created")
	}

	container := jobList.Items[0].Spec.Template.Spec.Containers[0]
	expectedArg := "--image=factory.talos.dev/installer/b55fbf4fdc6aec0c43e108cc8bde16d5533fbdeec3cb114ff3913ed9e8d019fe:v1.12.1"

	found := false
	for _, arg := range container.Args {
		if arg == expectedArg {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("job args %v did not contain expected override image %s", container.Args, expectedArg)
	}
}

func TestTalosReconcile_FactoryInstallImageVersionSwap(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV111},
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/installer/talos-published-id:v1.11.0"},
	}

	expectedImage := "factory.talos.dev/installer/talos-published-id:" + fakeTalosVersion
	ic := &mockImageChecker{availableImages: map[string]bool{expectedImage: true}}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	r.ImageChecker = ic

	reconcileTalos(t, r, testUpgradeName)

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList); err != nil {
		t.Fatalf("list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobList.Items))
	}
	if !slices.Contains(jobList.Items[0].Spec.Template.Spec.Containers[0].Args, "--image="+expectedImage) {
		t.Fatalf("expected --image=%s in job args, got: %v", expectedImage, jobList.Items[0].Spec.Template.Spec.Containers[0].Args)
	}
}

func TestTalosReconcile_NodeFactoryURLOverride(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)

	node := newNode(fakeNodeA, testNodeIP1)
	node.Annotations = map[string]string{
		constants.FactoryURLAnnotation: "factory.talos.dev/hcloud-installer",
	}

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV111},
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/installer/" + testCustomSchematic + ":v1.11.0"},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: testCustomSchematic}},
	}

	expectedImage := "factory.talos.dev/hcloud-installer/custom-schematic-id:" + fakeTalosVersion

	ic := &mockImageChecker{availableImages: map[string]bool{expectedImage: true}}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	r.ImageChecker = ic

	reconcileTalos(t, r, testUpgradeName)

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList); err != nil {
		t.Fatalf("list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobList.Items))
	}

	container := jobList.Items[0].Spec.Template.Spec.Containers[0]
	if !slices.Contains(container.Args, "--image="+expectedImage) {
		t.Fatalf("job args %v did not contain expected hcloud-installer image %s", container.Args, expectedImage)
	}
}

func TestTalosReconcile_GenerationChange(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withGeneration(2, 1),
		withCompletedNodes("node-old"),
	)
	tu.Status.Phase = tupprv1alpha1.JobPhaseUpgrading
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase reset to Pending, got: %s", updated.Status.Phase)
	}
	if updated.Status.Message != "Spec updated, restarting upgrade process" {
		t.Fatalf("expected generation change message, got: %s", updated.Status.Message)
	}
	if len(updated.Status.CompletedNodes) != 0 {
		t.Fatalf("expected completedNodes to be cleared on generation change, got: %v", updated.Status.CompletedNodes)
	}
	if len(updated.Status.FailedNodes) != 0 {
		t.Fatalf("expected failedNodes to be cleared on generation change, got: %v", updated.Status.FailedNodes)
	}
}

func TestTalosReconcile_BlockedByKubernetesUpgrade(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	ku := &tupprv1alpha1.KubernetesUpgrade{
		ObjectMeta: metav1.ObjectMeta{Name: "k8s-upgrade", Generation: 1},
		Status: tupprv1alpha1.KubernetesUpgradeStatus{
			Phase:              tupprv1alpha1.JobPhaseUpgrading,
			ObservedGeneration: 1,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, ku).WithStatusSubresource(tu, ku).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 2*time.Minute {
		t.Fatalf("expected 2m requeue, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending while blocked, got: %s", updated.Status.Phase)
	}
	if updated.Status.Message == "" {
		t.Fatal("expected blocking message in status")
	}
}

func TestTalosReconcile_FailedNodesSetPhaseFailed(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withFailedNodes(fakeNodeA),
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Minute {
		t.Fatalf("expected 5m requeue, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed when nodes have failed, got: %s", updated.Status.Phase)
	}
	if updated.Status.Message == "" {
		t.Fatal("expected failure message mentioning failed nodes")
	}
}

func TestTalosReconcile_HealthCheckFailure(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	hc := &mockHealthChecker{err: fmt.Errorf("nodes not ready")}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, hc)

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != healthcheck.RetryInterval {
		t.Fatalf("expected %v requeue, got: %v", healthcheck.RetryInterval, result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseHealthChecking {
		t.Fatalf("expected phase HealthChecking during health check failure, got: %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, "health") {
		t.Fatalf("expected message about health checks, got: %s", updated.Status.Message)
	}
}

// While checks keep failing with the same error, re-evaluations back off and
// leave the status and events alone; passing clears the streak.
func TestTalosReconcile_HealthCheckFailureStreak(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withHealthChecks(nodeCheck()),
	)
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	hc := &mockHealthChecker{err: fmt.Errorf("nodes not ready")}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, newNode(fakeNodeA, testNodeIP1)).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, hc)
	recorder := record.NewFakeRecorder(16)
	r.Recorder = recorder
	start := time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC)
	clock := &fixedClock{t: start}
	r.Now = clock

	drain := func() []string {
		var events []string
		for {
			select {
			case ev := <-recorder.Events:
				events = append(events, ev)
			default:
				return events
			}
		}
	}

	if result := reconcileTalos(t, r, testUpgradeName); result.RequeueAfter != healthcheck.RetryInterval {
		t.Fatalf("expected %v requeue on the first failure, got %v", healthcheck.RetryInterval, result.RequeueAfter)
	}
	first := getTalosUpgrade(t, cl, testUpgradeName)
	if since := first.Status.HealthChecksFailingSince; since == nil || !since.Time.Equal(start) {
		t.Fatalf("expected the failure streak to start at %v, got %v", start, first.Status.HealthChecksFailingSince)
	}
	if events := drain(); !slices.ContainsFunc(events, func(e string) bool { return strings.Contains(e, "HealthChecksFailed") }) {
		t.Fatalf("expected a HealthChecksFailed event, got %v", events)
	}

	clock.t = start.Add(10 * time.Minute)
	if result := reconcileTalos(t, r, testUpgradeName); result.RequeueAfter != healthcheck.RetryAfter(10*time.Minute) {
		t.Fatalf("expected the re-evaluation to back off to %v, got %v", healthcheck.RetryAfter(10*time.Minute), result.RequeueAfter)
	}
	if again := getTalosUpgrade(t, cl, testUpgradeName); again.ResourceVersion != first.ResourceVersion {
		t.Fatal("expected no status write for an unchanged failure")
	}
	if events := drain(); slices.ContainsFunc(events, func(e string) bool { return strings.Contains(e, "HealthChecks") }) {
		t.Fatalf("expected no health check events for an unchanged failure, got %v", events)
	}

	hc.err = nil
	reconcileTalos(t, r, testUpgradeName)
	passed := getTalosUpgrade(t, cl, testUpgradeName)
	if passed.Status.HealthChecksFailingSince != nil {
		t.Fatalf("expected the failure streak cleared once checks pass, got %v", passed.Status.HealthChecksFailingSince)
	}
	if events := drain(); !slices.ContainsFunc(events, func(e string) bool { return strings.Contains(e, "HealthChecksPassed") }) {
		t.Fatalf("expected a HealthChecksPassed event, got %v", events)
	}
}

// Leaving HealthChecking clears the streak even when the in-memory copy, read
// from a cache that lags the last status write, doesn't show one.
func TestTalosSetPhase_ClearsStreakTheCacheMissed(t *testing.T) {
	scheme := newTestScheme()
	since := metav1.NewTime(time.Date(2026, 10, 31, 12, 0, 0, 0, time.UTC))
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseHealthChecking),
		func(tu *tupprv1alpha1.TalosUpgrade) {
			tu.Status.HealthChecksFailingSince = &since
		},
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	stale := getTalosUpgrade(t, cl, testUpgradeName)
	stale.Status.HealthChecksFailingSince = nil
	if err := r.setPhaseWithUpdates(context.Background(), stale, tupprv1alpha1.JobPhasePending, "", nil, "Spec updated", nil); err != nil {
		t.Fatalf("setPhaseWithUpdates: %v", err)
	}
	if got := getTalosUpgrade(t, cl, testUpgradeName).Status.HealthChecksFailingSince; got != nil {
		t.Fatalf("expected the failure streak cleared, got %v", got)
	}
}

// A run that parks for a closed window ends its failure streak: the next
// window starts a new one, backing off from RetryInterval again.
func TestTalosReconcile_HealthCheckStreakEndsWhenWindowCloses(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withHealthChecks(nodeCheck()),
		func(tu *tupprv1alpha1.TalosUpgrade) {
			tu.Spec.Maintenance = &tupprv1alpha1.MaintenanceSpec{Windows: []tupprv1alpha1.WindowSpec{{
				Start: testCronEvery2, Duration: metav1.Duration{Duration: 4 * time.Hour}, Timezone: testTimezoneUTC,
			}}}
		},
	)
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, newNode(fakeNodeA, testNodeIP1)).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{err: fmt.Errorf("nodes not ready")})
	start := time.Date(2026, 10, 31, 2, 30, 0, 0, time.UTC)
	clock := &fixedClock{t: start}
	r.Now = clock

	reconcileTalos(t, r, testUpgradeName)
	if since := getTalosUpgrade(t, cl, testUpgradeName).Status.HealthChecksFailingSince; since == nil {
		t.Fatal("expected a failure streak inside the window")
	}

	clock.t = start.Add(4 * time.Hour)
	reconcileTalos(t, r, testUpgradeName)
	parked := getTalosUpgrade(t, cl, testUpgradeName)
	if parked.Status.Phase != tupprv1alpha1.JobPhaseMaintenanceWindow {
		t.Fatalf("expected phase MaintenanceWindow once the window closed, got: %s", parked.Status.Phase)
	}
	if parked.Status.HealthChecksFailingSince != nil {
		t.Fatalf("expected the failure streak cleared while parked, got %v", parked.Status.HealthChecksFailingSince)
	}

	clock.t = start.Add(24 * time.Hour)
	if result := reconcileTalos(t, r, testUpgradeName); result.RequeueAfter != healthcheck.RetryInterval {
		t.Fatalf("expected the next window's first failure to requeue after %v, got %v", healthcheck.RetryInterval, result.RequeueAfter)
	}
	if since := getTalosUpgrade(t, cl, testUpgradeName).Status.HealthChecksFailingSince; since == nil || !since.Time.Equal(clock.t) {
		t.Fatalf("expected a new failure streak starting at %v, got %v", clock.t, since)
	}
}

// The health check wait histogram only counts runs that had checks to wait on.
func TestTalosReconcile_HealthCheckWaitSampledOnlyWithChecks(t *testing.T) {
	tests := []struct {
		name   string
		checks []tupprv1alpha1.HealthCheckSpec
		want   uint64
	}{
		{name: "hc-wait-no-checks"},
		{name: "hc-wait-one-check", checks: []tupprv1alpha1.HealthCheckSpec{nodeCheck()}, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			tu := newTalosUpgrade(tt.name, withFinalizer, withPhase(tupprv1alpha1.JobPhasePending), withHealthChecks(tt.checks...))
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(tu, newNode(fakeNodeA, testNodeIP1)).WithStatusSubresource(tu).Build()
			r := newTalosReconciler(cl, scheme, singleNodeTalosClient(), &mockHealthChecker{})

			reconcileTalos(t, r, tt.name)

			families, err := ctrlmetrics.Registry.Gather()
			if err != nil {
				t.Fatalf("gather metrics: %v", err)
			}
			var got uint64
			for _, mf := range families {
				if mf.GetName() != "tuppr_health_check_duration_seconds" {
					continue
				}
				for _, m := range mf.GetMetric() {
					for _, l := range m.GetLabel() {
						if l.GetName() == "upgrade_name" && l.GetValue() == tt.name {
							got += m.GetHistogram().GetSampleCount()
						}
					}
				}
			}
			if got != tt.want {
				t.Fatalf("expected %d health check wait sample(s), got %d", tt.want, got)
			}
		})
	}
}

func TestTalosReconcile_AllNodesUpToDate(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: fakeTalosVersion},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase Completed when all nodes at target, got: %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, "Successfully upgraded") {
		t.Fatalf("expected completion message, got: %s", updated.Status.Message)
	}
}

func TestTalosReconcile_SingleNodeVersionCheckFailure(t *testing.T) {
	// Regression test for https://github.com/home-operations/tuppr/issues/65
	// On single-node clusters, if GetNodeVersion fails (e.g. TLS expired cert),
	// the controller should retry instead of silently completing with 0 nodes.
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		getVersionErr: fmt.Errorf("rpc error: code = Unavailable desc = connection error: desc = \"error reading server preface: remote error: tls: expired certificate\""),
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)

	// Should requeue for retry, not complete
	if result.RequeueAfter != time.Minute {
		t.Fatalf("expected 1m requeue for transient error, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	// Must NOT be Completed — the node was never checked successfully
	if updated.Status.Phase == tupprv1alpha1.JobPhaseCompleted {
		t.Fatal("expected phase to NOT be Completed when version check fails on single-node cluster")
	}
}

func TestTalosReconcile_MultiNodePartialVersionCheckFailure(t *testing.T) {
	// When one node's version check fails, the entire findNextNode should error
	// and the controller should retry, not skip that node.
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	// nodeA is already at target, nodeB fails version check
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: fakeTalosVersion},
		// nodeB (10.0.0.2) is not in the map, so GetNodeVersion returns an error
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)

	// Should requeue for retry since nodeB version check failed
	if result.RequeueAfter != time.Minute {
		t.Fatalf("expected 1m requeue for node version check failure, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase == tupprv1alpha1.JobPhaseCompleted {
		t.Fatal("expected phase to NOT be Completed when a node version check fails")
	}
}

func TestTalosReconcile_CreatesJobForNextNode(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue, got: %v", result.RequeueAfter)
	}

	// Verify job was created
	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("expected 1 job, got: %d", len(jobList.Items))
	}
	if jobList.Items[0].Labels[targetNodeLabelKey] != fakeNodeA {
		t.Fatalf("expected job for node-1, got: %s", jobList.Items[0].Labels[targetNodeLabelKey])
	}

	// Verify status was updated to InProgress
	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseUpgrading {
		t.Fatalf("expected phase Upgrading after job creation, got: %s", updated.Status.Phase)
	}
	if updated.Status.CurrentNode != fakeNodeA {
		t.Fatalf("expected currentNode=node-1, got: %s", updated.Status.CurrentNode)
	}
}

func TestTalosReconcile_HandlesActiveJobRunning(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobName1,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Active: 1},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue for active job, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseUpgrading {
		t.Fatalf("expected phase Upgrading while job running, got: %s", updated.Status.Phase)
	}
	if updated.Status.CurrentNode != fakeNodeA {
		t.Fatalf("expected currentNode=node-1, got: %s", updated.Status.CurrentNode)
	}
}

func TestTalosReconcile_HandlesActiveJobRunning_NodeNotReady_Rebooting(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	// Node exists but is NotReady (simulating a reboot)
	node := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Name: fakeNodeA,
		},
		Status: corev1.NodeStatus{
			Addresses: []corev1.NodeAddress{
				{Type: corev1.NodeInternalIP, Address: testNodeIP1},
			},
			Conditions: []corev1.NodeCondition{
				{Type: corev1.NodeReady, Status: corev1.ConditionFalse},
			},
		},
	}
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-upgrade-node-a-abcd1234",
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Active: 1},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue for active job with rebooting node, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseRebooting {
		t.Fatalf("expected phase Rebooting when node is NotReady during active job, got: %s", updated.Status.Phase)
	}
	if updated.Status.CurrentNode != fakeNodeA {
		t.Fatalf("expected currentNode=%s, got: %s", fakeNodeA, updated.Status.CurrentNode)
	}
}

func TestTalosReconcile_HandlesJobSuccess(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobName1,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion}, // matches target
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/installer/abc:" + fakeTalosVersion},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Second {
		t.Fatalf("expected 5s requeue, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if !slices.Contains(updated.Status.CompletedNodes, fakeNodeA) {
		t.Fatalf("expected node-1 in CompletedNodes, got: %v", updated.Status.CompletedNodes)
	}

	// Verify install image was synced
	if len(tc.patchCalls) != 1 || tc.patchCalls[0] != testNodeIP1 {
		t.Fatalf("expected PatchNodeInstallImage called for 10.0.0.1, got: %v", tc.patchCalls)
	}

	// Verify job was cleaned up
	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 0 {
		t.Fatalf("expected job to be cleaned up after success, got %d jobs", len(jobList.Items))
	}
}

func TestTalosReconcile_HandleJobSuccess_PatchInstallImageFails_Continues(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobName1,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion},
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/installer/abc:" + fakeTalosVersion},
		patchImageErr: fmt.Errorf("permission denied"),
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)

	// Should still succeed despite patch failure
	if result.RequeueAfter != 5*time.Second {
		t.Fatalf("expected 5s requeue, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if !slices.Contains(updated.Status.CompletedNodes, fakeNodeA) {
		t.Fatalf("expected node in CompletedNodes despite patch failure, got: %v", updated.Status.CompletedNodes)
	}
}

// expireRebootDeadlines rewinds every tracked reboot deadline so the next
// reconcile treats the wait as exhausted.
func expireRebootDeadlines(t *testing.T, cl client.Client) {
	t.Helper()
	tu := getTalosUpgrade(t, cl, testUpgradeName)
	if len(tu.Status.RebootingNodes) == 0 {
		t.Fatalf("expected reboot tracking entries to expire, found none")
	}
	for i := range tu.Status.RebootingNodes {
		tu.Status.RebootingNodes[i].Deadline = metav1.NewTime(time.Now().Add(-time.Hour))
	}
	if err := cl.Status().Update(context.Background(), tu); err != nil {
		t.Fatalf("failed to expire reboot deadlines: %v", err)
	}
}

func TestTalosReconcile_HandlesJobFailure(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobName1,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: failedJobStatus(2),
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	// A verification error is no longer an instant failure: the node may be
	// mid-reboot with the Talos API answering transient errors, so the first
	// pass tracks it as rebooting and the deadline decides.
	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s rebooting requeue, got: %v", result.RequeueAfter)
	}
	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseRebooting {
		t.Fatalf("expected phase Rebooting, got: %s", updated.Status.Phase)
	}

	expireRebootDeadlines(t, cl)
	reconcileTalos(t, r, testUpgradeName) // records the timed-out node as failed
	result = reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Minute {
		t.Fatalf("expected the completion requeue, got: %v", result.RequeueAfter)
	}

	updated = getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.FailedNodes) == 0 {
		t.Fatal("expected node-1 in FailedNodes")
	}
	if updated.Status.FailedNodes[0].NodeName != fakeNodeA {
		t.Fatalf("expected failed node name node-1, got: %s", updated.Status.FailedNodes[0].NodeName)
	}
	if updated.Status.ObservedGeneration != tu.Generation {
		t.Fatalf("expected observedGeneration=%d after failure, got %d",
			tu.Generation, updated.Status.ObservedGeneration)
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

func TestTalosReconcile_FailedState_ResetsOnRetry(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		func(tu *tupprv1alpha1.TalosUpgrade) {
			tu.Status.Phase = tupprv1alpha1.JobPhaseFailed
			tu.Status.ObservedGeneration = tu.Generation - 1
		},
	)
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue after generation-change reset, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase reset to Pending so upgrade is retried, got: %s", updated.Status.Phase)
	}
	if updated.Status.ObservedGeneration != tu.Generation {
		t.Fatalf("expected observedGeneration=%d after reset, got: %d", tu.Generation, updated.Status.ObservedGeneration)
	}
}

func TestTalosReconcile_OutOfBandUpgradedNodeRecorded(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withCompletedNodes(fakeNodeA),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	nodeC := newNode(fakeNodeC, testNodeIP3)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: fakeTalosVersion,
			testNodeIP2: fakeTalosVersion,
			testNodeIP3: fakeTalosVersion,
		},
		installImages: map[string]string{
			testNodeIP1: "factory.talos.dev/installer:" + fakeTalosVersion,
			testNodeIP2: "factory.talos.dev/installer:" + fakeTalosVersion,
			testNodeIP3: "factory.talos.dev/installer:" + fakeTalosVersion,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB, nodeC).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase Completed, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.CompletedNodes) != 3 {
		t.Fatalf("expected 3 nodes in CompletedNodes (1 pre-existing + 2 out-of-band), got %d: %v",
			len(updated.Status.CompletedNodes), updated.Status.CompletedNodes)
	}
	for _, n := range []string{fakeNodeA, fakeNodeB, fakeNodeC} {
		if !slices.Contains(updated.Status.CompletedNodes, n) {
			t.Fatalf("expected %s in CompletedNodes, got %v", n, updated.Status.CompletedNodes)
		}
	}
}

func TestTalosReconcile_CompletedCyclesExhaustedTransitionsToFailed(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseCompleted),
		func(tu *tupprv1alpha1.TalosUpgrade) {
			tu.Status.CompletionCycles = upgradeaudit.MaxCompletionCycles
		},
	)
	laggingNode := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{
			testNodeIP1: "factory.talos.dev/installer:" + testV110Talos,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, laggingNode).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed after exhausting completion cycles, got: %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, "never converged") {
		t.Fatalf("expected Failed message to mention non-convergence, got: %q", updated.Status.Message)
	}
}

func TestTalosReconcile_CompletedWithLaggingNodeIncrementsCycles(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseCompleted),
	)
	laggingNode := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{
			testNodeIP1: "factory.talos.dev/installer:" + testV110Talos,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, laggingNode).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending after campaign restart, got: %s", updated.Status.Phase)
	}
	if updated.Status.CompletionCycles != 1 {
		t.Fatalf("expected completionCycles=1 after restart, got %d", updated.Status.CompletionCycles)
	}
}

func TestTalosReconcile_JobVerificationFailure(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobName1,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}
	// Job "succeeded" but version still doesn't match
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: testV110Talos},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	// A version mismatch right after the job is indistinguishable from a node
	// still rebooting into the new version, so the first pass waits.
	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s rebooting requeue, got: %v", result.RequeueAfter)
	}

	expireRebootDeadlines(t, cl)
	reconcileTalos(t, r, testUpgradeName)
	result = reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Minute {
		t.Fatalf("expected the completion requeue, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed after verification failure, got: %s", updated.Status.Phase)
	}
}

func TestTalosReconcile_MultiNodeUpgradeOrdering(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node1 := newNode(fakeNodeA, testNodeIP1)
	node2 := newNode(fakeNodeB, testNodeIP2)
	node3 := newNode(fakeNodeC, testNodeIP3)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
			testNodeIP3: testV110Talos,
		},
		installImages: map[string]string{
			testNodeIP1: testFactoryInstaller,
			testNodeIP2: testFactoryInstaller,
			testNodeIP3: testFactoryInstaller,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node1, node2, node3).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("expected 1 job, got: %d", len(jobList.Items))
	}
	if jobList.Items[0].Labels[targetNodeLabelKey] != fakeNodeA {
		t.Fatalf("expected first job for node-a (alphabetical), got: %s",
			jobList.Items[0].Labels[targetNodeLabelKey])
	}
}

func TestTalosReconcile_SkipsAlreadyUpgradedNodes(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node1 := newNode(fakeNodeA, testNodeIP1)
	node2 := newNode(fakeNodeB, testNodeIP2)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: fakeTalosVersion, // already at target
			testNodeIP2: testV110Talos,    // needs upgrade
		},
		installImages: map[string]string{
			testNodeIP2: testFactoryInstaller,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node1, node2).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("expected 1 job, got: %d", len(jobList.Items))
	}
	if jobList.Items[0].Labels[targetNodeLabelKey] != fakeNodeB {
		t.Fatalf("expected job for node-b (node-a already upgraded), got: %s",
			jobList.Items[0].Labels[targetNodeLabelKey])
	}
}

func TestTalosReconcile_InProgressBypassesCoordination(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	ku := &tupprv1alpha1.KubernetesUpgrade{
		ObjectMeta: metav1.ObjectMeta{Name: "k8s-upgrade", Generation: 1},
		Status: tupprv1alpha1.KubernetesUpgradeStatus{
			Phase:              tupprv1alpha1.JobPhaseUpgrading,
			ObservedGeneration: 1,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, ku).WithStatusSubresource(tu, ku).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	// Should NOT be blocked at 2m - should proceed past coordination to findActiveJob
	if result.RequeueAfter == 2*time.Minute {
		t.Fatal("InProgress upgrade should bypass coordination check, but got 2m requeue (blocked)")
	}
	// With no active job and no nodes, it should complete quickly
	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase == tupprv1alpha1.JobPhasePending {
		t.Fatal("expected phase to not be Pending (should have bypassed coordination)")
	}
}

func TestTalosReconcile_Cleanup(t *testing.T) {
	scheme := newTestScheme()
	now := metav1.Now()
	tu := &tupprv1alpha1.TalosUpgrade{
		ObjectMeta: metav1.ObjectMeta{
			Name:              testUpgradeName,
			Generation:        1,
			DeletionTimestamp: &now,
			Finalizers:        []string{TalosUpgradeFinalizer},
		},
		Spec: tupprv1alpha1.TalosUpgradeSpec{
			Talos: tupprv1alpha1.TalosSpec{Version: fakeTalosVersion},
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result != (ctrl.Result{}) {
		t.Fatalf("expected empty result after cleanup, got: %v", result)
	}

	// Object should be gone (fake client deletes when finalizer removed + DeletionTimestamp set)
	var updated tupprv1alpha1.TalosUpgrade
	err := cl.Get(context.Background(), types.NamespacedName{Name: testUpgradeName}, &updated)
	if err == nil {
		t.Fatal("expected object to be deleted after cleanup")
	}
}

func TestTalosReconcile_UncordonsNodeAfterDrain(t *testing.T) {
	scheme := newTestScheme()

	// Upgrade with Drain enabled
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	tu.Spec.Drain = &tupprv1alpha1.DrainSpec{Enabled: true}

	// Node that is currently Cordoned
	node := newNode(fakeNodeA, testNodeIP1)
	node.Spec.Unschedulable = true

	// Successful Job
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}

	// Mock client successful version check
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: fakeTalosVersion},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	// Run Reconcile
	result := reconcileTalos(t, r, testUpgradeName)

	if result.RequeueAfter != 5*time.Second {
		t.Fatalf("expected 5s requeue (success), got %v", result.RequeueAfter)
	}

	// Verify Node is Uncordoned
	updatedNode := &corev1.Node{}
	if err := cl.Get(context.Background(), types.NamespacedName{Name: fakeNodeA}, updatedNode); err != nil {
		t.Fatalf("failed to get node: %v", err)
	}

	if updatedNode.Spec.Unschedulable {
		t.Error("expected node to be uncordoned (unschedulable=false), but it is still true")
	}
}

// On a multi-node cluster without a tuppr drain spec, tuppr leaves cordon state
// alone — Talos (or an operator) owns it.
func TestTalosReconcile_DoesNotUncordonWithoutDrainSpec(t *testing.T) {
	scheme := newTestScheme()

	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)

	node := newNode(fakeNodeA, testNodeIP1)
	node.Spec.Unschedulable = true
	// Second node (already at target) makes the cluster multi-node.
	nodeB := newNode(fakeNodeB, testNodeIP2)

	// Successful Job
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}

	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: fakeTalosVersion, testNodeIP2: fakeTalosVersion},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, nodeB, job).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	// Verify Node remains Cordoned
	updatedNode := &corev1.Node{}
	_ = cl.Get(context.Background(), types.NamespacedName{Name: fakeNodeA}, updatedNode)

	if !updatedNode.Spec.Unschedulable {
		t.Error("expected node to remain cordoned because Drain spec was nil")
	}
}

// Single-node: Talos's own upgrade drain can leave the only node cordoned, so tuppr
// must uncordon after a verified upgrade even without a tuppr drain spec.
func TestTalosReconcile_SingleNode_UncordonsWithoutDrainSpec(t *testing.T) {
	scheme := newTestScheme()

	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)

	node := newNode(fakeNodeA, testNodeIP1)
	node.Spec.Unschedulable = true // cordoned by Talos's own upgrade drain

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion},
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/installer/abc:" + fakeTalosVersion},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	updatedNode := &corev1.Node{}
	if err := cl.Get(context.Background(), types.NamespacedName{Name: fakeNodeA}, updatedNode); err != nil {
		t.Fatalf("failed to get node: %v", err)
	}
	if updatedNode.Spec.Unschedulable {
		t.Error("expected single node to be uncordoned after upgrade even without a drain spec")
	}
}

// Single-node: the reboot kills the upgrade pod, so the Job reports Failed even
// though the node upgraded. The node's real state must win — finalize and uncordon.
func TestTalosReconcile_FailedJobButNodeUpgraded_TreatedAsSuccess(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	tu.Spec.Drain = &tupprv1alpha1.DrainSpec{Enabled: true}

	node := newNode(fakeNodeA, testNodeIP1)
	node.Spec.Unschedulable = true // cordoned during the upgrade

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: failedJobStatus(2), // pod evicted by the reboot, backoff exhausted
	}
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion}, // node DID reach target
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/installer/abc:" + fakeTalosVersion},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Second {
		t.Fatalf("expected 5s requeue (batch success), got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase == tupprv1alpha1.JobPhaseFailed {
		t.Fatal("expected upgrade to NOT be Failed: the node reached the target version")
	}
	if !slices.Contains(updated.Status.CompletedNodes, fakeNodeA) {
		t.Fatalf("expected %s in CompletedNodes, got: %v", fakeNodeA, updated.Status.CompletedNodes)
	}
	if len(updated.Status.FailedNodes) != 0 {
		t.Fatalf("expected no failed nodes, got: %v", updated.Status.FailedNodes)
	}

	updatedNode := &corev1.Node{}
	if err := cl.Get(context.Background(), types.NamespacedName{Name: fakeNodeA}, updatedNode); err != nil {
		t.Fatalf("failed to get node: %v", err)
	}
	if updatedNode.Spec.Unschedulable {
		t.Error("expected node to be uncordoned after the upgrade was verified successful")
	}
}

// A failed Job whose node is still rebooting (Talos API unreachable) must wait, not fail.
func TestTalosReconcile_FailedJobButNodeRebooting_TreatedAsRebooting(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: failedJobStatus(2),
	}
	// Node is still rebooting: the Talos API is not reachable yet (transient error).
	tc := &mockTalosClient{
		checkReadyErr: fmt.Errorf("connection refused"),
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue (rebooting), got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseRebooting {
		t.Fatalf("expected phase Rebooting while node is unreachable, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.FailedNodes) != 0 {
		t.Fatalf("expected no failed nodes while rebooting, got: %v", updated.Status.FailedNodes)
	}
}

// offTargetFailedJob returns a failed upgrade Job for node-a whose pod ran on
// node-b, so a node still at its old version fails without a reboot wait.
func offTargetFailedJob() (*batchv1.Job, *corev1.Pod) {
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameNodeA,
			Namespace: testNamespace,
			UID:       "job-uid",
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: failedJobStatus(2),
	}
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-upgrade-node-a-pod",
			Namespace: testNamespace,
			OwnerReferences: []metav1.OwnerReference{{
				APIVersion: "batch/v1",
				Kind:       "Job",
				Name:       job.Name,
				UID:        job.UID,
				Controller: ptr.To(true),
			}},
		},
		Spec: corev1.PodSpec{NodeName: fakeNodeB},
	}
	return job, pod
}

func TestTalosReconcile_FailedOffTargetJobWithOldVersion_FailsImmediately(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	job, pod := offTargetFailedJob()
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: testV110Talos},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job, pod).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Second {
		t.Fatalf("expected 5s requeue to stop on the failure, got: %v", result.RequeueAfter)
	}
	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.FailedNodes) != 1 || updated.Status.FailedNodes[0].NodeName != fakeNodeA {
		t.Fatalf("expected %s to be failed, got: %v", fakeNodeA, updated.Status.FailedNodes)
	}
	if !strings.Contains(updated.Status.FailedNodes[0].LastError, "remained at "+testV110Talos) {
		t.Fatalf("expected previous version in failure, got: %s", updated.Status.FailedNodes[0].LastError)
	}
	if len(updated.Status.RebootingNodes) != 0 {
		t.Fatalf("expected no reboot tracking, got: %v", updated.Status.RebootingNodes)
	}
}

// Single-node: the upgrade must be issued with --wait=false so the reboot doesn't
// kill the pod mid-wait.
func TestTalosReconcile_SingleNode_DisablesWait(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)

	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("expected 1 job, got: %d", len(jobList.Items))
	}
	container := jobList.Items[0].Spec.Template.Spec.Containers[0]
	if !slices.Contains(container.Args, "--wait=false") {
		t.Fatalf("expected --wait=false for single-node upgrade, got: %v", container.Args)
	}
}

// --wait stays true on multi-node clusters and flips to false on single-node.
func TestTalosBuildJob_WaitFlagDependsOnClusterSize(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV130Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	targetImage := "factory.talos.dev/installer:" + fakeTalosVersion

	multiCl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, newNode(fakeNodeA, testNodeIP1), newNode(fakeNodeB, testNodeIP2)).
		WithStatusSubresource(tu).Build()
	rMulti := newTalosReconciler(multiCl, scheme, tc, &mockHealthChecker{})
	multiJob := rMulti.buildJob(context.Background(), tu, fakeNodeA, testNodeIP1, testNodeIP1, targetImage)
	multiArgs := multiJob.Spec.Template.Spec.Containers[0].Args
	if !slices.Contains(multiArgs, "--wait=true") {
		t.Fatalf("expected --wait=true on multi-node cluster, got: %v", multiArgs)
	}
	// Multi-node keeps talosctl's default drain: workloads move to other nodes.
	if slices.Contains(multiArgs, "--drain=false") {
		t.Fatalf("did not expect --drain=false on multi-node cluster, got: %v", multiArgs)
	}

	// The Drain spec makes tuppr drain the node itself, so talosctl must not drain again.
	tuDrain := newTalosUpgrade(testUpgradeName, withFinalizer)
	tuDrain.Spec.Drain = &tupprv1alpha1.DrainSpec{Enabled: true}
	drainJob := rMulti.buildJob(context.Background(), tuDrain, fakeNodeA, testNodeIP1, testNodeIP1, targetImage)
	drainArgs := drainJob.Spec.Template.Spec.Containers[0].Args
	if !slices.Contains(drainArgs, "--drain=false") {
		t.Fatalf("expected --drain=false when the Drain spec is enabled, got: %v", drainArgs)
	}

	// DrainTimeout passes through only while talosctl's drain is active.
	tuDrain.Spec.Policy.DrainTimeout = &metav1.Duration{Duration: 15 * time.Minute}
	drainArgs = rMulti.buildJob(context.Background(), tuDrain, fakeNodeA, testNodeIP1, testNodeIP1, targetImage).Spec.Template.Spec.Containers[0].Args
	if slices.Contains(drainArgs, "--drain-timeout=15m0s") {
		t.Fatalf("did not expect --drain-timeout with talosctl's drain disabled, got: %v", drainArgs)
	}
	tuDrain.Spec.Drain = nil
	drainArgs = rMulti.buildJob(context.Background(), tuDrain, fakeNodeA, testNodeIP1, testNodeIP1, targetImage).Spec.Template.Spec.Containers[0].Args
	if !slices.Contains(drainArgs, "--drain-timeout=15m0s") {
		t.Fatalf("expected --drain-timeout=15m0s, got: %v", drainArgs)
	}

	singleCl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, newNode(fakeNodeA, testNodeIP1)).
		WithStatusSubresource(tu).Build()
	rSingle := newTalosReconciler(singleCl, scheme, tc, &mockHealthChecker{})
	singleJob := rSingle.buildJob(context.Background(), tu, fakeNodeA, testNodeIP1, testNodeIP1, targetImage)
	singleArgs := singleJob.Spec.Template.Spec.Containers[0].Args
	if !slices.Contains(singleArgs, "--wait=false") {
		t.Fatalf("expected --wait=false on single-node cluster, got: %v", singleArgs)
	}
	// Single-node with talosctl >=1.13 must disable the drain.
	if !slices.Contains(singleArgs, "--drain=false") {
		t.Fatalf("expected --drain=false on single-node cluster with talosctl >=1.13, got: %v", singleArgs)
	}

	// Pre-1.13 talosctl has no --drain flag; verify it is omitted.
	tcOld := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	singleOldCl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, newNode(fakeNodeA, testNodeIP1)).
		WithStatusSubresource(tu).Build()
	rOld := newTalosReconciler(singleOldCl, scheme, tcOld, &mockHealthChecker{})
	oldJob := rOld.buildJob(context.Background(), tu, fakeNodeA, testNodeIP1, testNodeIP1, targetImage)
	oldArgs := oldJob.Spec.Template.Spec.Containers[0].Args
	if slices.Contains(oldArgs, "--drain=false") {
		t.Fatalf("did not expect --drain=false with pre-1.13 talosctl, got: %v", oldArgs)
	}
}

func TestTalosReconcile_DrainRollbackOnBatchFailure(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withParallelism(2),
	)
	tu.Spec.Drain = &tupprv1alpha1.DrainSpec{Enabled: true}

	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
		},
		installImages: map[string]string{
			testNodeIP1: testFactoryInstaller,
			testNodeIP2: testFactoryInstaller,
		},
	}

	// Make CordonNode fail for node-b by intercepting its Update call.
	// Node-a is drained first (alphabetical order), so this simulates a
	// mid-batch failure after node-a was already cordoned.
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithIndex(&corev1.Pod{}, "spec.nodeName", func(obj client.Object) []string {
			return []string{obj.(*corev1.Pod).Spec.NodeName}
		}).
		WithObjects(tu, nodeA, nodeB).WithStatusSubresource(tu).
		WithInterceptorFuncs(interceptor.Funcs{
			Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
				if node, ok := obj.(*corev1.Node); ok && node.Name == fakeNodeB {
					return fmt.Errorf("simulated cordon failure for %s", fakeNodeB)
				}
				return c.Update(ctx, obj, opts...)
			},
		}).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	reconcileTalos(t, r, testUpgradeName)

	// Node-a was cordoned before the failure — rollback must have uncordoned it.
	updatedNodeA := &corev1.Node{}
	if err := cl.Get(context.Background(), types.NamespacedName{Name: fakeNodeA}, updatedNodeA); err != nil {
		t.Fatalf("failed to get node-a: %v", err)
	}
	if updatedNodeA.Spec.Unschedulable {
		t.Error("expected node-a to be uncordoned after drain rollback, but it is still cordoned")
	}

	// No upgrade jobs should have been created.
	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 0 {
		t.Fatalf("expected no jobs after drain rollback, got %d", len(jobList.Items))
	}
}

func TestTalosReconcile_MultiNodeFullLifecycle(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
		},
		installImages: map[string]string{
			testNodeIP1: testFactoryInstaller,
			testNodeIP2: testFactoryInstaller,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	// --- Step 1: First reconcile creates job for node-a (alphabetical) ---
	reconcileTalos(t, r, testUpgradeName)

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("step 1: expected 1 job, got %d", len(jobList.Items))
	}
	if jobList.Items[0].Labels[targetNodeLabelKey] != fakeNodeA {
		t.Fatalf("step 1: expected job for node-a, got: %s",
			jobList.Items[0].Labels[targetNodeLabelKey])
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseUpgrading {
		t.Fatalf("step 1: expected phase Upgrading, got: %s", updated.Status.Phase)
	}
	if updated.Status.CurrentNode != fakeNodeA {
		t.Fatalf("step 1: expected currentNode=node-a, got: %s", updated.Status.CurrentNode)
	}

	// --- Step 2: Mark job as succeeded, update mock to show node-a upgraded ---
	jobList.Items[0].Status.Succeeded = 1
	if err := cl.Status().Update(context.Background(), &jobList.Items[0]); err != nil {
		t.Fatalf("failed to update job status: %v", err)
	}
	tc.nodeVersions[testNodeIP1] = fakeTalosVersion // node-a now at target

	reconcileTalos(t, r, testUpgradeName)

	updated = getTalosUpgrade(t, cl, testUpgradeName)
	if !slices.Contains(updated.Status.CompletedNodes, fakeNodeA) {
		t.Fatalf("step 2: expected node-a in CompletedNodes, got: %v", updated.Status.CompletedNodes)
	}

	// --- Step 3: Next reconcile should create job for node-b ---
	reconcileTalos(t, r, testUpgradeName)

	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	// Find the job targeting node-b
	foundNodeB := false
	for _, job := range jobList.Items {
		if job.Labels[targetNodeLabelKey] == fakeNodeB {
			foundNodeB = true
			break
		}
	}
	if !foundNodeB {
		t.Fatal("step 3: expected job for node-b to be created")
	}

	updated = getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.CurrentNode != fakeNodeB {
		t.Fatalf("step 3: expected currentNode=node-b, got: %s", updated.Status.CurrentNode)
	}

	// --- Step 4: Mark node-b job as succeeded ---
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	for i := range jobList.Items {
		if jobList.Items[i].Labels[targetNodeLabelKey] == fakeNodeB {
			jobList.Items[i].Status.Succeeded = 1
			if err := cl.Status().Update(context.Background(), &jobList.Items[i]); err != nil {
				t.Fatalf("failed to update job status: %v", err)
			}
		}
	}
	tc.nodeVersions[testNodeIP2] = fakeTalosVersion // node-b now at target

	reconcileTalos(t, r, testUpgradeName)

	updated = getTalosUpgrade(t, cl, testUpgradeName)
	if !slices.Contains(updated.Status.CompletedNodes, fakeNodeB) {
		t.Fatalf("step 4: expected node-b in CompletedNodes, got: %v", updated.Status.CompletedNodes)
	}

	// --- Step 5: Final reconcile should complete the upgrade ---
	reconcileTalos(t, r, testUpgradeName)

	updated = getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("step 5: expected phase Completed, got: %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, "Successfully upgraded") {
		t.Fatalf("step 5: expected completion message, got: %s", updated.Status.Message)
	}
	if len(updated.Status.CompletedNodes) != 2 {
		t.Fatalf("step 5: expected 2 completed nodes, got: %d", len(updated.Status.CompletedNodes))
	}
}

func TestTalosBuildJob_Properties(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion
	tu.Spec.Policy.Placement = "hard"
	tu.Spec.Policy.Debug = true
	tu.Spec.Policy.NoDrain = true
	tu.Spec.Policy.Force = true
	tu.Spec.Policy.RebootMode = "powercycle"
	tu.Spec.Policy.Stage = true

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV130Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, newNode(fakeNodeA, testNodeIP1), newNode(fakeNodeB, testNodeIP2)).
		WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	r.JobPodLabels = map[string]string{testJobPodLabel: testJobPodLabelValue, appLabelKey: "other"}
	targetImage := "factory.talos.dev/installer:" + fakeTalosVersion

	job := r.buildJob(context.Background(), tu, fakeNodeA, testNodeIP1, testNodeIP1, targetImage)

	if job.Labels[appLabelKey] != talosUpgradeAppName {
		t.Fatalf("expected talos-upgrade label, got: %s", job.Labels[appLabelKey])
	}
	if job.Labels[targetNodeLabelKey] != fakeNodeA {
		t.Fatalf("expected target-node label, got: %s", job.Labels[targetNodeLabelKey])
	}
	if _, ok := job.Labels[testJobPodLabel]; ok {
		t.Fatalf("expected no job pod label on the Job, got: %v", job.Labels)
	}
	podLabels := job.Spec.Template.Labels
	if podLabels[testJobPodLabel] != testJobPodLabelValue {
		t.Fatalf("expected job pod label on the pod template, got: %v", podLabels)
	}
	if podLabels[appLabelKey] != talosUpgradeAppName {
		t.Fatalf("expected the operator label to win on the pod template, got: %s", podLabels[appLabelKey])
	}

	podSpec := job.Spec.Template.Spec
	if !*podSpec.SecurityContext.RunAsNonRoot {
		t.Fatal("expected RunAsNonRoot")
	}
	if *podSpec.SecurityContext.RunAsUser != 65532 {
		t.Fatalf("expected RunAsUser 65532, got: %d", *podSpec.SecurityContext.RunAsUser)
	}

	container := podSpec.Containers[0]
	if *container.SecurityContext.AllowPrivilegeEscalation {
		t.Fatal("expected AllowPrivilegeEscalation=false")
	}
	if !*container.SecurityContext.ReadOnlyRootFilesystem {
		t.Fatal("expected ReadOnlyRootFilesystem=true")
	}

	if podSpec.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution == nil {
		t.Fatal("expected required node affinity for hard placement")
	}

	wantArgs := map[string]bool{
		"--debug=true":               false,
		"--drain=false":              false,
		"--force=true":               false,
		"--reboot-mode=powercycle":   false,
		"--stage":                    false,
		"--image=" + targetImage:     false,
		"--endpoints=" + testNodeIP1: false,
	}
	for _, arg := range container.Args {
		if _, ok := wantArgs[arg]; ok {
			wantArgs[arg] = true
		}
	}
	for arg, found := range wantArgs {
		if !found {
			t.Fatalf("expected %s in args, got: %v", arg, container.Args)
		}
	}

	if len(podSpec.Tolerations) != 1 || podSpec.Tolerations[0].Operator != corev1.TolerationOpExists {
		t.Fatal("expected universal toleration")
	}
	if podSpec.PriorityClassName != "system-node-critical" {
		t.Fatalf("expected system-node-critical priority, got: %s", podSpec.PriorityClassName)
	}
}

func TestTalosReconcile_HandleJobSuccess_NodeReady(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newNode(fakeNodeA, testNodeIP1)

	// Job is marked Successful
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec: batchv1.JobSpec{
			BackoffLimit: ptr.To(int32(6)),
		},
		Status: batchv1.JobStatus{Succeeded: 1},
	}

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion},
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/installer/abc:" + fakeTalosVersion},
		checkReadyErr: nil, // Node is ready
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	// Run Reconcile
	result := reconcileTalos(t, r, testUpgradeName)

	if result.RequeueAfter != 5*time.Second {
		t.Errorf("expected 5s requeue for success, got %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Errorf("expected phase Pending, got %s", updated.Status.Phase)
	}

	if len(updated.Status.CompletedNodes) != 1 || updated.Status.CompletedNodes[0] != fakeNodeA {
		t.Errorf("expected node-a in completed nodes, got %v", updated.Status.CompletedNodes)
	}

	// Verify install image was synced
	if len(tc.patchCalls) != 1 || tc.patchCalls[0] != testNodeIP1 {
		t.Errorf("expected PatchNodeInstallImage called for 10.0.0.1, got: %v", tc.patchCalls)
	}

	var jobs batchv1.JobList
	if err := cl.List(context.Background(), &jobs); err != nil {
		t.Fatalf("error not expected %s", err)
	}
	if len(jobs.Items) != 0 {
		t.Errorf("expected job to be deleted, found %d", len(jobs.Items))
	}
}

func TestTalosReconcile_HandleJobSuccess_NodeNotReady_Requeues(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newNode(fakeNodeA, testNodeIP1)

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec: batchv1.JobSpec{
			BackoffLimit: ptr.To(int32(6)),
		},
		Status: batchv1.JobStatus{Succeeded: 1},
	}

	// Talos Client reports Error (Node rebooting)
	tc := &mockTalosClient{
		checkReadyErr: fmt.Errorf("connection refused"),
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	// Run Reconcile
	result := reconcileTalos(t, r, testUpgradeName)

	if result.RequeueAfter != 30*time.Second {
		t.Errorf("expected 30s requeue for wait, got %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseRebooting {
		t.Errorf("expected phase Rebooting, got %s", updated.Status.Phase)
	}

	var jobs batchv1.JobList
	if err := cl.List(context.Background(), &jobs); err != nil {
		t.Fatalf("error not expected %s", err)
	}
	if len(jobs.Items) == 0 {
		t.Error("job was deleted prematurely")
	}
}

func TestTalosReconcile_HandleJobSuccess_VerificationFailed_Permanent(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec: batchv1.JobSpec{
			BackoffLimit: ptr.To(int32(6)),
		},
		Status: batchv1.JobStatus{Succeeded: 1},
	}

	// Talos Client: Node is Ready, BUT version is wrong (Upgrade failed silently)
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: "v1.0.0"}, // Old version
		checkReadyErr: nil,
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	// First pass: the mismatch is treated as a node still rebooting.
	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Errorf("expected 30s rebooting requeue, got %v", result.RequeueAfter)
	}

	// The mismatch never resolves; the reboot deadline turns it permanent.
	expireRebootDeadlines(t, cl)
	reconcileTalos(t, r, testUpgradeName)
	result = reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Minute {
		t.Errorf("expected the completion requeue for failure, got %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Errorf("expected phase Failed, got %s", updated.Status.Phase)
	}

	if len(updated.Status.FailedNodes) != 1 {
		t.Error("expected node added to failed nodes list")
	}
}

func TestNodeNeedsUpgrade(t *testing.T) {
	scheme := newTestScheme()
	r := newTalosReconciler(fake.NewClientBuilder().WithScheme(scheme).Build(), scheme, nil, nil)

	tests := []struct {
		name          string
		nodeVersion   string
		nodeImage     string
		globalVersion string
		annotations   map[string]string
		wantUpgrade   bool
		wantError     bool
	}{
		{
			name:          "Standard: Versions match, no annotations -> No Upgrade",
			nodeVersion:   fakeTalosVersion,
			globalVersion: fakeTalosVersion,
			wantUpgrade:   false,
		},
		{
			name:          "Standard: Versions mismatch -> Upgrade",
			nodeVersion:   testV111,
			globalVersion: fakeTalosVersion,
			wantUpgrade:   true,
		},
		{
			name:          "Override: Version annotation differs from current -> Upgrade",
			nodeVersion:   fakeTalosVersion,
			globalVersion: fakeTalosVersion, // Global matches
			annotations: map[string]string{
				constants.VersionAnnotation: testV121, // Override requests update
			},
			wantUpgrade: true,
		},
		{
			name:          "Override: Version annotation matches current (Global differs) -> No Upgrade",
			nodeVersion:   fakeTalosVersion,
			globalVersion: "v1.13.0", // Global wants update
			annotations: map[string]string{
				constants.VersionAnnotation: fakeTalosVersion, // Override pins to current
			},
			wantUpgrade: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := newNode("test-node", testNodeIP1)
			if tt.annotations != nil {
				node.Annotations = tt.annotations
			}

			// Mock Client Setup
			tc := &mockTalosClient{
				nodeVersions: map[string]string{
					testNodeIP1: tt.nodeVersion,
				},
			}

			if tt.nodeImage == "error" {
				tc.getInstallErr = fmt.Errorf("failed to fetch image")
			} else if tt.nodeImage != "" {
				tc.installImages = map[string]string{
					testNodeIP1: tt.nodeImage,
				}
			}

			r.TalosClient = tc

			gotUpgrade, err := r.nodeNeedsUpgrade(context.Background(), node, tt.globalVersion)

			if (err != nil) != tt.wantError {
				t.Errorf("nodeNeedsUpgrade() error = %v, wantError %v", err, tt.wantError)
				return
			}
			if gotUpgrade != tt.wantUpgrade {
				t.Errorf("nodeNeedsUpgrade() = %v, want %v", gotUpgrade, tt.wantUpgrade)
			}
		})
	}
}

func TestTalosBuildJob_SoftPlacement(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Policy.Placement = PlacementSoft
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, newNode(fakeNodeA, testNodeIP1)).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	targetImage := "factory.talos.dev/installer:" + fakeTalosVersion
	job := r.buildJob(context.Background(), tu, fakeNodeA, testNodeIP1, testNodeIP1, targetImage)
	podSpec := job.Spec.Template.Spec
	if podSpec.Affinity.NodeAffinity.PreferredDuringSchedulingIgnoredDuringExecution == nil {
		t.Fatal("expected preferred node affinity for soft placement")
	}
	if podSpec.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution != nil {
		t.Fatal("soft placement should not have required affinity")
	}
}

func TestTalosBuildJob_PriorityClassName(t *testing.T) {
	scheme := newTestScheme()
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	targetImage := "factory.talos.dev/installer:" + fakeTalosVersion

	// Custom class is passed through.
	custom := newTalosUpgrade(testUpgradeName, withFinalizer)
	custom.Spec.Policy.PriorityClassName = "my-preempting-class"
	clCustom := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(custom, newNode(fakeNodeA, testNodeIP1)).WithStatusSubresource(custom).Build()
	rCustom := newTalosReconciler(clCustom, scheme, tc, &mockHealthChecker{})
	jobCustom := rCustom.buildJob(context.Background(), custom, fakeNodeA, testNodeIP1, testNodeIP1, targetImage)
	if got := jobCustom.Spec.Template.Spec.PriorityClassName; got != "my-preempting-class" {
		t.Fatalf("expected custom priority class, got: %s", got)
	}

	// Unset falls back to system-node-critical.
	def := newTalosUpgrade(testUpgradeName, withFinalizer)
	clDef := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(def, newNode(fakeNodeA, testNodeIP1)).WithStatusSubresource(def).Build()
	rDef := newTalosReconciler(clDef, scheme, tc, &mockHealthChecker{})
	jobDef := rDef.buildJob(context.Background(), def, fakeNodeA, testNodeIP1, testNodeIP1, targetImage)
	if got := jobDef.Spec.Template.Spec.PriorityClassName; got != "system-node-critical" {
		t.Fatalf("expected system-node-critical fallback, got: %s", got)
	}
}

func TestTalosBuildJob_HardPlacementSingleNodeDegrades(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Policy.Placement = PlacementHard
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, newNode(fakeNodeA, testNodeIP1)).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	targetImage := "factory.talos.dev/installer:" + fakeTalosVersion
	job := r.buildJob(context.Background(), tu, fakeNodeA, testNodeIP1, testNodeIP1, targetImage)
	podSpec := job.Spec.Template.Spec
	// Required avoidance is unsatisfiable on a single node, so it must degrade to preferred.
	if podSpec.Affinity.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution != nil {
		t.Fatal("hard placement on a single-node cluster must not produce required affinity")
	}
	if podSpec.Affinity.NodeAffinity.PreferredDuringSchedulingIgnoredDuringExecution == nil {
		t.Fatal("expected preferred node affinity when hard placement degrades on a single node")
	}
}

func TestTalosPickEndpointIP(t *testing.T) {
	scheme := newTestScheme()

	makeCP := func(name, ip string, ready bool, upgrading bool) *corev1.Node {
		n := newNode(name, ip)
		n.Labels = map[string]string{controlPlaneLabel: ""}
		if upgrading {
			n.Labels[constants.NodeUpgradingLabel] = "true"
		}
		status := corev1.ConditionTrue
		if !ready {
			status = corev1.ConditionFalse
		}
		n.Status.Conditions = []corev1.NodeCondition{{Type: corev1.NodeReady, Status: status}}
		return n
	}
	worker := newNode(fakeNodeA, testNodeIP1)

	tests := []struct {
		name    string
		target  *corev1.Node
		objects []client.Object
		want    string
	}{
		{
			name:    "control-plane target returns target IP",
			target:  makeCP(fakeNodeB, testNodeIP2, true, false),
			objects: []client.Object{makeCP(fakeNodeB, testNodeIP2, true, false)},
			want:    testNodeIP2,
		},
		{
			name:    "worker target picks Ready control-plane IP",
			target:  worker,
			objects: []client.Object{worker, makeCP(fakeNodeB, testNodeIP2, true, false)},
			want:    testNodeIP2,
		},
		{
			name:   "worker target skips NotReady and upgrading control planes",
			target: worker,
			objects: []client.Object{
				worker,
				makeCP("cp-a", "10.0.0.30", false, false), // NotReady, skipped
				makeCP("cp-b", "10.0.0.31", true, true),   // upgrading, skipped
				makeCP("cp-c", "10.0.0.32", true, false),  // picked
			},
			want: "10.0.0.32",
		},
		{
			name:    "worker target with only NotReady control planes returns empty",
			target:  worker,
			objects: []client.Object{worker, makeCP(fakeNodeB, testNodeIP2, false, false)},
			want:    "",
		},
		{
			name:    "worker target with no control-plane returns empty",
			target:  worker,
			objects: []client.Object{worker},
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tt.objects...).Build()
			r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})
			targetIP, _ := nodeutil.GetNodeIP(tt.target)
			got := r.pickEndpointIP(context.Background(), tt.target, targetIP)
			if got != tt.want {
				t.Fatalf("pickEndpointIP = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTalosBuildTalosUpgradeImage(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion
	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/metal-installer/abc:v1.10.0"},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if image != "factory.talos.dev/metal-installer/abc:"+fakeTalosVersion {
		t.Fatalf("expected version-swapped image, got: %s", image)
	}
}

func TestTalosBuildTalosUpgradeImage_InvalidFormat(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: "no-colon-image"},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	_, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err == nil {
		t.Fatal("expected error for invalid image format")
	}
}

func TestGetActiveDeadlineSeconds(t *testing.T) {
	timeout := 30 * time.Minute
	result := getActiveDeadlineSeconds(timeout)
	expected := int64(3*1800 + 600)
	if result != expected {
		t.Fatalf("getActiveDeadlineSeconds(%v) = %d, want %d", timeout, result, expected)
	}
}

func TestTalosUpgradeReconciler_MaintenanceWindowBlocks(t *testing.T) {
	scheme := newTestScheme()
	now := time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC)

	// Window: every day at 02:00 UTC for 4 hours (outside current time)
	tu := newTalosUpgrade("test", func(tu *tupprv1alpha1.TalosUpgrade) {
		controllerutil.AddFinalizer(tu, TalosUpgradeFinalizer)
		tu.Spec.Maintenance = &tupprv1alpha1.MaintenanceSpec{
			Windows: []tupprv1alpha1.WindowSpec{
				{
					Start:    testCronEvery2,
					Duration: metav1.Duration{Duration: 4 * time.Hour},
					Timezone: testTimezoneUTC,
				},
			},
		}
		tu.Status.ObservedGeneration = tu.Generation
	})

	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})
	r.Now = &fixedClock{now}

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
	var updated tupprv1alpha1.TalosUpgrade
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

func TestTalosUpgradeReconciler_MaintenanceWindowAllows(t *testing.T) {
	scheme := newTestScheme()
	now := time.Date(2025, 6, 15, 3, 0, 0, 0, time.UTC) // Inside window

	tu := newTalosUpgrade("test", func(tu *tupprv1alpha1.TalosUpgrade) {
		controllerutil.AddFinalizer(tu, TalosUpgradeFinalizer)
		tu.Spec.Maintenance = &tupprv1alpha1.MaintenanceSpec{
			Windows: []tupprv1alpha1.WindowSpec{
				{
					Start:    testCronEvery2,
					Duration: metav1.Duration{Duration: 4 * time.Hour},
					Timezone: testTimezoneUTC,
				},
			},
		}
		tu.Status.ObservedGeneration = tu.Generation
	})

	nodes := &corev1.NodeList{
		Items: []corev1.Node{
			{
				ObjectMeta: metav1.ObjectMeta{Name: fakeNodeA},
				Status: corev1.NodeStatus{
					Addresses: []corev1.NodeAddress{{Type: corev1.NodeInternalIP, Address: testNodeIP1}},
				},
			},
		},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tu).WithLists(nodes).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})
	r.Now = &fixedClock{now}
	// Inside window — should proceed with upgrade logic (find next node)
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
	var updated tupprv1alpha1.TalosUpgrade
	if err := cl.Get(context.Background(), types.NamespacedName{Name: testNameStr}, &updated); err != nil {
		t.Fatalf("failed to get updated upgrade: %v", err)
	}
	if strings.Contains(updated.Status.Message, "Waiting for maintenance window") {
		t.Fatalf("should not be blocked by maintenance window inside window, message: %s", updated.Status.Message)
	}
}

func TestTalosReconcile_MaintenanceWindowBetweenNodes(t *testing.T) {
	scheme := newTestScheme()
	now := time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC)

	tu := newTalosUpgrade("test",
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
		withCompletedNodes(fakeNodeA),
		func(tu *tupprv1alpha1.TalosUpgrade) {
			tu.Spec.Maintenance = &tupprv1alpha1.MaintenanceSpec{
				Windows: []tupprv1alpha1.WindowSpec{
					{
						Start:    testCronEvery2,
						Duration: metav1.Duration{Duration: 4 * time.Hour},
						Timezone: testTimezoneUTC,
					},
				},
			}
		},
	)

	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(tu).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})
	r.Now = &fixedClock{now}

	result, err := r.Reconcile(context.Background(), reconcile.Request{
		NamespacedName: types.NamespacedName{Name: testNameStr},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.RequeueAfter == 0 {
		t.Fatal("expected requeue when outside maintenance window")
	}

	updated := getTalosUpgrade(t, cl, "test")
	if updated.Status.Phase != tupprv1alpha1.JobPhaseMaintenanceWindow {
		t.Fatalf("expected phase MaintenanceWindow between nodes, got: %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, "between nodes") {
		t.Fatalf("expected inter-node message, got: %s", updated.Status.Message)
	}
	if updated.Status.NextMaintenanceWindow == nil {
		t.Fatal("expected nextMaintenanceWindow to be set")
	}
}

func TestTalosReconcile_WaitsForImageAvailability(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testInstallerABC},
	}

	// Setup ImageChecker to fail (simulate 500 error)
	ic := &mockImageChecker{
		availableImages: map[string]bool{}, // Empty map = image not found
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	r.ImageChecker = ic

	result := reconcileTalos(t, r, testUpgradeName)

	if result.RequeueAfter != 1*time.Minute {
		t.Fatalf("expected 1m requeue when image unavailable, got: %v", result.RequeueAfter)
	}

	// Verify Job was NOT created
	var jobList batchv1.JobList
	err := cl.List(context.Background(), &jobList)
	if err != nil {
		t.Fatalf("error not expected %s", err)
	}
	if len(jobList.Items) > 0 {
		t.Fatal("expected no job to be created when image is unavailable")
	}

	// Verify Status message
	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending, got: %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, "Waiting for image availability") {
		t.Fatalf("expected waiting message, got: %s", updated.Status.Message)
	}
}

func TestTalosReconcile_ReportsSchematicMismatchInStatus(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/metal-installer/old-schematic:v1.11.0"},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: "new-schematic"}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)

	if result.RequeueAfter != 1*time.Minute {
		t.Fatalf("expected 1m requeue when target image cannot be built, got: %v", result.RequeueAfter)
	}

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList); err != nil {
		t.Fatalf("error not expected %s", err)
	}
	if len(jobList.Items) > 0 {
		t.Fatal("expected no job to be created when target image cannot be built")
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending, got: %s", updated.Status.Phase)
	}
	cond := findProgressing(updated.Status.Conditions)
	if cond == nil {
		t.Fatal("missing Progressing condition")
		return
	}
	if cond.Reason != upgradeaudit.ReasonBuildTargetImage {
		t.Fatalf("expected Reason=%s, got %s", upgradeaudit.ReasonBuildTargetImage, cond.Reason)
	}
	if !strings.Contains(updated.Status.Message, "new-schematic") {
		t.Fatalf("expected message to name runtime schematic, got: %s", updated.Status.Message)
	}
}

func TestTalosReconcile_WaitsForJobOfSuspendedKubernetesUpgrade(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer, withPhase(tupprv1alpha1.JobPhasePending))
	ku := &tupprv1alpha1.KubernetesUpgrade{
		ObjectMeta: metav1.ObjectMeta{Name: "suspended-upgrade", UID: "ku-uid"},
		Status:     tupprv1alpha1.KubernetesUpgradeStatus{Phase: tupprv1alpha1.JobPhasePending},
	}
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:            "suspended-upgrade-job",
			Namespace:       testNamespace,
			Labels:          map[string]string{appPartOfLabelKey: appPartOfTuppr},
			OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(ku, tupprv1alpha1.GroupVersion.WithKind("KubernetesUpgrade"))},
		},
		Status: batchv1.JobStatus{Active: 1},
	}
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	for name, cached := range map[string][]client.Object{
		"cached":               {tu, ku, newNode(fakeNodeA, testNodeIP1), job},
		"not yet in the cache": {tu, ku, newNode(fakeNodeA, testNodeIP1)},
	} {
		t.Run(name, func(t *testing.T) {
			cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(cached...).WithStatusSubresource(tu, ku).Build()
			r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
			r.APIReader = fake.NewClientBuilder().WithScheme(scheme).WithObjects(tu, ku, job).Build()

			reconcileTalos(t, r, testUpgradeName)

			updated := getTalosUpgrade(t, cl, testUpgradeName)
			if cond := findProgressing(updated.Status.Conditions); cond == nil || cond.Reason != upgradeaudit.ReasonWaitingForOtherUpgrade {
				t.Fatalf("expected Reason=%s, got %s %q", upgradeaudit.ReasonWaitingForOtherUpgrade, updated.Status.Phase, updated.Status.Message)
			}
		})
	}
}

func TestTalosReconcile_ReportsReconcileErrorInStatus(t *testing.T) {
	tests := []struct {
		name       string
		failList   client.ObjectList
		errMsg     string
		wantReason string
	}{
		{name: "FindActiveJobs", failList: &batchv1.JobList{}, errMsg: "simulated job list failure", wantReason: upgradeaudit.ReasonFindActiveJobs},
		{name: "FindNextNodes", failList: &corev1.NodeList{}, errMsg: "simulated node list failure", wantReason: upgradeaudit.ReasonFindNextNodes},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			// An active phase, because the coordination check lists Jobs too.
			tu := newTalosUpgrade(testUpgradeName, withFinalizer, withPhase(tupprv1alpha1.JobPhaseHealthChecking))
			target := fmt.Sprintf("%T", tt.failList)
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(tu).WithStatusSubresource(tu).
				WithInterceptorFuncs(interceptor.Funcs{
					List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
						if fmt.Sprintf("%T", list) == target {
							return fmt.Errorf("%s", tt.errMsg)
						}
						return c.List(ctx, list, opts...)
					},
				}).Build()
			r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

			result := reconcileTalos(t, r, testUpgradeName)
			if result.RequeueAfter != 1*time.Minute {
				t.Fatalf("expected 1m requeue, got: %v", result.RequeueAfter)
			}

			updated := getTalosUpgrade(t, cl, testUpgradeName)
			if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
				t.Fatalf("expected phase Pending, got: %s", updated.Status.Phase)
			}
			cond := findProgressing(updated.Status.Conditions)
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

func TestTalosReconcile_ReportsCreateJobInStatus(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testInstallerABC},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).
		WithInterceptorFuncs(interceptor.Funcs{
			Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				if _, ok := obj.(*batchv1.Job); ok {
					return fmt.Errorf("simulated job create failure")
				}
				return c.Create(ctx, obj, opts...)
			},
		}).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 1*time.Minute {
		t.Fatalf("expected 1m requeue, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending, got: %s", updated.Status.Message)
	}
	cond := findProgressing(updated.Status.Conditions)
	if cond == nil {
		t.Fatal("missing Progressing condition")
		return
	}
	if cond.Reason != upgradeaudit.ReasonCreateJob {
		t.Fatalf("expected Reason=%s, got %s", upgradeaudit.ReasonCreateJob, cond.Reason)
	}
	if !strings.Contains(updated.Status.Message, "simulated job create failure") {
		t.Fatalf("expected message to include the underlying error, got: %s", updated.Status.Message)
	}
}

func TestTalosReconcile_DoesNotFlickerWhileWaitingForImage(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testInstallerABC},
	}
	ic := &mockImageChecker{availableImages: map[string]bool{}}
	hc := &mockHealthChecker{}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, hc)
	r.ImageChecker = ic

	for i := 0; i < 3; i++ {
		reconcileTalos(t, r, testUpgradeName)
		updated := getTalosUpgrade(t, cl, testUpgradeName)
		if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
			t.Fatalf("reconcile %d: expected Pending throughout, got: %s", i, updated.Status.Phase)
		}
		cond := findProgressing(updated.Status.Conditions)
		if cond == nil {
			t.Fatalf("reconcile %d: missing Progressing condition", i)
			return
		}
		if cond.Status != metav1.ConditionFalse {
			t.Fatalf("reconcile %d: expected Progressing=False, got %s", i, cond.Status)
		}
		if cond.Reason != upgradeaudit.ReasonWaitingForImage {
			t.Fatalf("reconcile %d: expected Reason=%s, got %s", i, upgradeaudit.ReasonWaitingForImage, cond.Reason)
		}
	}
}

func findProgressing(conditions []metav1.Condition) *metav1.Condition {
	for i := range conditions {
		if conditions[i].Type == tupprv1alpha1.ConditionTypeProgressing {
			return &conditions[i]
		}
	}
	return nil
}

func TestTalosReconcile_SetPhaseIsIdempotent(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)

	var statusPatches int
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu).WithStatusSubresource(tu).
		WithInterceptorFuncs(interceptor.Funcs{
			SubResourcePatch: func(ctx context.Context, c client.Client, subResourceName string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
				statusPatches++
				return c.Status().Patch(ctx, obj, patch, opts...)
			},
		}).Build()

	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	if err := r.setPhase(context.Background(), tu, tupprv1alpha1.JobPhaseHealthChecking, "Running health checks"); err != nil {
		t.Fatalf("first setPhase: %v", err)
	}
	if statusPatches != 1 {
		t.Fatalf("first setPhase should patch once, got %d", statusPatches)
	}

	if err := r.setPhase(context.Background(), tu, tupprv1alpha1.JobPhaseHealthChecking, "Running health checks"); err != nil {
		t.Fatalf("second setPhase: %v", err)
	}
	if statusPatches != 1 {
		t.Fatalf("identical second setPhase should not patch, got %d total", statusPatches)
	}

	if err := r.setPhase(context.Background(), tu, tupprv1alpha1.JobPhaseHealthChecking, "different message"); err != nil {
		t.Fatalf("third setPhase: %v", err)
	}
	if statusPatches != 2 {
		t.Fatalf("changed message should patch, got %d total", statusPatches)
	}
}

func TestTalosReconcile_ProceedsWhenImageAvailable(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)

	targetImage := "factory.talos.dev/installer/abc:" + fakeTalosVersion

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testInstallerABC},
	}

	ic := &mockImageChecker{
		availableImages: map[string]bool{
			targetImage: true,
		},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	r.ImageChecker = ic
	notifier := &mockNotifier{}
	r.Notifier = notifier
	// Run Reconcile
	result := reconcileTalos(t, r, testUpgradeName)

	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue (job created), got: %v", result.RequeueAfter)
	}

	var jobList batchv1.JobList
	err := cl.List(context.Background(), &jobList)
	if err != nil {
		t.Fatalf("error not expected %s", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatal("expected upgrade job to be created")
	}

	container := jobList.Items[0].Spec.Template.Spec.Containers[0]
	expectedArg := "--image=" + targetImage
	foundImageArg := false
	for _, arg := range container.Args {
		if arg == expectedArg {
			foundImageArg = true
			break
		}
	}
	if !foundImageArg {
		t.Fatalf("job does not contain expected image arg: %s", expectedArg)
	}

	if notifier.calls != 1 {
		t.Fatalf("expected one start notification, got %d", notifier.calls)
	}
	if notifier.lastTitle != "Tuppr Upgrade Started" {
		t.Fatalf("expected start notification title, got %q", notifier.lastTitle)
	}
	if notifier.lastMessage != "Node "+fakeNodeA+" is upgrading Talos from v1.10.0 -> "+fakeTalosVersion {
		t.Fatalf("expected start notification message for %s, got %q", fakeNodeA, notifier.lastMessage)
	}
}

func TestTalosReconcile_DoesNotSendDuplicateStartNotificationWithActiveJob(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	node := newNode(fakeNodeA, testNodeIP1)

	targetImage := "factory.talos.dev/installer/abc:" + fakeTalosVersion

	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: testV110Talos},
		installImages: map[string]string{testNodeIP1: testInstallerABC},
	}

	ic := &mockImageChecker{
		availableImages: map[string]bool{
			targetImage: true,
		},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()

	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	r.ImageChecker = ic
	notifier := &mockNotifier{}
	r.Notifier = notifier

	reconcileTalos(t, r, testUpgradeName)
	reconcileTalos(t, r, testUpgradeName)

	if notifier.calls != 1 {
		t.Fatalf("expected only one start notification while job is active, got %d", notifier.calls)
	}
}

type mockImageChecker struct {
	availableImages map[string]bool
	err             error
}

func (m *mockImageChecker) Check(ctx context.Context, imageRef string) error {
	if m.err != nil {
		return m.err
	}
	if m.availableImages == nil {
		return nil
	}
	if available, ok := m.availableImages[imageRef]; ok && available {
		return nil
	}
	// Simulate 500 or 404 error
	return fmt.Errorf("fetch failed after status: 500 Internal Server Error")
}

func TestTalosBuildTalosUpgradeImage_VersionSwapsFactoryImage(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testFactoryHcloudAbcV11},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "factory.talos.dev/hcloud-installer/abc:" + fakeTalosVersion
	if image != expected {
		t.Fatalf("expected %s, got %s", expected, image)
	}
}

func TestTalosBuildTalosUpgradeImage_VersionSwapsWithMatchingSchematic(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testFactoryHcloudAbcV11},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: testabc}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "factory.talos.dev/hcloud-installer/abc:" + fakeTalosVersion
	if image != expected {
		t.Fatalf("expected %s, got %s", expected, image)
	}
}

func TestTalosBuildTalosUpgradeImage_VersionSwapsPrivateRegistry(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: "registry.example.com/talos/abc123:v1.11.0"},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "registry.example.com/talos/abc123:" + fakeTalosVersion
	if image != expected {
		t.Fatalf("expected %s, got %s", expected, image)
	}
}

func TestTalosBuildTalosUpgradeImage_KeepsRegistryPort(t *testing.T) {
	tests := []struct {
		name      string
		schematic string
	}{
		{name: "no runtime schematic"},
		{name: "matching runtime schematic", schematic: testabc},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			tu := newTalosUpgrade(testUpgradeName, withFinalizer)
			tu.Spec.Talos.Version = fakeTalosVersion
			node := newNode(fakeNodeA, testNodeIP1)
			tc := &mockTalosClient{
				installImages: map[string]string{testNodeIP1: "registry.example.com:5000/metal-installer/abc:v1.11.0"},
				extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: tt.schematic}},
			}
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(tu, node).WithStatusSubresource(tu).Build()
			r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

			image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			expected := "registry.example.com:5000/metal-installer/abc:" + fakeTalosVersion
			if image != expected {
				t.Fatalf("expected %s, got %s", expected, image)
			}
		})
	}
}

func TestTalosBuildTalosUpgradeImage_MovesVanillaGenericInstallerToFactory(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = testV114Talos

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testInstallerV111},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {}},
		platforms:     map[string]string{testNodeIP1: "metal"},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("vanilla generic installer should move to the factory: %v", err)
	}
	expected := "factory.talos.dev/metal-installer/" + constants.DefaultSchematic + ":" + testV114Talos
	if image != expected {
		t.Fatalf("expected %s, got %s", expected, image)
	}
}

func TestTalosBuildTalosUpgradeImage_DefaultSchematicTakesRuntimeSchematic(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = testV114Talos

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: "factory.example.com/metal-installer/" + constants.DefaultSchematic + ":v1.14.0"},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: testCustomSchematic}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("default schematic install image should take the runtime schematic: %v", err)
	}
	expected := "factory.example.com/metal-installer/" + testCustomSchematic + ":" + testV114Talos
	if image != expected {
		t.Fatalf("expected %s, got %s", expected, image)
	}
}

func TestTalosBuildTalosUpgradeImage_KeepsVanillaGenericInstallerBelow114(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = "v1.13.9"

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testInstallerV111},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("generic installer should stay vanilla below 1.14: %v", err)
	}
	expected := constants.GenericInstallerRepo + ":v1.13.9"
	if image != expected {
		t.Fatalf("expected %s, got %s", expected, image)
	}
}

func TestTalosBuildTalosUpgradeImage_VanillaGenericInstallerNeedsPlatform(t *testing.T) {
	tests := []struct {
		name           string
		platform       string
		getPlatformErr error
	}{
		{name: "unsupported platform", platform: testPlatformContainer},
		{name: "platform metadata unavailable", getPlatformErr: fmt.Errorf("rpc error: code = Unavailable")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			tu := newTalosUpgrade(testUpgradeName, withFinalizer)
			tu.Spec.Talos.Version = testV114Talos
			node := newNode(fakeNodeA, testNodeIP1)
			tc := &mockTalosClient{
				installImages:  map[string]string{testNodeIP1: testInstallerV111},
				extensions:     map[string]talos.ExtensionInfo{testNodeIP1: {}},
				platforms:      map[string]string{testNodeIP1: tt.platform},
				getPlatformErr: tt.getPlatformErr,
			}
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(tu, node).WithStatusSubresource(tu).Build()
			r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

			_, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
			if err == nil {
				t.Fatal("expected the generic installer to be refused without a factory platform")
			}
		})
	}
}

func TestTalosBuildTalosUpgradeImage_BuildsFactoryImageFromRuntimeMetadata(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testInstallerV111},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: testabc}},
		platforms:     map[string]string{testNodeIP1: testPlatformHcloud},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("generic install image should use runtime metadata: %v", err)
	}
	expected := "factory.talos.dev/hcloud-installer/abc:" + fakeTalosVersion
	if image != expected {
		t.Fatalf("expected %s, got %s", expected, image)
	}
}

func TestFactoryInstallerRepo(t *testing.T) {
	tests := []struct {
		platform string
		want     string
		ok       bool
	}{
		{platform: testPlatformHcloud, want: "hcloud-installer", ok: true},
		{platform: "equinixMetal", want: "installer", ok: true},
		{platform: testPlatformContainer, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.platform, func(t *testing.T) {
			got, ok := factoryInstallerRepo(tt.platform)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("factoryInstallerRepo(%q) = (%q, %t), want (%q, %t)", tt.platform, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestImageRepo(t *testing.T) {
	const tag = ":v1.11.0"
	digest := "@sha256:" + strings.Repeat("0", 64)

	repos := []string{
		"installer",
		"registry.example.com/installer/abc",
		"registry.example.com:5000/installer/abc",
		"[fd00::5]:5000/installer/abc",
	}

	for _, repo := range repos {
		t.Run(repo, func(t *testing.T) {
			for _, suffix := range []string{tag, digest, tag + digest} {
				if got, ok := imageRepo(repo + suffix); got != repo || !ok {
					t.Errorf("imageRepo(%q) = %q, %t, want %q, true", repo+suffix, got, ok, repo)
				}
			}
			if _, ok := imageRepo(repo); ok {
				t.Errorf("imageRepo(%q) is ok without a tag or digest", repo)
			}
		})
	}
}

func TestTalosBuildTalosUpgradeImage_RefusesUnsafeRuntimeMetadataFallbacks(t *testing.T) {
	tests := []struct {
		name           string
		installImage   string
		platform       string
		getPlatformErr error
	}{
		{
			name:         "private mirror",
			installImage: "registry.home.example.com/siderolabs/installer:v1.11.0",
			platform:     testPlatformHcloud,
		},
		{
			name:         "unsupported platform",
			installImage: testInstallerV111,
			platform:     "container",
		},
		{
			name:           "platform metadata unavailable",
			installImage:   testInstallerV111,
			getPlatformErr: fmt.Errorf("rpc error: code = Unavailable"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			tu := newTalosUpgrade(testUpgradeName, withFinalizer)
			tu.Spec.Talos.Version = fakeTalosVersion
			node := newNode(fakeNodeA, testNodeIP1)
			tc := &mockTalosClient{
				installImages:  map[string]string{testNodeIP1: tt.installImage},
				extensions:     map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: testabc}},
				platforms:      map[string]string{testNodeIP1: tt.platform},
				getPlatformErr: tt.getPlatformErr,
			}
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(tu, node).WithStatusSubresource(tu).Build()
			r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

			_, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
			if err == nil {
				t.Fatal("expected unsafe runtime metadata fallback to be refused")
			}
			if !strings.Contains(err.Error(), constants.FactoryURLAnnotation) {
				t.Fatalf("error should point user at %s; got: %v", constants.FactoryURLAnnotation, err)
			}
		})
	}
}

func TestTalosBuildTalosUpgradeImage_RefusesGenericWithExtensions(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testInstallerV111},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Extensions: []string{"iscsi-tools"}}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	_, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err == nil {
		t.Fatal("expected refusal when generic installer paired with extensions")
	}
	if !strings.Contains(err.Error(), "iscsi-tools") {
		t.Fatalf("error should name the extensions; got: %v", err)
	}
}

func TestTalosBuildTalosUpgradeImage_PropagatesExtensionsErrorOnGeneric(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages:    map[string]string{testNodeIP1: testInstallerV111},
		getExtensionsErr: fmt.Errorf("rpc error: code = Unavailable"),
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	_, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err == nil {
		t.Fatal("expected the extension-read error to surface")
	}
}

func TestTalosBuildTalosUpgradeImage_FactoryURLAnnotationOverride(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)
	node.Annotations = map[string]string{
		constants.FactoryURLAnnotation: "factory.talos.dev/aws-installer/",
	}

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testFactoryHcloudAbcV11},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: testabc}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "factory.talos.dev/aws-installer/abc:" + fakeTalosVersion
	if image != expected {
		t.Fatalf("expected %s, got %s", expected, image)
	}
}

func TestTalosBuildTalosUpgradeImage_FactoryURLOverrideUsesSchematicAnnotation(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)
	node.Annotations = map[string]string{
		constants.FactoryURLAnnotation: testFactoryAwsURL,
		constants.SchematicAnnotation:  testCustomSchematic,
	}

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testInstallerV111},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("annotation fallback should provide schematic for first-time migration: %v", err)
	}
	expected := "factory.talos.dev/aws-installer/" + testCustomSchematic + ":" + fakeTalosVersion
	if image != expected {
		t.Fatalf("expected %s, got %s", expected, image)
	}
}

func TestTalosBuildTalosUpgradeImage_SchematicAnnotationOverridesRuntime(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)
	node.Annotations = map[string]string{
		constants.FactoryURLAnnotation: testFactoryAwsURL,
		constants.SchematicAnnotation:  testCustomSchematic,
	}

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testFactoryHcloudAbcV11},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: testabc}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	image, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "factory.talos.dev/aws-installer/" + testCustomSchematic + ":" + fakeTalosVersion
	if image != expected {
		t.Fatalf("schematic annotation should override runtime schematic; expected %s, got %s", expected, image)
	}
}

func TestTalosBuildTalosUpgradeImage_FactoryURLOverrideRequiresAnySchematic(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)
	node.Annotations = map[string]string{
		constants.FactoryURLAnnotation: testFactoryAwsURL,
	}

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: testInstallerV111},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	_, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err == nil {
		t.Fatal("expected error when FactoryURLAnnotation is set without any schematic source")
	}
	if !strings.Contains(err.Error(), constants.SchematicAnnotation) {
		t.Fatalf("error should point user at %s; got: %v", constants.SchematicAnnotation, err)
	}
}

func TestTalosBuildTalosUpgradeImage_RefusesSchematicMismatch(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: "factory.talos.dev/metal-installer/old-schematic:v1.11.0"},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Schematic: "new-schematic"}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	_, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err == nil {
		t.Fatal("expected error when install.image schematic doesn't match runtime")
	}
	if !strings.Contains(err.Error(), "new-schematic") {
		t.Fatalf("error should name the runtime schematic; got: %v", err)
	}
	if !strings.Contains(err.Error(), "upgrade it to that image manually") {
		t.Fatalf("error should offer the manual upgrade; got: %v", err)
	}
}

func TestTalosBuildTalosUpgradeImage_RefusesPrivateMirrorOfGenericWithExtensions(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Talos.Version = fakeTalosVersion

	node := newNode(fakeNodeA, testNodeIP1)

	tc := &mockTalosClient{
		installImages: map[string]string{testNodeIP1: "registry.home.example.com/siderolabs/installer:v1.11.0"},
		extensions:    map[string]talos.ExtensionInfo{testNodeIP1: {Extensions: []string{"iscsi-tools"}}},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	_, err := r.buildTalosUpgradeImage(context.Background(), tu, fakeNodeA)
	if err == nil {
		t.Fatal("expected refusal when a private mirror of the generic installer is paired with extensions")
	}
	if !strings.Contains(err.Error(), "iscsi-tools") {
		t.Fatalf("error should name the extensions; got: %v", err)
	}
}

func TestTalosGetSortedNodes_FilteringAndSorting(t *testing.T) {
	scheme := newTestScheme()

	// Define nodes with varying labels and names
	nodeA := newNode(testNodeAlpha, testNodeIP1)
	nodeA.Labels = map[string]string{testLabelTier: "frontend", upgradeContainerName: upgradingLabelValue}

	nodeB := newNode(testNodeBeta, testNodeIP2)
	nodeB.Labels = map[string]string{testLabelTier: testLabelBackend, upgradeContainerName: upgradingLabelValue}

	nodeC := newNode(testNodeCharlie, testNodeIP3)
	nodeC.Labels = map[string]string{testLabelTier: testLabelBackend, "upgrade": "false"}

	tests := []struct {
		name         string
		nodeSelector *metav1.LabelSelector
		expected     []string // Names in expected order
	}{
		{
			name:         "No selector returns all nodes sorted",
			nodeSelector: nil,
			expected:     []string{testNodeAlpha, testNodeBeta, testNodeCharlie},
		},
		{
			name: "Simple matchLabels filter",
			nodeSelector: &metav1.LabelSelector{
				MatchLabels: map[string]string{testLabelTier: testLabelBackend},
			},
			expected: []string{testNodeBeta, testNodeCharlie},
		},
		{
			name: "Complex matchExpressions (operator: In)",
			nodeSelector: &metav1.LabelSelector{
				MatchExpressions: []metav1.LabelSelectorRequirement{
					{
						Key:      testLabelTier,
						Operator: metav1.LabelSelectorOpIn,
						Values:   []string{"frontend", "other"},
					},
				},
			},
			expected: []string{testNodeAlpha},
		},
		{
			name: "Complex matchExpressions (operator: Exists)",
			nodeSelector: &metav1.LabelSelector{
				MatchExpressions: []metav1.LabelSelectorRequirement{
					{
						Key:      "upgrade",
						Operator: metav1.LabelSelectorOpExists,
					},
				},
			},
			expected: []string{testNodeAlpha, testNodeBeta, testNodeCharlie},
		},
		{
			name: "Filtering by value 'true' and verifying sort order",
			nodeSelector: &metav1.LabelSelector{
				MatchLabels: map[string]string{upgradeContainerName: upgradingLabelValue},
			},
			// alpha comes before beta alphabetically
			expected: []string{testNodeAlpha, testNodeBeta},
		},
		{
			name: "Empty result for non-matching selector",
			nodeSelector: &metav1.LabelSelector{
				MatchLabels: map[string]string{"non-existent": "label"},
			},
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh fake client for each test case
			cl := fake.NewClientBuilder().
				WithScheme(scheme).
				WithObjects(nodeA, nodeB, nodeC).
				Build()

			r := &Reconciler{
				Client: cl,
				Scheme: scheme,
			}

			nodes, err := r.getSortedNodes(context.Background(), tt.nodeSelector)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Check length
			if len(nodes) != len(tt.expected) {
				t.Fatalf("expected %d nodes, got %d. Result: %v", len(tt.expected), len(nodes), nodes)
			}

			// Check names and order
			for i, name := range tt.expected {
				if nodes[i].Name != name {
					t.Errorf("at index %d: expected node %s, got %s", i, name, nodes[i].Name)
				}
			}
		})
	}
}

func TestTalosGetSortedNodes_InvalidSelector(t *testing.T) {
	scheme := newTestScheme()
	cl := fake.NewClientBuilder().WithScheme(scheme).Build()
	r := &Reconciler{Client: cl}

	// An invalid operator like "BadOperator" will cause LabelSelectorAsSelector to error
	ns := &metav1.LabelSelector{
		MatchExpressions: []metav1.LabelSelectorRequirement{
			{
				Key:      testLabelTier,
				Operator: "BadOperator",
			},
		},
	}

	_, err := r.getSortedNodes(context.Background(), ns)
	if err == nil {
		t.Error("expected error for invalid nodeSelector, got nil")
	}
}

func TestDrainNode_CordonsAndDrains(t *testing.T) {
	scheme := newTestScheme()
	node := newNode(fakeNodeA, testNodeIP1)

	// Add a running pod on the node
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-pod",
			Namespace: testNamespace,
		},
		Spec: corev1.PodSpec{
			NodeName: fakeNodeA,
		},
		Status: corev1.PodStatus{
			Phase: corev1.PodRunning,
		},
	}

	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Drain = &tupprv1alpha1.DrainSpec{Enabled: true}

	// Create client with field indexer for spec.nodeName
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithIndex(&corev1.Pod{}, "spec.nodeName", func(obj client.Object) []string {
			return []string{obj.(*corev1.Pod).Spec.NodeName}
		}).
		WithObjects(node, pod).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	// Test drainNode
	err := r.drainNode(context.Background(), fakeNodeA, tu.Spec.Drain)
	if err != nil {
		t.Fatalf("drainNode() error = %v", err)
	}

	// Verify node is cordoned
	var updatedNode corev1.Node
	if err := cl.Get(context.Background(), types.NamespacedName{Name: fakeNodeA}, &updatedNode); err != nil {
		t.Fatalf("failed to get node: %v", err)
	}

	if !updatedNode.Spec.Unschedulable {
		t.Error("expected node to be cordoned after drain")
	}
}

func TestDrainNode_WithDisableEviction(t *testing.T) {
	scheme := newTestScheme()
	node := newNode(fakeNodeA, testNodeIP1)

	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Drain = &tupprv1alpha1.DrainSpec{
		Enabled:         true,
		DisableEviction: ptr.To(true),
	}

	// Create client with field indexer for spec.nodeName
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithIndex(&corev1.Pod{}, "spec.nodeName", func(obj client.Object) []string {
			return []string{obj.(*corev1.Pod).Spec.NodeName}
		}).
		WithObjects(node).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	// Test drainNode with disableEviction
	err := r.drainNode(context.Background(), fakeNodeA, tu.Spec.Drain)
	if err != nil {
		t.Fatalf("drainNode() with disableEviction error = %v", err)
	}

	// Verify node is cordoned
	var updatedNode corev1.Node
	if err := cl.Get(context.Background(), types.NamespacedName{Name: fakeNodeA}, &updatedNode); err != nil {
		t.Fatalf("failed to get node: %v", err)
	}

	if !updatedNode.Spec.Unschedulable {
		t.Error("expected node to be cordoned")
	}
}

func TestDrainNode_InvalidNode(t *testing.T) {
	scheme := newTestScheme()

	tu := newTalosUpgrade(testUpgradeName, withFinalizer)
	tu.Spec.Drain = &tupprv1alpha1.DrainSpec{Enabled: true}

	cl := fake.NewClientBuilder().WithScheme(scheme).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	// Test drainNode on non-existent node
	err := r.drainNode(context.Background(), "nonexistent-node", tu.Spec.Drain)
	if err == nil {
		t.Fatal("expected error for non-existent node, got nil")
	}
}

func TestTalosReconcile_BatchParallelism2_CreatesMultipleJobs(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withParallelism(2),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	nodeC := newNode(fakeNodeC, testNodeIP3)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
			testNodeIP3: testV110Talos,
		},
		installImages: map[string]string{
			testNodeIP1: testFactoryInstaller,
			testNodeIP2: testFactoryInstaller,
			testNodeIP3: testFactoryInstaller,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB, nodeC).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	// Should create 2 jobs (parallelism=2), not 1
	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 2 {
		t.Fatalf("expected 2 jobs for parallelism=2, got: %d", len(jobList.Items))
	}

	// Jobs should be for node-a and node-b (alphabetical order)
	jobNodes := map[string]bool{}
	for _, job := range jobList.Items {
		jobNodes[job.Labels[targetNodeLabelKey]] = true
	}
	if !jobNodes[fakeNodeA] || !jobNodes[fakeNodeB] {
		t.Fatalf("expected jobs for node-a and node-b, got: %v", jobNodes)
	}

	// Status should show Upgrading phase
	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseUpgrading {
		t.Fatalf("expected phase Upgrading, got: %s", updated.Status.Phase)
	}
}

func TestTalosReconcile_BatchAllJobsSucceed_FullLifecycle(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withParallelism(2),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	nodeC := newNode(fakeNodeC, testNodeIP3)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
			testNodeIP3: testV110Talos,
		},
		installImages: map[string]string{
			testNodeIP1: testFactoryInstaller,
			testNodeIP2: testFactoryInstaller,
			testNodeIP3: testFactoryInstaller,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB, nodeC).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	// --- Step 1: First reconcile creates jobs for node-a and node-b ---
	reconcileTalos(t, r, testUpgradeName)

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 2 {
		t.Fatalf("step 1: expected 2 jobs, got %d", len(jobList.Items))
	}

	// --- Step 2: Mark both jobs as succeeded, update mock ---
	for i := range jobList.Items {
		jobList.Items[i].Status.Succeeded = 1
		if err := cl.Status().Update(context.Background(), &jobList.Items[i]); err != nil {
			t.Fatalf("failed to update job status: %v", err)
		}
	}
	tc.nodeVersions[testNodeIP1] = fakeTalosVersion
	tc.nodeVersions[testNodeIP2] = fakeTalosVersion

	// Reconcile to process completed batch
	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if !slices.Contains(updated.Status.CompletedNodes, fakeNodeA) || !slices.Contains(updated.Status.CompletedNodes, fakeNodeB) {
		t.Fatalf("step 2: expected node-a and node-b in CompletedNodes, got: %v", updated.Status.CompletedNodes)
	}

	// --- Step 3: Next reconcile should create job for node-c (last batch) ---
	reconcileTalos(t, r, testUpgradeName)

	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	// Find job for node-c
	foundNodeC := false
	for _, job := range jobList.Items {
		if job.Labels[targetNodeLabelKey] == fakeNodeC {
			foundNodeC = true
			break
		}
	}
	if !foundNodeC {
		t.Fatal("step 3: expected job for node-c to be created")
	}

	// --- Step 4: Mark node-c job as succeeded ---
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	for i := range jobList.Items {
		if jobList.Items[i].Labels[targetNodeLabelKey] == fakeNodeC {
			jobList.Items[i].Status.Succeeded = 1
			if err := cl.Status().Update(context.Background(), &jobList.Items[i]); err != nil {
				t.Fatalf("failed to update job status: %v", err)
			}
		}
	}
	tc.nodeVersions[testNodeIP3] = fakeTalosVersion

	reconcileTalos(t, r, testUpgradeName)

	// --- Step 5: Final reconcile should complete ---
	reconcileTalos(t, r, testUpgradeName)

	updated = getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("step 5: expected phase Completed, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.CompletedNodes) != 3 {
		t.Fatalf("step 5: expected 3 completed nodes, got: %d", len(updated.Status.CompletedNodes))
	}
}

func TestTalosReconcile_BatchOneJobFails(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withParallelism(2),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	nodeC := newNode(fakeNodeC, testNodeIP3)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
			testNodeIP3: testV110Talos,
		},
		installImages: map[string]string{
			testNodeIP1: testFactoryInstaller,
			testNodeIP2: testFactoryInstaller,
			testNodeIP3: testFactoryInstaller,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB, nodeC).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	// Step 1: Create batch
	reconcileTalos(t, r, testUpgradeName)

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobList.Items))
	}

	// Step 2: Mark node-a succeeded, node-b failed
	for i := range jobList.Items {
		nodeName := jobList.Items[i].Labels[targetNodeLabelKey]
		if nodeName == fakeNodeA {
			jobList.Items[i].Status.Succeeded = 1
			tc.nodeVersions[testNodeIP1] = fakeTalosVersion
		} else {
			jobList.Items[i].Status = failedJobStatus(*jobList.Items[i].Spec.BackoffLimit + 1)
		}
		if err := cl.Status().Update(context.Background(), &jobList.Items[i]); err != nil {
			t.Fatalf("failed to update job status: %v", err)
		}
	}

	// Step 3: Reconcile — node-a completes, node-b's failed job is first held as
	// possibly rebooting, and only the expired deadline makes it a failure.
	reconcileTalos(t, r, testUpgradeName)
	expireRebootDeadlines(t, cl)
	reconcileTalos(t, r, testUpgradeName)
	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed after one job in batch fails, got: %s", updated.Status.Phase)
	}

	// node-a should be completed, node-b should be failed
	if !slices.Contains(updated.Status.CompletedNodes, fakeNodeA) {
		t.Fatalf("expected node-a in CompletedNodes, got: %v", updated.Status.CompletedNodes)
	}
	foundNodeBFailed := false
	for _, fn := range updated.Status.FailedNodes {
		if fn.NodeName == fakeNodeB {
			foundNodeBFailed = true
			break
		}
	}
	if !foundNodeBFailed {
		t.Fatalf("expected node-b in FailedNodes, got: %v", updated.Status.FailedNodes)
	}

	// node-c should NOT have been started
	if slices.Contains(updated.Status.CompletedNodes, fakeNodeC) {
		t.Fatal("expected node-c NOT to be started after batch failure")
	}
}

func TestTalosReconcile_BatchActiveJobsStillRunning(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
		withParallelism(2),
	)

	// Two active jobs
	jobA := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-upgrade-node-a-1234",
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Active: 1},
	}
	jobB := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "test-upgrade-node-b-5678",
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeB,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Active: 1},
	}

	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, jobA, jobB).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue for active batch, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseUpgrading {
		t.Fatalf("expected phase Upgrading while batch running, got: %s", updated.Status.Phase)
	}
}

func TestTalosReconcile_BatchDefaultParallelism(t *testing.T) {
	// Nil parallelism should behave like parallelism=1 (create 1 job)
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	// Parallelism is nil (default)

	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
		},
		installImages: map[string]string{
			testNodeIP1: testFactoryInstaller,
			testNodeIP2: testFactoryInstaller,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	var jobList batchv1.JobList
	if err := cl.List(context.Background(), &jobList, client.InNamespace(testNamespace)); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 1 {
		t.Fatalf("expected 1 job for default parallelism, got: %d", len(jobList.Items))
	}
	if jobList.Items[0].Labels[targetNodeLabelKey] != fakeNodeA {
		t.Fatalf("expected job for node-a (first alphabetically), got: %s",
			jobList.Items[0].Labels[targetNodeLabelKey])
	}
}

func TestGetParallelism(t *testing.T) {
	tests := []struct {
		name     string
		spec     tupprv1alpha1.TalosUpgradeSpec
		expected int
	}{
		{
			name:     "nil parallelism defaults to 1",
			spec:     tupprv1alpha1.TalosUpgradeSpec{},
			expected: 1,
		},
		{
			name:     "parallelism=1",
			spec:     tupprv1alpha1.TalosUpgradeSpec{Parallelism: ptr.To(int32(1))},
			expected: 1,
		},
		{
			name:     "parallelism=3",
			spec:     tupprv1alpha1.TalosUpgradeSpec{Parallelism: ptr.To(int32(3))},
			expected: 3,
		},
		{
			name:     "parallelism=0 defaults to 1",
			spec:     tupprv1alpha1.TalosUpgradeSpec{Parallelism: ptr.To(int32(0))},
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getParallelism(tt.spec)
			if got != tt.expected {
				t.Fatalf("getParallelism() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestFindNextNodes(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	nodeC := newNode(fakeNodeC, testNodeIP3)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
			testNodeIP3: testV110Talos,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB, nodeC).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	// Request 2 nodes
	nodes, _, err := r.findNextNodes(context.Background(), tu, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d: %v", len(nodes), nodes)
	}
	if nodes[0] != fakeNodeA || nodes[1] != fakeNodeB {
		t.Fatalf("expected [node-a, node-b], got: %v", nodes)
	}

	// Request more than available
	nodes, _, err = r.findNextNodes(context.Background(), tu, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 3 {
		t.Fatalf("expected 3 nodes (all available), got %d", len(nodes))
	}
}

func TestFindNextNodes_SkipsCompletedAndFailed(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withCompletedNodes(fakeNodeA),
		withFailedNodes(fakeNodeB),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	nodeC := newNode(fakeNodeC, testNodeIP3)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
			testNodeIP3: testV110Talos,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB, nodeC).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	nodes, _, err := r.findNextNodes(context.Background(), tu, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 1 || nodes[0] != fakeNodeC {
		t.Fatalf("expected only [node-c], got: %v", nodes)
	}
}

func TestFindNextNodes_ControllerNodeFirst(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	nodeC := newNode(fakeNodeC, testNodeIP3)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
			testNodeIP3: testV110Talos,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB, nodeC).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	r.ControllerNodeName = fakeNodeA

	// Request 2 — controller node (node-a) should come first
	nodes, _, err := r.findNextNodes(context.Background(), tu, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d: %v", len(nodes), nodes)
	}
	if nodes[0] != fakeNodeA || nodes[1] != fakeNodeB {
		t.Fatalf("expected [node-a, node-b], got: %v", nodes)
	}

	// Request all 3 — controller node should come first
	nodes, _, err = r.findNextNodes(context.Background(), tu, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 3 {
		t.Fatalf("expected 3 nodes, got %d: %v", len(nodes), nodes)
	}
	if nodes[0] != fakeNodeA {
		t.Fatalf("expected controller node %s first, got: %v", fakeNodeA, nodes)
	}
}

func TestFindNextNodes_ControllerNodeOnly(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
		withCompletedNodes(fakeNodeB, fakeNodeC),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	nodeC := newNode(fakeNodeC, testNodeIP3)

	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: testV110Talos,
			testNodeIP2: testV110Talos,
			testNodeIP3: testV110Talos,
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB, nodeC).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	r.ControllerNodeName = fakeNodeA

	// Only controller node left — it must still be returned
	nodes, _, err := r.findNextNodes(context.Background(), tu, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 1 || nodes[0] != fakeNodeA {
		t.Fatalf("expected [node-a], got: %v", nodes)
	}
}

func TestTalosReconcile_CompletedReentersOnNewNode(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseCompleted),
		withCompletedNodes(fakeNodeA),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{
			testNodeIP1: fakeTalosVersion, // already at target
			testNodeIP2: testV110Talos,    // newly joined, lagging
		},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Second {
		t.Fatalf("expected 5s requeue after re-entering Pending, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending after detecting drift, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.CompletedNodes) != 0 {
		t.Fatalf("expected CompletedNodes cleared on re-entry, got: %v", updated.Status.CompletedNodes)
	}
	if len(updated.Status.FailedNodes) != 0 {
		t.Fatalf("expected FailedNodes cleared on re-entry, got: %v", updated.Status.FailedNodes)
	}
}

func TestTalosReconcile_CompletedStaysWhenNoDrift(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseCompleted),
		withCompletedNodes(fakeNodeA),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: fakeTalosVersion},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != time.Hour {
		t.Fatalf("expected 1h requeue when no drift, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase to remain Completed when no drift, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.CompletedNodes) != 1 || updated.Status.CompletedNodes[0] != fakeNodeA {
		t.Fatalf("expected CompletedNodes preserved, got: %v", updated.Status.CompletedNodes)
	}
}

func TestTalosReconcile_FailedRemainsSticky(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseFailed),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: testV110Talos}, // would need upgrade
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Minute {
		t.Fatalf("expected 5m requeue for sticky Failed state, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase to remain Failed (sticky), got: %s", updated.Status.Phase)
	}
}

func TestNodeToTalosUpgrades_EnqueuesOnlyCompleted(t *testing.T) {
	scheme := newTestScheme()
	completed := newTalosUpgrade("completed-upgrade", withPhase(tupprv1alpha1.JobPhaseCompleted))
	pending := newTalosUpgrade("pending-upgrade", withPhase(tupprv1alpha1.JobPhasePending))
	failed := newTalosUpgrade("failed-upgrade", withPhase(tupprv1alpha1.JobPhaseFailed))
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(completed, pending, failed).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	requests := r.nodeToTalosUpgrades(context.Background(), &corev1.Node{})
	if len(requests) != 1 {
		t.Fatalf("expected 1 reconcile request (Completed only), got: %d", len(requests))
	}
	if requests[0].Name != "completed-upgrade" {
		t.Fatalf("expected request for completed-upgrade, got: %s", requests[0].Name)
	}
}

func TestNodeToTalosUpgrades_EmptyWhenNoneCompleted(t *testing.T) {
	scheme := newTestScheme()
	pending := newTalosUpgrade("pending-upgrade", withPhase(tupprv1alpha1.JobPhasePending))
	cl := fake.NewClientBuilder().WithScheme(scheme).WithObjects(pending).Build()
	r := newTalosReconciler(cl, scheme, &mockTalosClient{}, &mockHealthChecker{})

	requests := r.nodeToTalosUpgrades(context.Background(), &corev1.Node{})
	if len(requests) != 0 {
		t.Fatalf("expected 0 requests when no Completed upgrades, got: %d", len(requests))
	}
}

func TestFindNextNodes_SkipsUnreachableNode(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)

	// node-a is unreachable (transient dial timeout), node-b needs an upgrade.
	tc := &mockTalosClient{
		nodeVersions:    map[string]string{testNodeIP2: testV110Talos},
		nodeVersionErrs: map[string]error{testNodeIP1: fmt.Errorf("dial tcp %s:50000: i/o timeout", testNodeIP1)},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	nodes, unreachable, err := r.findNextNodes(context.Background(), tu, 2)
	if err != nil {
		t.Fatalf("expected no error for unreachable node, got: %v", err)
	}
	if len(unreachable) != 1 || unreachable[0] != fakeNodeA {
		t.Fatalf("expected unreachable [node-a], got: %v", unreachable)
	}
	if len(nodes) != 1 || nodes[0] != fakeNodeB {
		t.Fatalf("expected candidates [node-b], got: %v", nodes)
	}
}

func TestTalosReconcile_UnreachableNodePausesUpgrade(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhasePending),
	)
	nodeA := newNode(fakeNodeA, testNodeIP1)
	nodeB := newNode(fakeNodeB, testNodeIP2)

	tc := &mockTalosClient{
		nodeVersions:    map[string]string{testNodeIP2: testV110Talos},
		nodeVersionErrs: map[string]error{testNodeIP1: fmt.Errorf("dial tcp %s:50000: i/o timeout", testNodeIP1)},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, nodeA, nodeB).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != time.Minute {
		t.Fatalf("expected 1m requeue while node unreachable, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhasePending {
		t.Fatalf("expected phase Pending while node unreachable, got: %s", updated.Status.Phase)
	}
	if !strings.Contains(updated.Status.Message, fakeNodeA) {
		t.Fatalf("expected message naming the unreachable node, got: %s", updated.Status.Message)
	}
	if len(updated.Status.FailedNodes) != 0 {
		t.Fatalf("expected no failed nodes, got: %v", updated.Status.FailedNodes)
	}

	// No upgrade job may be created while a node is unreachable.
	jobList := &batchv1.JobList{}
	if err := cl.List(context.Background(), jobList); err != nil {
		t.Fatalf("failed to list jobs: %v", err)
	}
	if len(jobList.Items) != 0 {
		t.Fatalf("expected no jobs while node unreachable, got: %d", len(jobList.Items))
	}
}

func TestTalosReconcile_RebootingNodeRecordsDeadline(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseUpgrading),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: batchv1.JobStatus{Succeeded: 1},
	}
	tc := &mockTalosClient{
		checkReadyErr: fmt.Errorf("connection refused"),
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
	now := time.Now()
	r.Now = &fixedClock{t: now}

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue (rebooting), got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseRebooting {
		t.Fatalf("expected phase Rebooting, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.RebootingNodes) != 1 || updated.Status.RebootingNodes[0].NodeName != fakeNodeA {
		t.Fatalf("expected reboot tracking for node-a, got: %v", updated.Status.RebootingNodes)
	}
	wantDeadline := now.Add(TalosJobDefaultTimeout)
	if !updated.Status.RebootingNodes[0].Deadline.Time.Equal(wantDeadline.Truncate(time.Second)) {
		t.Fatalf("expected deadline %v, got: %v", wantDeadline, updated.Status.RebootingNodes[0].Deadline.Time)
	}
}

func TestTalosReconcile_RebootingNodeTimesOut_JobStillPresent(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseRebooting),
		withRebootingNodes(time.Now().Add(-time.Minute), fakeNodeA),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testJobNameNodeA,
			Namespace: testNamespace,
			Labels: map[string]string{
				appLabelKey:         talosUpgradeAppName,
				appInstanceLabelKey: testUpgradeName,
				appPartOfLabelKey:   appPartOfTuppr,
				targetNodeLabelKey:  fakeNodeA,
			},
		},
		Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
		Status: failedJobStatus(2),
	}
	tc := &mockTalosClient{
		checkReadyErr: fmt.Errorf("connection refused"),
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node, job).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 5*time.Second {
		t.Fatalf("expected 5s requeue after reboot timeout, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if len(updated.Status.FailedNodes) != 1 || updated.Status.FailedNodes[0].NodeName != fakeNodeA {
		t.Fatalf("expected node-a in failedNodes, got: %v", updated.Status.FailedNodes)
	}
	if !strings.Contains(updated.Status.FailedNodes[0].LastError, "did not become ready") {
		t.Fatalf("expected reboot-timeout error, got: %s", updated.Status.FailedNodes[0].LastError)
	}
	if len(updated.Status.RebootingNodes) != 0 {
		t.Fatalf("expected reboot tracking cleared, got: %v", updated.Status.RebootingNodes)
	}
}

// Upgrade Job GC'd (TTL) while the node is still down: the reboot wait must
// resume from status instead of erroring out in findNextNodes (issue #410).
func TestTalosReconcile_RebootingNodeAfterJobGC_KeepsWaiting(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseRebooting),
		withRebootingNodes(time.Now().Add(10*time.Minute), fakeNodeA),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		checkReadyErr: fmt.Errorf("connection refused"),
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	result := reconcileTalos(t, r, testUpgradeName)
	if result.RequeueAfter != 30*time.Second {
		t.Fatalf("expected 30s requeue while rebooting, got: %v", result.RequeueAfter)
	}

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseRebooting {
		t.Fatalf("expected phase Rebooting, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.FailedNodes) != 0 {
		t.Fatalf("expected no failed nodes while waiting, got: %v", updated.Status.FailedNodes)
	}
	if len(updated.Status.RebootingNodes) != 1 {
		t.Fatalf("expected reboot tracking kept, got: %v", updated.Status.RebootingNodes)
	}
}

func TestTalosReconcile_RebootingNodeAfterJobGC_TimesOut(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseRebooting),
		withRebootingNodes(time.Now().Add(-time.Minute), fakeNodeA),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		checkReadyErr: fmt.Errorf("connection refused"),
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
		t.Fatalf("expected phase Failed after reboot timeout, got: %s", updated.Status.Phase)
	}
	if len(updated.Status.FailedNodes) != 1 || updated.Status.FailedNodes[0].NodeName != fakeNodeA {
		t.Fatalf("expected node-a in failedNodes, got: %v", updated.Status.FailedNodes)
	}
	if !strings.Contains(updated.Status.FailedNodes[0].LastError, "did not become ready") {
		t.Fatalf("expected reboot-timeout error, got: %s", updated.Status.FailedNodes[0].LastError)
	}
	if len(updated.Status.RebootingNodes) != 0 {
		t.Fatalf("expected reboot tracking cleared, got: %v", updated.Status.RebootingNodes)
	}
}

// A verification error must not fail a rebooting node before its deadline,
// whether or not its Job still exists: mid-reboot Talos answers with
// non-transient errors and with the pre-upgrade version. Past the deadline the
// last error is the failure's cause.
func TestTalosReconcile_RebootingNodeVerifyErrors(t *testing.T) {
	const previousVersion = "v1.11.0"
	permissionDenied := grpcstatus.Error(codes.PermissionDenied, "not authorized")
	upgraded := func() *mockTalosClient {
		return &mockTalosClient{
			nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion},
			installImages: map[string]string{testNodeIP1: testFactoryInstaller},
		}
	}
	kubeletDown := func(n *corev1.Node) { n.Status.Conditions[0].Status = corev1.ConditionUnknown }
	staleReady := func(n *corev1.Node) { n.Status.NodeInfo.OSImage = "Talos (" + previousVersion + ")" }

	tests := []struct {
		name           string
		deadlineOffset time.Duration
		withJob        bool
		withoutNode    bool
		node           func(*corev1.Node)
		talos          *mockTalosClient
		wantFailed     string
	}{
		{
			name:           "PermissionDenied before the deadline keeps waiting",
			deadlineOffset: 10 * time.Minute,
			talos:          &mockTalosClient{checkReadyErr: permissionDenied},
		},
		{
			name:           "pre-upgrade version before the deadline keeps waiting",
			deadlineOffset: 10 * time.Minute,
			talos:          &mockTalosClient{nodeVersions: map[string]string{testNodeIP1: previousVersion}},
		},
		{
			name:           "missing Node object before the deadline keeps waiting",
			deadlineOffset: 10 * time.Minute,
			withoutNode:    true,
			talos:          &mockTalosClient{},
		},
		{
			name:           "pre-upgrade version past the deadline fails with the cause",
			deadlineOffset: -time.Minute,
			talos:          &mockTalosClient{nodeVersions: map[string]string{testNodeIP1: previousVersion}},
			wantFailed:     "current=" + previousVersion,
		},
		{
			name:           "PermissionDenied past the deadline fails with the cause",
			deadlineOffset: -time.Minute,
			talos:          &mockTalosClient{checkReadyErr: permissionDenied},
			wantFailed:     "not authorized",
		},
		{
			name:           "Job still present: PermissionDenied before the deadline keeps waiting",
			deadlineOffset: 10 * time.Minute,
			withJob:        true,
			talos:          &mockTalosClient{checkReadyErr: permissionDenied},
		},
		{
			name:           "Job still present: PermissionDenied past the deadline fails with the cause",
			deadlineOffset: -time.Minute,
			withJob:        true,
			talos:          &mockTalosClient{checkReadyErr: permissionDenied},
			wantFailed:     "not authorized",
		},
		{
			name:           "kubelet down before the deadline keeps waiting",
			deadlineOffset: 10 * time.Minute,
			node:           kubeletDown,
			talos:          upgraded(),
		},
		{
			name:           "kubelet down past the deadline fails with the cause",
			deadlineOffset: -time.Minute,
			node:           kubeletDown,
			talos:          upgraded(),
			wantFailed:     "not Ready in Kubernetes",
		},
		{
			name:           "Job still present: kubelet down before the deadline keeps waiting",
			deadlineOffset: 10 * time.Minute,
			withJob:        true,
			node:           kubeletDown,
			talos:          upgraded(),
		},
		{
			name:           "Job still present: kubelet down past the deadline fails with the cause",
			deadlineOffset: -time.Minute,
			withJob:        true,
			node:           kubeletDown,
			talos:          upgraded(),
			wantFailed:     "not Ready in Kubernetes",
		},
		{
			name:           "Ready from before the reboot keeps waiting",
			deadlineOffset: 10 * time.Minute,
			node:           staleReady,
			talos:          upgraded(),
		},
		{
			name:           "Ready from before the reboot past the deadline fails with the cause",
			deadlineOffset: -time.Minute,
			node:           staleReady,
			talos:          upgraded(),
			wantFailed:     "still shows Talos " + previousVersion,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			tu := newTalosUpgrade(testUpgradeName,
				withFinalizer,
				withPhase(tupprv1alpha1.JobPhaseRebooting),
				withRebootingNodes(time.Now().Add(tt.deadlineOffset), fakeNodeA),
			)
			objs := []client.Object{tu}
			if !tt.withoutNode {
				node := newNode(fakeNodeA, testNodeIP1)
				if tt.node != nil {
					tt.node(node)
				}
				objs = append(objs, node)
			}
			if tt.withJob {
				objs = append(objs, &batchv1.Job{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testJobNameNodeA,
						Namespace: testNamespace,
						Labels: map[string]string{
							appLabelKey:         talosUpgradeAppName,
							appInstanceLabelKey: testUpgradeName,
							appPartOfLabelKey:   appPartOfTuppr,
							targetNodeLabelKey:  fakeNodeA,
						},
					},
					Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
					Status: failedJobStatus(2),
				})
			}
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(objs...).WithStatusSubresource(tu).Build()
			r := newTalosReconciler(cl, scheme, tt.talos, &mockHealthChecker{})

			result := reconcileTalos(t, r, testUpgradeName)

			updated := getTalosUpgrade(t, cl, testUpgradeName)
			if tt.wantFailed == "" {
				if result.RequeueAfter != 30*time.Second {
					t.Fatalf("expected 30s requeue while rebooting, got: %v", result.RequeueAfter)
				}
				if updated.Status.Phase != tupprv1alpha1.JobPhaseRebooting {
					t.Fatalf("expected phase Rebooting, got: %s", updated.Status.Phase)
				}
				if len(updated.Status.FailedNodes) != 0 {
					t.Fatalf("expected no failed nodes while waiting, got: %v", updated.Status.FailedNodes)
				}
				if len(updated.Status.RebootingNodes) != 1 {
					t.Fatalf("expected reboot tracking kept, got: %v", updated.Status.RebootingNodes)
				}
				return
			}

			if len(updated.Status.FailedNodes) != 1 || updated.Status.FailedNodes[0].NodeName != fakeNodeA {
				t.Fatalf("expected node-a in failedNodes, got: %v", updated.Status.FailedNodes)
			}
			lastErr := updated.Status.FailedNodes[0].LastError
			if !strings.Contains(lastErr, "did not become ready") || !strings.Contains(lastErr, tt.wantFailed) {
				t.Fatalf("expected reboot-timeout error containing %q, got: %s", tt.wantFailed, lastErr)
			}
			if len(updated.Status.RebootingNodes) != 0 {
				t.Fatalf("expected reboot tracking cleared, got: %v", updated.Status.RebootingNodes)
			}
			// With the Job gone the run stops in the same pass; with the Job
			// present it requeues first and stops on the next one.
			if !tt.withJob && updated.Status.Phase != tupprv1alpha1.JobPhaseFailed {
				t.Fatalf("expected phase Failed, got: %s", updated.Status.Phase)
			}
		})
	}
}

// A Job can be garbage collected before its outcome is recorded. The upgrading
// label is then the only trace, and the node still has to become Ready.
func TestTalosReconcile_UnrecordedNodeWaitsForKubelet(t *testing.T) {
	for _, recovers := range []bool{true, false} {
		t.Run(fmt.Sprintf("kubelet recovers=%t", recovers), func(t *testing.T) {
			scheme := newTestScheme()
			tu := newTalosUpgrade(testUpgradeName,
				withFinalizer,
				withPhase(tupprv1alpha1.JobPhaseUpgrading),
			)
			tu.Spec.Policy.WaitForVolumeDetach = true
			node := newNode(fakeNodeA, testNodeIP1)
			node.Labels = map[string]string{constants.NodeUpgradingLabel: upgradingLabelValue}
			node.Spec.Unschedulable = true
			node.Status.Conditions[0].Status = corev1.ConditionUnknown
			tc := &mockTalosClient{
				nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion},
				installImages: map[string]string{testNodeIP1: testFactoryInstaller},
			}
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(tu, node).WithStatusSubresource(tu).Build()
			r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})
			getNode := func() *corev1.Node {
				t.Helper()
				got := &corev1.Node{}
				if err := cl.Get(context.Background(), client.ObjectKey{Name: fakeNodeA}, got); err != nil {
					t.Fatalf("get node: %v", err)
				}
				return got
			}

			reconcileTalos(t, r, testUpgradeName)
			updated := getTalosUpgrade(t, cl, testUpgradeName)
			if updated.Status.Phase != tupprv1alpha1.JobPhaseRebooting || len(updated.Status.CompletedNodes) != 0 {
				t.Fatalf("expected Rebooting with no completed nodes, got %s and %v", updated.Status.Phase, updated.Status.CompletedNodes)
			}
			if !getNode().Spec.Unschedulable {
				t.Fatal("expected the node to stay cordoned while it is not Ready")
			}

			if recovers {
				ready := getNode()
				ready.Status.Conditions[0].Status = corev1.ConditionTrue
				if err := cl.Status().Update(context.Background(), ready); err != nil {
					t.Fatalf("update node status: %v", err)
				}
			} else {
				expireRebootDeadlines(t, cl)
			}
			reconcileTalos(t, r, testUpgradeName)

			updated = getTalosUpgrade(t, cl, testUpgradeName)
			got := getNode()
			if completed := slices.Contains(updated.Status.CompletedNodes, fakeNodeA); completed != recovers {
				t.Fatalf("expected completed=%t, got completedNodes %v", recovers, updated.Status.CompletedNodes)
			}
			if got.Spec.Unschedulable == recovers {
				t.Fatalf("expected unschedulable=%t, got %t", !recovers, got.Spec.Unschedulable)
			}
			if !recovers && (len(updated.Status.FailedNodes) != 1 || updated.Status.Phase != tupprv1alpha1.JobPhaseFailed) {
				t.Fatalf("expected Failed with one failed node, got %s and %v", updated.Status.Phase, updated.Status.FailedNodes)
			}
		})
	}
}

// The upgrading label does not name its plan, so a node that another plan is
// upgrading must be left alone even when it runs this plan's target version.
func TestTalosReconcile_OverlappingPlanJobKeepsNode(t *testing.T) {
	tests := []struct {
		name         string
		otherVersion string
		wantPhase    tupprv1alpha1.JobPhase
	}{
		{name: "another node is pending", otherVersion: testV110Talos, wantPhase: tupprv1alpha1.JobPhaseDraining},
		{name: "the run has nothing left to upgrade", otherVersion: fakeTalosVersion, wantPhase: tupprv1alpha1.JobPhaseCompleted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			tu := newTalosUpgrade(testUpgradeName,
				withFinalizer,
				withPhase(tupprv1alpha1.JobPhaseUpgrading),
			)
			tu.Spec.Policy.WaitForVolumeDetach = true
			shared := newNode(fakeNodeA, testNodeIP1)
			shared.Labels = map[string]string{constants.NodeUpgradingLabel: upgradingLabelValue}
			shared.Spec.Unschedulable = true
			tc := &mockTalosClient{
				nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion, testNodeIP2: tt.otherVersion},
				installImages: map[string]string{testNodeIP2: testFactoryInstaller},
			}
			cl := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(tu, shared, newNode(fakeNodeB, testNodeIP2), upgradeJob("other", fakeNodeA, false)).
				WithStatusSubresource(tu).Build()
			r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

			reconcileTalos(t, r, testUpgradeName)

			updated := getTalosUpgrade(t, cl, testUpgradeName)
			if updated.Status.Phase != tt.wantPhase {
				t.Fatalf("expected phase %s, got: %s (%s)", tt.wantPhase, updated.Status.Phase, updated.Status.Message)
			}
			if slices.Contains(updated.Status.CompletedNodes, fakeNodeA) || len(updated.Status.RebootingNodes) != 0 {
				t.Fatalf("expected no outcome for node-a, got completed %v and rebooting %v", updated.Status.CompletedNodes, updated.Status.RebootingNodes)
			}
			if err := cl.Get(context.Background(), client.ObjectKeyFromObject(shared), shared); err != nil {
				t.Fatalf("get node: %v", err)
			}
			if !shared.Spec.Unschedulable || !hasUpgradingLabel(t, cl, fakeNodeA) {
				t.Fatal("expected node-a to stay cordoned and labeled")
			}
		})
	}
}

// A failure in the batch must reach status before the wait for its peers, which
// can outlast the failed Job, and must end the run however that wait ends.
func TestTalosReconcile_BatchFailureRecordedWhilePeerReboots(t *testing.T) {
	for _, tt := range []struct {
		name         string
		peerJobGone  bool
		peerRecovers bool
	}{
		{name: "peer recovers", peerRecovers: true},
		{name: "peer never recovers"},
		{name: "peer without a Job recovers", peerJobGone: true, peerRecovers: true},
		{name: "peer without a Job never recovers", peerJobGone: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			scheme := newTestScheme()
			tu := newTalosUpgrade(testUpgradeName,
				withFinalizer,
				withPhase(tupprv1alpha1.JobPhaseUpgrading),
				withParallelism(2),
				withHooks(nil, []tupprv1alpha1.HookSpec{cephNoutHook("unset-noout", "unset")}),
			)
			peer := newNode(fakeNodeB, testNodeIP2)
			peer.Labels = map[string]string{constants.NodeUpgradingLabel: upgradingLabelValue}
			peer.Status.Conditions[0].Status = corev1.ConditionUnknown
			builder := fake.NewClientBuilder().WithScheme(scheme).
				WithObjects(tu, newNode(fakeNodeA, testNodeIP1), peer).WithStatusSubresource(tu)
			for _, name := range []string{fakeNodeA, fakeNodeB} {
				if name == fakeNodeB && tt.peerJobGone {
					continue
				}
				job := &batchv1.Job{
					ObjectMeta: metav1.ObjectMeta{
						Name:      "job-" + name,
						Namespace: testNamespace,
						UID:       types.UID("uid-" + name),
						Labels: map[string]string{
							appLabelKey:         talosUpgradeAppName,
							appInstanceLabelKey: testUpgradeName,
							appPartOfLabelKey:   appPartOfTuppr,
							targetNodeLabelKey:  name,
						},
					},
					Spec:   batchv1.JobSpec{BackoffLimit: ptr.To(int32(2)), Template: corev1.PodTemplateSpec{}},
					Status: failedJobStatus(2),
				}
				builder.WithObjects(job, &corev1.Pod{
					ObjectMeta: metav1.ObjectMeta{
						Name:            "pod-" + name,
						Namespace:       testNamespace,
						OwnerReferences: []metav1.OwnerReference{*metav1.NewControllerRef(job, batchv1.SchemeGroupVersion.WithKind("Job"))},
					},
					Spec: corev1.PodSpec{NodeName: fakeNodeC},
				})
			}
			tc := &mockTalosClient{
				nodeVersions:  map[string]string{testNodeIP1: testV110Talos, testNodeIP2: fakeTalosVersion},
				installImages: map[string]string{testNodeIP2: testFactoryInstaller},
			}
			cl := builder.Build()
			r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

			reconcileTalos(t, r, testUpgradeName)
			if failed := getTalosUpgrade(t, cl, testUpgradeName).Status.FailedNodes; len(failed) != 1 || failed[0].NodeName != fakeNodeA {
				t.Fatalf("expected node-a in failedNodes after one pass, got: %v", failed)
			}
			reconcileTalos(t, r, testUpgradeName)

			updated := getTalosUpgrade(t, cl, testUpgradeName)
			if updated.Status.Phase != tupprv1alpha1.JobPhaseRebooting {
				t.Fatalf("expected phase Rebooting, got: %s", updated.Status.Phase)
			}
			if len(updated.Status.RebootingNodes) != 1 || updated.Status.RebootingNodes[0].NodeName != fakeNodeB {
				t.Fatalf("expected node-b in rebootingNodes, got: %v", updated.Status.RebootingNodes)
			}

			wantFailed := 1
			if tt.peerRecovers {
				if err := cl.Get(context.Background(), client.ObjectKeyFromObject(peer), peer); err != nil {
					t.Fatalf("get node: %v", err)
				}
				peer.Status.Conditions[0].Status = corev1.ConditionTrue
				if err := cl.Status().Update(context.Background(), peer); err != nil {
					t.Fatalf("update node status: %v", err)
				}
			} else {
				wantFailed = 2
				expireRebootDeadlines(t, cl)
			}
			reconcileTalos(t, r, testUpgradeName)
			reconcileTalos(t, r, testUpgradeName)

			updated = getTalosUpgrade(t, cl, testUpgradeName)
			if updated.Status.Phase != tupprv1alpha1.JobPhasePostHook || len(updated.Status.FailedNodes) != wantFailed {
				t.Fatalf("expected PostHook with %d failed node(s), got %s and %v", wantFailed, updated.Status.Phase, updated.Status.FailedNodes)
			}
			if completed := slices.Contains(updated.Status.CompletedNodes, fakeNodeB); completed != tt.peerRecovers {
				t.Fatalf("expected node-b completed=%t, got completedNodes %v", tt.peerRecovers, updated.Status.CompletedNodes)
			}
		})
	}
}

func TestTalosReconcile_RebootingNodeAfterJobGC_CompletesWhenReady(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseRebooting),
		withRebootingNodes(time.Now().Add(10*time.Minute), fakeNodeA),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	node.Status.NodeInfo.OSImage = "Talos (" + fakeTalosVersion + ")"
	// Node came back at the target version.
	tc := &mockTalosClient{
		nodeVersions:  map[string]string{testNodeIP1: fakeTalosVersion},
		installImages: map[string]string{testNodeIP1: testFactoryInstaller},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if !slices.Contains(updated.Status.CompletedNodes, fakeNodeA) {
		t.Fatalf("expected node-a in completedNodes, got: %v", updated.Status.CompletedNodes)
	}
	if len(updated.Status.FailedNodes) != 0 {
		t.Fatalf("expected no failed nodes, got: %v", updated.Status.FailedNodes)
	}
	if len(updated.Status.RebootingNodes) != 0 {
		t.Fatalf("expected reboot tracking cleared, got: %v", updated.Status.RebootingNodes)
	}
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase Completed, got: %s", updated.Status.Phase)
	}
}

// A leftover tracking entry for a node already recorded as completed (e.g. a
// crash between the two status patches) must be dropped, not re-verified.
func TestTalosReconcile_StaleRebootTrackingCleared(t *testing.T) {
	scheme := newTestScheme()
	tu := newTalosUpgrade(testUpgradeName,
		withFinalizer,
		withPhase(tupprv1alpha1.JobPhaseRebooting),
		withCompletedNodes(fakeNodeA),
		withRebootingNodes(time.Now().Add(10*time.Minute), fakeNodeA),
	)
	node := newNode(fakeNodeA, testNodeIP1)
	tc := &mockTalosClient{
		nodeVersions: map[string]string{testNodeIP1: fakeTalosVersion},
	}
	cl := fake.NewClientBuilder().WithScheme(scheme).
		WithObjects(tu, node).WithStatusSubresource(tu).Build()
	r := newTalosReconciler(cl, scheme, tc, &mockHealthChecker{})

	reconcileTalos(t, r, testUpgradeName)

	updated := getTalosUpgrade(t, cl, testUpgradeName)
	if len(updated.Status.RebootingNodes) != 0 {
		t.Fatalf("expected stale reboot tracking cleared, got: %v", updated.Status.RebootingNodes)
	}
	if !slices.Contains(updated.Status.CompletedNodes, fakeNodeA) {
		t.Fatalf("expected node-a to remain completed, got: %v", updated.Status.CompletedNodes)
	}
	if updated.Status.Phase != tupprv1alpha1.JobPhaseCompleted {
		t.Fatalf("expected phase Completed, got: %s", updated.Status.Phase)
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
	tu := &tupprv1alpha1.TalosUpgrade{
		ObjectMeta: metav1.ObjectMeta{Name: "reseed-talos"},
		Status: tupprv1alpha1.TalosUpgradeStatus{
			Phase: tupprv1alpha1.JobPhasePending,
			Conditions: []metav1.Condition{{
				Type:   tupprv1alpha1.ConditionTypeProgressing,
				Status: metav1.ConditionFalse,
				Reason: upgradeaudit.ReasonWaitingForImage,
			}},
		},
	}

	r.syncMetricsFromStatus(tu)

	reason, value, found := gatherProgressingSeries(t, metrics.UpgradeTypeTalos, "reseed-talos")
	if !found {
		t.Fatal("expected tuppr_upgrade_progressing series after syncMetricsFromStatus")
	}
	if reason != upgradeaudit.ReasonWaitingForImage || value != 0 {
		t.Fatalf("progressing = {reason: %s, value: %v}, want {%s, 0}", reason, value, upgradeaudit.ReasonWaitingForImage)
	}
}

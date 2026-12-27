package kubernetesupgrade

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	tupprv1alpha1 "github.com/home-operations/tuppr/api/v1alpha1"
	"github.com/home-operations/tuppr/internal/constants"
	"github.com/home-operations/tuppr/internal/controller/coordination"
	"github.com/home-operations/tuppr/internal/controller/maintenance"
	"github.com/home-operations/tuppr/internal/controller/nodeutil"
	"github.com/home-operations/tuppr/internal/controller/upgradeaudit"
	"github.com/home-operations/tuppr/internal/healthcheck"
	"github.com/home-operations/tuppr/internal/metrics"
)

func (r *Reconciler) processUpgrade(ctx context.Context, kubernetesUpgrade *tupprv1alpha1.KubernetesUpgrade) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("generation", kubernetesUpgrade.Generation)
	ctx = log.IntoContext(ctx, logger)

	logger.V(1).Info("Starting upgrade processing")

	// Ahead of every other status write, suspension included: each one records
	// the generation as observed, and the spec change would not restart the run.
	reset, err := r.handleGenerationChange(ctx, kubernetesUpgrade)
	if err != nil {
		return ctrl.Result{}, err
	}
	if reset {
		return ctrl.Result{RequeueAfter: time.Second * 30}, nil
	}

	suspended, err := r.handleSuspendAnnotation(ctx, kubernetesUpgrade)
	if err != nil {
		return ctrl.Result{}, err
	}
	if suspended {
		return ctrl.Result{RequeueAfter: time.Minute * 30}, nil
	}

	resetRequested, err := r.handleResetAnnotation(ctx, kubernetesUpgrade)
	if err != nil {
		return ctrl.Result{}, err
	}
	if resetRequested {
		return ctrl.Result{RequeueAfter: time.Second * 30}, nil
	}

	if kubernetesUpgrade.Status.Phase.IsTerminal() {
		if kubernetesUpgrade.Status.Phase == tupprv1alpha1.JobPhaseFailed {
			logger.V(1).Info("Kubernetes upgrade in terminal state, skipping", "phase", kubernetesUpgrade.Status.Phase)
			return ctrl.Result{RequeueAfter: time.Minute * 5}, nil
		}
		targetVersion := kubernetesUpgrade.Spec.Kubernetes.Version
		allUpgraded, err := r.areAllNodesUpgraded(ctx, targetVersion)
		if err != nil {
			return r.reportReconcileError(ctx, kubernetesUpgrade, upgradeaudit.ReasonCheckNodeVersions, "re-check node versions", time.Minute*5, err), nil
		}
		if allUpgraded {
			return ctrl.Result{RequeueAfter: time.Hour}, nil
		}
		cycles := kubernetesUpgrade.Status.CompletionCycles
		if cycles >= upgradeaudit.MaxCompletionCycles {
			message := fmt.Sprintf(
				"Some nodes never converged to %s after %d completion cycles; add the %s annotation or bump the spec to retry",
				targetVersion, cycles, constants.ResetAnnotation,
			)
			logger.Info("Completion cycles exhausted, marking upgrade Failed", "targetVersion", targetVersion, "cycles", cycles)
			if err := r.setPhase(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhaseFailed, "", message); err != nil {
				return ctrl.Result{}, fmt.Errorf("set Failed phase after exhausting completion cycles: %w", err)
			}
			return ctrl.Result{RequeueAfter: time.Hour}, nil
		}
		logger.Info("Node lagging target version, restarting campaign", "targetVersion", targetVersion, "cycle", cycles+1)
		if err := r.setPhaseWithUpdates(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhasePending, "", "", "Node lagging target version, restarting upgrade", map[string]any{
			statusFieldCompletionCycles: cycles + 1,
		}); err != nil {
			return ctrl.Result{}, fmt.Errorf("re-enter Pending after completion: %w", err)
		}
		kubernetesUpgrade.Status.CompletionCycles = cycles + 1
		return ctrl.Result{RequeueAfter: time.Second * 5}, nil
	}

	if !kubernetesUpgrade.Status.Phase.IsActive() {
		if result, done := r.checkMaintenanceWindow(ctx, kubernetesUpgrade); done {
			return result, nil
		}
		if result, done := r.checkCoordination(ctx, kubernetesUpgrade); done {
			return result, nil
		}
	}

	if activeJob, err := r.findActiveJob(ctx); err != nil {
		return r.reportReconcileError(ctx, kubernetesUpgrade, upgradeaudit.ReasonFindActiveJobs, "list active upgrade jobs", time.Minute, err), nil
	} else if activeJob != nil {
		logger.V(1).Info("Found active job, handling its status", "job", activeJob.Name)
		return r.handleJobStatus(ctx, kubernetesUpgrade, activeJob)
	}
	targetVersion := kubernetesUpgrade.Spec.Kubernetes.Version

	currentVersion, err := r.VersionGetter.GetCurrentKubernetesVersion(ctx)
	switch {
	case err != nil:
		logger.Error(err, "Failed to determine current Kubernetes version")
	// An unchanged write would still bump lastUpdated and trigger another
	// reconcile, doubling every pass while health checks fail.
	case kubernetesUpgrade.Status.CurrentVersion == currentVersion && kubernetesUpgrade.Status.TargetVersion == targetVersion:
	// The in-memory status keeps the previous versions: a completion later in
	// this pass records CurrentVersion as the history entry's FromVersion.
	default:
		if err := r.updateStatus(ctx, kubernetesUpgrade, map[string]any{
			statusFieldCurrentVersion: currentVersion,
			statusFieldTargetVersion:  targetVersion,
		}); err != nil {
			logger.Error(err, "Failed to update version status")
		}
	}

	allUpgraded, err := r.areAllNodesUpgraded(ctx, targetVersion)
	if err != nil {
		return r.reportReconcileError(ctx, kubernetesUpgrade, upgradeaudit.ReasonCheckNodeVersions, "check node versions", time.Minute, err), nil
	}

	if allUpgraded {
		logger.V(1).Info("All nodes verified at target version", "targetVersion", targetVersion)

		if !strings.HasPrefix(currentVersion, "v") {
			currentVersion = "v" + currentVersion
		}
		if currentVersion != targetVersion {
			logger.V(1).Info("Nodes are updated but API server still reports old version, waiting for propagation")
			return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
		}

		if err := r.setPhaseWithUpdates(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhaseCompleted, "", "", fmt.Sprintf("Kubernetes successfully upgraded to %s", targetVersion), map[string]any{
			statusFieldCurrentVersion: targetVersion,
			statusFieldTargetVersion:  targetVersion,
		}); err != nil {
			return ctrl.Result{}, fmt.Errorf("set Completed phase: %w", err)
		}
		return ctrl.Result{RequeueAfter: time.Hour}, nil
	}

	ctx = context.WithValue(ctx, metrics.ContextKeyUpgradeType, metrics.UpgradeTypeKubernetes)
	ctx = context.WithValue(ctx, metrics.ContextKeyUpgradeName, kubernetesUpgrade.Name)

	logger.V(1).Info("Kubernetes upgrade needed", "currentVersion", currentVersion, "targetVersion", targetVersion)

	if result, waiting := r.waitForHealthChecks(ctx, kubernetesUpgrade); waiting {
		return result, nil
	}

	// The window gate above is skipped once the run is active, and a run
	// waiting on health checks is (HealthChecking). Checks that pass after
	// the window closed must not start the upgrade.
	if result, done := r.checkMaintenanceWindow(ctx, kubernetesUpgrade); done {
		return result, nil
	}

	return r.startUpgrade(ctx, kubernetesUpgrade)
}

// waitForHealthChecks claims the upgrade turn, then evaluates the checks once.
// It reports waiting=true while another upgrade holds the turn or the checks
// fail. The start of the failure streak, kept in status, spaces out the
// re-evaluations and times how long the checks took to pass.
func (r *Reconciler) waitForHealthChecks(ctx context.Context, kubernetesUpgrade *tupprv1alpha1.KubernetesUpgrade) (ctrl.Result, bool) {
	if result, done := r.claimTurn(ctx, kubernetesUpgrade); done {
		return result, true
	}

	logger := log.FromContext(ctx)
	now := r.Now.Now()
	since := kubernetesUpgrade.Status.HealthChecksFailingSince
	checkErr := r.runHealthChecks(ctx, kubernetesUpgrade)

	if checkErr != nil {
		var extra map[string]any
		if since == nil {
			since = &metav1.Time{Time: now}
			extra = map[string]any{statusFieldHealthChecksFailingSince: since}
		}
		if err := r.setPhaseWithUpdates(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhaseHealthChecking, "", "", healthCheckWaitMessage(checkErr), extra); err != nil {
			logger.Error(err, "Failed to update phase for health check")
		} else {
			kubernetesUpgrade.Status.HealthChecksFailingSince = since
		}
		logger.V(1).Info("Waiting for health checks to pass", "error", checkErr.Error())
		return ctrl.Result{RequeueAfter: healthcheck.RetryAfter(now.Sub(since.Time))}, true
	}

	var waited time.Duration
	var extra map[string]any
	if since != nil {
		waited = now.Sub(since.Time)
		extra = map[string]any{statusFieldHealthChecksFailingSince: nil}
	}
	if len(kubernetesUpgrade.Spec.HealthChecks) > 0 {
		r.MetricsReporter.RecordHealthCheckDuration(metrics.UpgradeTypeKubernetes, kubernetesUpgrade.Name, waited.Seconds())
	}
	if err := r.setPhaseWithUpdates(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhaseHealthChecking, "", "", healthChecksRunningMessage, extra); err != nil {
		logger.Error(err, "Failed to update phase for health check")
	} else {
		kubernetesUpgrade.Status.HealthChecksFailingSince = nil
	}
	return ctrl.Result{}, false
}

func (r *Reconciler) checkMaintenanceWindow(ctx context.Context, kubernetesUpgrade *tupprv1alpha1.KubernetesUpgrade) (ctrl.Result, bool) {
	logger := log.FromContext(ctx)

	maintenanceRes, err := maintenance.CheckWindow(kubernetesUpgrade.Spec.Maintenance, r.Now.Now())
	if err != nil {
		return r.reportReconcileError(ctx, kubernetesUpgrade, upgradeaudit.ReasonCheckMaintenanceWindow, "evaluate maintenance window", 30*time.Second, err), true
	}
	if !maintenanceRes.Allowed {
		requeueAfter := maintenanceRes.RequeueAfter(r.Now.Now())
		nextTimestamp := maintenanceRes.NextWindowStart.Unix()
		r.MetricsReporter.RecordMaintenanceWindow(metrics.UpgradeTypeKubernetes, kubernetesUpgrade.Name, false, &nextTimestamp)
		message := fmt.Sprintf("Waiting for maintenance window (next: %s)", maintenanceRes.NextWindowStart.Format(time.RFC3339))
		if err := r.setPhaseWithUpdates(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhaseMaintenanceWindow, "", "", message, map[string]any{
			"nextMaintenanceWindow": metav1.NewTime(*maintenanceRes.NextWindowStart),
		}); err != nil {
			logger.Error(err, "Failed to update status for maintenance window")
		}
		return ctrl.Result{RequeueAfter: requeueAfter}, true
	}
	r.MetricsReporter.RecordMaintenanceWindow(metrics.UpgradeTypeKubernetes, kubernetesUpgrade.Name, true, nil)
	return ctrl.Result{}, false
}

func (r *Reconciler) checkCoordination(ctx context.Context, kubernetesUpgrade *tupprv1alpha1.KubernetesUpgrade) (ctrl.Result, bool) {
	logger := log.FromContext(ctx)

	blocked, message, err := coordination.IsAnotherUpgradeActive(ctx, r.Client, r.ControllerNamespace, kubernetesUpgrade.Name, coordination.UpgradeTypeKubernetes)
	if err != nil {
		return r.reportReconcileError(ctx, kubernetesUpgrade, upgradeaudit.ReasonCheckCoordination, "check for other active upgrades", time.Minute, err), true
	}
	if blocked {
		logger.V(1).Info("Waiting for another upgrade to complete", "reason", message)
		if err := r.setPendingWithReason(ctx, kubernetesUpgrade, upgradeaudit.ReasonWaitingForOtherUpgrade, message); err != nil {
			logger.Error(err, "Failed to update phase for coordination wait")
		}
		return ctrl.Result{RequeueAfter: time.Minute * 2}, true
	}
	return ctrl.Result{}, false
}

// claimTurn takes the upgrade turn through coordination.Claim, which moves a
// run that is not active yet into HealthChecking, the phase that makes other
// upgrades wait. checkCoordination alone cannot hold the turn: it reads the
// cache, which can lag a TalosUpgrade that started a moment ago. Returns
// done=true when the caller should return the result.
func (r *Reconciler) claimTurn(ctx context.Context, kubernetesUpgrade *tupprv1alpha1.KubernetesUpgrade) (ctrl.Result, bool) {
	logger := log.FromContext(ctx)

	reader := r.APIReader
	if reader == nil {
		reader = r.Client
	}
	blocked, message, err := coordination.Claim(ctx, reader, r.ControllerNamespace, kubernetesUpgrade.Name, coordination.UpgradeTypeKubernetes, kubernetesUpgrade.Status.Phase, func() error {
		return r.setPhase(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhaseHealthChecking, "", healthChecksRunningMessage)
	})
	switch {
	case errors.Is(err, coordination.ErrStalePhase):
		logger.V(1).Info("Cached phase is stale, retrying", "cachedPhase", kubernetesUpgrade.Status.Phase)
		return ctrl.Result{RequeueAfter: time.Second}, true
	case err != nil:
		return r.reportReconcileError(ctx, kubernetesUpgrade, upgradeaudit.ReasonCheckCoordination, "claim the upgrade turn", time.Minute, err), true
	case blocked:
		logger.Info("Another upgrade started first, waiting", "reason", message)
		if err := r.setPendingWithReason(ctx, kubernetesUpgrade, upgradeaudit.ReasonWaitingForOtherUpgrade, message); err != nil {
			logger.Error(err, "Failed to update phase for coordination wait")
		}
		return ctrl.Result{RequeueAfter: time.Minute * 2}, true
	}
	return ctrl.Result{}, false
}

func (r *Reconciler) startUpgrade(ctx context.Context, kubernetesUpgrade *tupprv1alpha1.KubernetesUpgrade) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	targetVersion := kubernetesUpgrade.Spec.Kubernetes.Version
	controllerNode, controllerIP, err := r.findControllerNode(ctx, targetVersion)
	if err != nil {
		logger.Error(err, "Failed to find controller node", "targetVersion", targetVersion)
		if err := r.setPhase(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhaseFailed, "", fmt.Sprintf("Failed to find controller node: %s", err.Error())); err != nil {
			logger.Error(err, "Failed to update phase for controller node failure")
		}
		return ctrl.Result{RequeueAfter: time.Minute * 5}, nil
	}

	logger.Info("Starting Kubernetes upgrade", "node", controllerNode, "controllerIP", controllerIP)

	job, err := r.createJob(ctx, kubernetesUpgrade, controllerNode, controllerIP)
	if err != nil {
		logger.Error(err, "Failed to create Kubernetes upgrade job", "node", controllerNode, "targetVersion", targetVersion)
		if err := r.setPhase(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhaseFailed, controllerNode, fmt.Sprintf("Failed to create job: %s", err.Error())); err != nil {
			logger.Error(err, "Failed to update phase for job creation failure")
		}
		return ctrl.Result{RequeueAfter: time.Minute}, nil
	}

	logger.Info("Successfully created Kubernetes upgrade job", "job", job.Name, "node", controllerNode)

	message := fmt.Sprintf("Upgrading Kubernetes to %s on controller node %s", kubernetesUpgrade.Spec.Kubernetes.Version, controllerNode)
	if err := r.setPhaseWithUpdates(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhaseUpgrading, "", controllerNode, message, map[string]any{
		statusFieldJobName: job.Name,
	}); err != nil {
		return ctrl.Result{}, fmt.Errorf("set Upgrading phase for job %s: %w", job.Name, err)
	}

	return ctrl.Result{RequeueAfter: time.Second * 30}, nil
}

func (r *Reconciler) findControllerNode(ctx context.Context, targetVersion string) (string, string, error) {
	nodeList := &corev1.NodeList{}
	if err := r.List(ctx, nodeList); err != nil {
		return "", "", fmt.Errorf("failed to list nodes: %w", err)
	}

	var fallbackName, fallbackIP string
	for _, node := range nodeList.Items {
		if _, isController := node.Labels["node-role.kubernetes.io/control-plane"]; !isController {
			continue
		}
		nodeIP, err := nodeutil.GetNodeIP(&node)
		if err != nil {
			log.FromContext(ctx).V(1).Info("Skipping control plane node without an IP", "node", node.Name)
			continue
		}
		if node.Status.NodeInfo.KubeletVersion != targetVersion {
			return node.Name, nodeIP, nil
		}
		if fallbackName == "" {
			fallbackName, fallbackIP = node.Name, nodeIP
		}
	}

	if fallbackName != "" {
		return fallbackName, fallbackIP, nil
	}

	return "", "", fmt.Errorf("no controller node found with node-role.kubernetes.io/control-plane label")
}

func (r *Reconciler) areAllControlPlaneNodesUpgraded(ctx context.Context, targetVersion string) (bool, error) {
	nodeList := &corev1.NodeList{}
	opts := []client.ListOption{
		client.MatchingLabels{"node-role.kubernetes.io/control-plane": ""},
	}

	if err := r.List(ctx, nodeList, opts...); err != nil {
		return false, fmt.Errorf("failed to list control plane nodes: %w", err)
	}

	if len(nodeList.Items) == 0 {
		return false, fmt.Errorf("no control plane nodes found")
	}

	for _, node := range nodeList.Items {
		if node.Status.NodeInfo.KubeletVersion != targetVersion {
			log.FromContext(ctx).V(1).Info("Control plane node not yet upgraded",
				"node", node.Name,
				"currentVersion", node.Status.NodeInfo.KubeletVersion,
				"targetVersion", targetVersion)
			return false, nil
		}
	}

	return true, nil
}

func (r *Reconciler) areAllNodesUpgraded(ctx context.Context, targetVersion string) (bool, error) {
	nodeList := &corev1.NodeList{}
	if err := r.List(ctx, nodeList); err != nil {
		return false, fmt.Errorf("failed to list nodes: %w", err)
	}

	if len(nodeList.Items) == 0 {
		return false, fmt.Errorf("no nodes found")
	}

	for _, node := range nodeList.Items {
		current := node.Status.NodeInfo.KubeletVersion
		// Empty means kubelet has not reported yet (e.g. Node just registered).
		// Skip rather than trigger a false drift; the hourly requeue re-checks.
		if current == "" {
			continue
		}
		if current != targetVersion {
			log.FromContext(ctx).V(1).Info("Node not yet upgraded",
				"node", node.Name,
				"currentVersion", current,
				"targetVersion", targetVersion)
			return false, nil
		}
	}

	return true, nil
}

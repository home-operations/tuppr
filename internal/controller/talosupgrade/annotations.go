package talosupgrade

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	tupprv1alpha1 "github.com/home-operations/tuppr/api/v1alpha1"
	"github.com/home-operations/tuppr/internal/constants"
	"github.com/home-operations/tuppr/internal/controller/upgradeaudit"
)

const resetMessage = "Reset requested via annotation"

func (r *Reconciler) handleSuspendAnnotation(ctx context.Context, talosUpgrade *tupprv1alpha1.TalosUpgrade) (bool, error) {
	if talosUpgrade.Annotations == nil {
		return false, nil
	}

	suspendValue, isSuspended := talosUpgrade.Annotations[constants.SuspendAnnotation]
	if !isSuspended {
		return false, nil
	}

	logger := log.FromContext(ctx)
	logger.V(1).Info("Suspend annotation found, controller is suspended",
		"suspendValue", suspendValue)

	message := fmt.Sprintf("Controller suspended via annotation (value: %s) - remove annotation to resume", suspendValue)
	if err := r.setPendingWithReason(ctx, talosUpgrade, upgradeaudit.ReasonSuspended, message); err != nil {
		return true, fmt.Errorf("update phase for suspension: %w", err)
	}

	return true, nil
}

func (r *Reconciler) handleResetAnnotation(ctx context.Context, talosUpgrade *tupprv1alpha1.TalosUpgrade) (bool, error) {
	if talosUpgrade.Annotations == nil {
		return false, nil
	}

	resetValue, hasReset := talosUpgrade.Annotations[constants.ResetAnnotation]
	if !hasReset {
		return false, nil
	}

	logger := log.FromContext(ctx)
	logger.Info("Reset annotation found, clearing upgrade state", "resetValue", resetValue)

	if wait, err := r.waitForHookJobsGone(ctx, talosUpgrade); wait {
		return true, err
	}

	// Status first: a reset whose annotation is gone cannot be retried. Written
	// once, because each status write wakes the controller: a rejected annotation
	// removal would otherwise be retried without backoff.
	if talosUpgrade.Status.Phase != tupprv1alpha1.JobPhasePending || talosUpgrade.Status.Message != resetMessage || hasRunProgress(&talosUpgrade.Status) {
		if err := r.setPhaseWithUpdates(ctx, talosUpgrade, tupprv1alpha1.JobPhasePending, "", nil, resetMessage, map[string]any{
			statusCompletedNodes:   []string{},
			statusFailedNodes:      []tupprv1alpha1.NodeUpgradeStatus{},
			statusRebootingNodes:   []tupprv1alpha1.NodeRebootStatus{},
			statusPreHookIndex:     0,
			statusPostHookIndex:    0,
			statusPreHookFailed:    false,
			statusPrePulledNodes:   []tupprv1alpha1.PrePulledNode{},
			statusPrePullFailure:   nil,
			statusCompletionCycles: 0,
		}); err != nil {
			return false, fmt.Errorf("reset status after annotation: %w", err)
		}
		talosUpgrade.Status.CompletionCycles = 0
		resetRunProgress(&talosUpgrade.Status)
	}

	// Not a full-object Update, which would undo a concurrent edit.
	patch := fmt.Appendf(nil, `{"metadata":{"annotations":{%q:null}}}`, constants.ResetAnnotation)
	if err := r.Patch(ctx, talosUpgrade, client.RawPatch(types.MergePatchType, patch)); err != nil {
		return false, fmt.Errorf("remove reset annotation: %w", err)
	}

	return true, nil
}

func (r *Reconciler) handleGenerationChange(ctx context.Context, talosUpgrade *tupprv1alpha1.TalosUpgrade) (bool, error) {
	if talosUpgrade.Status.ObservedGeneration >= talosUpgrade.Generation {
		return false, nil
	}

	logger := log.FromContext(ctx)
	logger.Info("Spec changed, resetting upgrade process",
		"generation", talosUpgrade.Generation,
		"observed", talosUpgrade.Status.ObservedGeneration)

	if wait, err := r.waitForHookJobsGone(ctx, talosUpgrade); wait {
		return true, err
	}

	if err := r.setPhaseWithUpdates(ctx, talosUpgrade, tupprv1alpha1.JobPhasePending, "", nil, "Spec updated, restarting upgrade process", map[string]any{
		statusCompletedNodes:   []string{},
		statusFailedNodes:      []tupprv1alpha1.NodeUpgradeStatus{},
		statusRebootingNodes:   []tupprv1alpha1.NodeRebootStatus{},
		statusPreHookIndex:     0,
		statusPostHookIndex:    0,
		statusPreHookFailed:    false,
		statusPrePulledNodes:   []tupprv1alpha1.PrePulledNode{},
		statusPrePullFailure:   nil,
		statusCompletionCycles: 0,
	}); err != nil {
		return false, err
	}
	talosUpgrade.Status.CompletionCycles = 0
	resetRunProgress(&talosUpgrade.Status)
	return true, nil
}

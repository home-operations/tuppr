package kubernetesupgrade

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

func (r *Reconciler) handleSuspendAnnotation(ctx context.Context, kubernetesUpgrade *tupprv1alpha1.KubernetesUpgrade) (bool, error) {
	if kubernetesUpgrade.Annotations == nil {
		return false, nil
	}

	suspendValue, isSuspended := kubernetesUpgrade.Annotations[constants.SuspendAnnotation]
	if !isSuspended {
		return false, nil
	}

	log.FromContext(ctx).V(1).Info("Suspend annotation found, controller is suspended", "suspendValue", suspendValue)

	message := fmt.Sprintf("Controller suspended via annotation (value: %s) - remove annotation to resume", suspendValue)
	if err := r.setPendingWithReason(ctx, kubernetesUpgrade, upgradeaudit.ReasonSuspended, message); err != nil {
		return true, fmt.Errorf("set suspended phase: %w", err)
	}

	return true, nil
}

func (r *Reconciler) handleResetAnnotation(ctx context.Context, kubernetesUpgrade *tupprv1alpha1.KubernetesUpgrade) (bool, error) {
	if kubernetesUpgrade.Annotations == nil {
		return false, nil
	}

	resetValue, hasReset := kubernetesUpgrade.Annotations[constants.ResetAnnotation]
	if !hasReset {
		return false, nil
	}

	logger := log.FromContext(ctx)
	logger.Info("Reset annotation found, clearing Kubernetes upgrade state", "resetValue", resetValue)

	// Status first: a reset whose annotation is gone cannot be retried. Written
	// once, because each status write wakes the controller: a rejected annotation
	// removal would otherwise be retried without backoff.
	if kubernetesUpgrade.Status.Phase != tupprv1alpha1.JobPhasePending || kubernetesUpgrade.Status.Message != resetMessage {
		if err := r.setPhaseWithUpdates(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhasePending, "", "", resetMessage, map[string]any{
			statusFieldJobName:          "",
			"retries":                   0,
			statusFieldLastError:        "",
			statusFieldCompletionCycles: 0,
		}); err != nil {
			return false, fmt.Errorf("reset status after annotation: %w", err)
		}
		kubernetesUpgrade.Status.CompletionCycles = 0
	}

	// Not a full-object Update, which would undo a concurrent edit.
	patch := fmt.Appendf(nil, `{"metadata":{"annotations":{%q:null}}}`, constants.ResetAnnotation)
	if err := r.Patch(ctx, kubernetesUpgrade, client.RawPatch(types.MergePatchType, patch)); err != nil {
		return false, fmt.Errorf("remove reset annotation: %w", err)
	}

	return true, nil
}

func (r *Reconciler) handleGenerationChange(ctx context.Context, kubernetesUpgrade *tupprv1alpha1.KubernetesUpgrade) (bool, error) {
	if kubernetesUpgrade.Status.ObservedGeneration >= kubernetesUpgrade.Generation {
		return false, nil
	}

	logger := log.FromContext(ctx)
	logger.Info("Spec generation changed, resetting Kubernetes upgrade process",
		"generation", kubernetesUpgrade.Generation,
		"observed", kubernetesUpgrade.Status.ObservedGeneration,
		"targetVersion", kubernetesUpgrade.Spec.Kubernetes.Version)

	message := fmt.Sprintf("Spec updated to %s, restarting upgrade process", kubernetesUpgrade.Spec.Kubernetes.Version)
	if err := r.setPhaseWithUpdates(ctx, kubernetesUpgrade, tupprv1alpha1.JobPhasePending, "", "", message, map[string]any{
		statusFieldJobName:          "",
		"retries":                   0,
		statusFieldLastError:        "",
		statusFieldCompletionCycles: 0,
	}); err != nil {
		return false, err
	}
	kubernetesUpgrade.Status.CompletionCycles = 0
	return true, nil
}

package coordination

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/home-operations/tuppr/api/v1alpha1"
	"github.com/home-operations/tuppr/internal/controller/jobs"
)

const (
	UpgradeTypeTalos      = "talos"
	UpgradeTypeKubernetes = "kubernetes"
)

var ErrOtherUpgradeInProgress = errors.New("another upgrade is in progress")

// ErrStalePhase reports that the caller read an active phase from its cache
// while the API server holds a phase that is not active. The caller must not
// act on that copy: its turn is gone and another upgrade may hold it.
var ErrStalePhase = errors.New("cached phase is active but the current phase is not")

// claimMu makes Claim atomic across both controllers. A process-wide mutex is
// enough because one manager process runs them: leader election keeps a
// second replica passive.
var claimMu sync.Mutex

// Claim gives the caller the upgrade turn. A caller whose current phase is
// active holds the turn already. Otherwise Claim checks for another active
// upgrade and, when there is none, calls claim, which must move the caller
// into an active phase. No other Claim runs between the check and that write,
// so two upgrades cannot both pass. reader must not be a cache: a cached read
// can miss the phase a Claim wrote a moment ago, the caller's own included,
// which is why cachedPhase is compared with the current phase.
func Claim(ctx context.Context, reader client.Reader, jobNamespace string, current metav1.Object, currentUpgradeType string, cachedPhase v1alpha1.JobPhase, claim func() error) (bool, string, error) {
	claimMu.Lock()
	defer claimMu.Unlock()

	phase, err := currentPhase(ctx, reader, current.GetName(), currentUpgradeType)
	if err != nil {
		return false, "", err
	}
	if phase.IsActive() {
		return false, "", nil
	}
	if cachedPhase.IsActive() {
		return false, "", ErrStalePhase
	}

	blocked, message, err := IsAnotherUpgradeActive(ctx, reader, jobNamespace, current, currentUpgradeType)
	if err != nil || blocked {
		return blocked, message, err
	}
	return false, "", claim()
}

func currentPhase(ctx context.Context, reader client.Reader, name, upgradeType string) (v1alpha1.JobPhase, error) {
	key := client.ObjectKey{Name: name}
	switch upgradeType {
	case UpgradeTypeTalos:
		upgrade := &v1alpha1.TalosUpgrade{}
		if err := reader.Get(ctx, key, upgrade); err != nil {
			return "", fmt.Errorf("failed to get TalosUpgrade %s: %w", name, err)
		}
		return upgrade.Status.Phase, nil
	case UpgradeTypeKubernetes:
		upgrade := &v1alpha1.KubernetesUpgrade{}
		if err := reader.Get(ctx, key, upgrade); err != nil {
			return "", fmt.Errorf("failed to get KubernetesUpgrade %s: %w", name, err)
		}
		return upgrade.Status.Phase, nil
	default:
		return "", nil
	}
}

// IsAnotherUpgradeActive reports whether the caller must wait for another
// upgrade, because of its phase or because one of its Jobs in jobNamespace is
// still running.
func IsAnotherUpgradeActive(ctx context.Context, c client.Reader, jobNamespace string, current metav1.Object, currentUpgradeType string) (bool, string, error) {
	var blocked bool
	var message string
	var err error
	switch currentUpgradeType {
	case UpgradeTypeTalos:
		blocked, message, err = isTalosUpgradeBlocking(ctx, c, current.GetName())
	case UpgradeTypeKubernetes:
		blocked, message, err = isKubernetesUpgradeBlocking(ctx, c)
	default:
		return false, "", nil
	}
	if err != nil || blocked {
		return blocked, message, err
	}
	return isJobBlocking(ctx, c, jobNamespace, current.GetUID())
}

// isJobBlocking checks for a running Job of another upgrade. The phase does not
// show every one of them: a suspended run, for example, is Pending while the
// Job it started goes on. A Job that is stuck on a node that has gone down does
// not hold up other upgrades once it is deleted.
func isJobBlocking(ctx context.Context, c client.Reader, namespace string, currentUID types.UID) (bool, string, error) {
	jobList := &batchv1.JobList{}
	if err := c.List(ctx, jobList,
		client.InNamespace(namespace),
		client.MatchingLabels{jobs.AppPartOfLabelKey: jobs.AppPartOfTuppr},
	); err != nil {
		return false, "", fmt.Errorf("failed to list upgrade jobs: %w", err)
	}

	for i := range jobList.Items {
		job := &jobList.Items[i]
		owner := metav1.GetControllerOf(job)
		if owner == nil || owner.APIVersion != v1alpha1.GroupVersion.String() || owner.UID == currentUID {
			continue
		}
		if jobs.IsTerminal(job) || jobs.IsStuck(job, time.Now()) {
			continue
		}
		return true, fmt.Sprintf("Waiting for a running Job of %s '%s' to finish", owner.Kind, owner.Name), nil
	}

	return false, "", nil
}

// isTalosUpgradeBlocking checks if a Talos upgrade can proceed.
// Rules:
// 1. Block if ANY Kubernetes upgrade is InProgress.
// 2. Block if OTHER Talos upgrades are InProgress (but allow self).
func isTalosUpgradeBlocking(ctx context.Context, c client.Reader, currentUpgradeName string) (bool, string, error) {
	kubernetesUpgrades := &v1alpha1.KubernetesUpgradeList{}
	if err := c.List(ctx, kubernetesUpgrades); err != nil {
		return false, "", fmt.Errorf("failed to list KubernetesUpgrade resources: %w", err)
	}

	for _, upgrade := range kubernetesUpgrades.Items {
		if upgrade.Status.Phase.IsActive() {
			return true, fmt.Sprintf("Waiting for KubernetesUpgrade '%s' to complete", upgrade.Name), nil
		}
	}

	talosUpgrades := &v1alpha1.TalosUpgradeList{}
	if err := c.List(ctx, talosUpgrades); err != nil {
		return false, "", fmt.Errorf("failed to list TalosUpgrade resources: %w", err)
	}

	for _, upgrade := range talosUpgrades.Items {
		if upgrade.Name == currentUpgradeName {
			continue
		}

		if upgrade.Status.Phase.IsActive() {
			return true, fmt.Sprintf("Waiting for another TalosUpgrade plan '%s' to complete", upgrade.Name), nil
		}
	}

	return false, "", nil
}

// isKubernetesUpgradeBlocking checks if a Kubernetes upgrade can proceed.
// Rules:
//  1. Block if ANY Talos upgrade is InProgress OR Pending.
//     (Kubernetes upgrades are critical; we don't want to start if a Talos upgrade is even queued).
//  2. Block if ANY Talos upgrade has a spec change its controller has not
//     observed: it is queued, whatever phase the last run left behind.
func isKubernetesUpgradeBlocking(ctx context.Context, c client.Reader) (bool, string, error) {
	talosUpgrades := &v1alpha1.TalosUpgradeList{}
	if err := c.List(ctx, talosUpgrades); err != nil {
		return false, "", fmt.Errorf("failed to list TalosUpgrade resources: %w", err)
	}

	for _, upgrade := range talosUpgrades.Items {
		if upgrade.Status.Phase.IsActive() || upgrade.Status.Phase == v1alpha1.JobPhasePending ||
			upgrade.Status.ObservedGeneration < upgrade.Generation {
			return true, fmt.Sprintf("Waiting for TalosUpgrade '%s' to complete", upgrade.Name), nil
		}
	}

	return false, "", nil
}

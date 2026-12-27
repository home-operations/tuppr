package talosupgrade

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	tupprv1alpha1 "github.com/home-operations/tuppr/api/v1alpha1"
	"github.com/home-operations/tuppr/internal/controller/jobs"
	"github.com/home-operations/tuppr/internal/controller/nodeutil"
)

const (
	hookPhasePre  = "pre"
	hookPhasePost = "post"

	hookJobAppName            = "talos-upgrade-hook"
	hookPhaseLabel            = "tuppr.home-operations.com/hook-phase"
	hookNameLabel             = "tuppr.home-operations.com/hook-name"
	hookIndexLabel            = "tuppr.home-operations.com/hook-index"
	hookJobActiveDeadline     = int64(600)
	hookJobBackoffLimit       = int32(0)
	hookJobTTLAfterFinished   = int32(300)
	hookJobGracePeriodSeconds = int64(30)

	// hookJobStopTimeout bounds how long a reset waits for a deleted hook Job
	// to go. A pod on a node that has gone down can stay Terminating until
	// the node returns, and a reset must not hang on it.
	hookJobStopTimeout = 2 * time.Minute
)

func hookList(tu *tupprv1alpha1.TalosUpgrade, phase string) []tupprv1alpha1.HookSpec {
	if phase == hookPhasePre {
		return tu.Spec.Hooks.Pre
	}
	return tu.Spec.Hooks.Post
}

func hookIndex(tu *tupprv1alpha1.TalosUpgrade, phase string) int {
	if phase == hookPhasePre {
		return tu.Status.PreHookIndex
	}
	return tu.Status.PostHookIndex
}

// processHookPhase advances the pre or post hook sequence by one step.
// done=true means the parent phase should transition out (whether all hooks
// succeeded, or a pre-hook failed and the run should be marked failed).
func (r *Reconciler) processHookPhase(ctx context.Context, tu *tupprv1alpha1.TalosUpgrade, phase string) (ctrl.Result, bool, error) {
	logger := log.FromContext(ctx)

	hooks := hookList(tu, phase)
	idx := hookIndex(tu, phase)

	if idx >= len(hooks) {
		return ctrl.Result{}, true, nil
	}

	job, err := r.findActiveHookJob(ctx, tu, phase)
	if err != nil {
		logger.Error(err, "Failed to look up active hook job", "hookPhase", phase)
		return ctrl.Result{RequeueAfter: time.Minute}, false, nil
	}

	if job != nil {
		return r.handleHookJobStatus(ctx, tu, job, phase, len(hooks))
	}

	return r.startHookJob(ctx, tu, hooks[idx], phase, idx, len(hooks))
}

func (r *Reconciler) liveReader() client.Reader {
	if r.APIReader != nil {
		return r.APIReader
	}
	return r.Client
}

// listHookJobs returns the hook Jobs of this CR. It reads past the cache: the
// hook indexes restart at 0 on a reset, so a Job the cache does not show yet
// would survive the reset, and one it still shows would count for the new run.
func (r *Reconciler) listHookJobs(ctx context.Context, tu *tupprv1alpha1.TalosUpgrade) ([]batchv1.Job, error) {
	jobList := &batchv1.JobList{}
	if err := r.liveReader().List(ctx, jobList,
		client.InNamespace(r.ControllerNamespace),
		client.MatchingLabels{appLabelKey: hookJobAppName},
	); err != nil {
		return nil, fmt.Errorf("list hook jobs for %s: %w", tu.Name, err)
	}
	return slices.DeleteFunc(jobList.Items, func(job batchv1.Job) bool {
		return !metav1.IsControlledBy(&job, tu)
	}), nil
}

// findActiveHookJob returns the in-flight hook Job (at most one — they run
// sequentially) for this CR + phase + current index.
func (r *Reconciler) findActiveHookJob(ctx context.Context, tu *tupprv1alpha1.TalosUpgrade, phase string) (*batchv1.Job, error) {
	hookJobs, err := r.listHookJobs(ctx, tu)
	if err != nil {
		return nil, err
	}

	idx := fmt.Sprintf("%d", hookIndex(tu, phase))
	for i := range hookJobs {
		job := &hookJobs[i]
		if job.Labels[hookPhaseLabel] == phase && job.Labels[hookIndexLabel] == idx && !r.hookJobStuck(job) {
			return job, nil
		}
	}
	return nil, nil
}

// hookJobStuck reports whether a deleted hook Job is still there after
// hookJobStopTimeout. A reset goes ahead without it, so it must not count for
// the new run.
func (r *Reconciler) hookJobStuck(job *batchv1.Job) bool {
	return job.DeletionTimestamp != nil && r.Now.Now().Sub(job.DeletionTimestamp.Time) >= hookJobStopTimeout
}

// waitForHookJobsGone deletes the hook Jobs of a run that is being reset and
// reports wait=true until they are gone, pods included, so that they do not
// race the new run's hooks. It writes no status: every status patch records
// the current generation as observed, which would swallow a pending spec reset.
func (r *Reconciler) waitForHookJobsGone(ctx context.Context, tu *tupprv1alpha1.TalosUpgrade) (bool, error) {
	logger := log.FromContext(ctx)

	hookJobs, err := r.listHookJobs(ctx, tu)
	if err != nil {
		return true, err
	}
	wait := false
	for i := range hookJobs {
		job := &hookJobs[i]
		if r.hookJobStuck(job) {
			logger.Info("Hook job of the previous run does not stop, resetting without it", "job", job.Name)
			continue
		}
		wait = true
		if job.DeletionTimestamp != nil {
			continue
		}
		if err := jobs.DeleteJob(ctx, r.Client, job); err != nil {
			return true, fmt.Errorf("delete hook job %s: %w", job.Name, err)
		}
		logger.Info("Deleted hook job of the previous run, waiting for it to stop", "job", job.Name)
	}
	return wait, nil
}

func (r *Reconciler) startHookJob(ctx context.Context, tu *tupprv1alpha1.TalosUpgrade, hook tupprv1alpha1.HookSpec, phase string, idx, total int) (ctrl.Result, bool, error) {
	logger := log.FromContext(ctx)

	// The deletion of the previous hook's Job, or a reset, can wake the
	// controller before the cache has the matching status. Starting from the
	// old status would run a hook again.
	live := &tupprv1alpha1.TalosUpgrade{}
	if err := r.liveReader().Get(ctx, client.ObjectKeyFromObject(tu), live); err != nil {
		return ctrl.Result{}, false, fmt.Errorf("read %s before starting a hook: %w", tu.Name, err)
	}
	if live.Status.Phase != tu.Status.Phase || hookIndex(live, phase) != idx {
		logger.V(1).Info("Cached hook progress is stale, retrying", "hookPhase", phase, "cachedIndex", idx)
		return ctrl.Result{RequeueAfter: time.Second}, false, nil
	}

	job := r.buildHookJob(tu, hook, phase, idx)
	if err := controllerutil.SetControllerReference(tu, job, r.Scheme); err != nil {
		return ctrl.Result{}, false, fmt.Errorf("set controller ref on hook job: %w", err)
	}
	if err := r.Create(ctx, job); err != nil {
		return ctrl.Result{}, false, fmt.Errorf("create hook job %s: %w", job.Name, err)
	}
	logger.Info("Started hook job", "hookPhase", phase, "hook", hook.Name, "index", idx, "job", job.Name)

	parentPhase := tupprv1alpha1.JobPhasePreHook
	if phase == hookPhasePost {
		parentPhase = tupprv1alpha1.JobPhasePostHook
	}
	if err := r.setPhase(ctx, tu, parentPhase, fmt.Sprintf("Running %s-hook %q (%d/%d)", phase, hook.Name, idx+1, total)); err != nil {
		logger.Error(err, "Failed to update phase for hook start")
	}
	return ctrl.Result{RequeueAfter: 10 * time.Second}, false, nil
}

func (r *Reconciler) handleHookJobStatus(ctx context.Context, tu *tupprv1alpha1.TalosUpgrade, job *batchv1.Job, phase string, total int) (ctrl.Result, bool, error) {
	logger := log.FromContext(ctx)

	if !jobs.IsTerminal(job) {
		return ctrl.Result{RequeueAfter: 10 * time.Second}, false, nil
	}

	idx := hookIndex(tu, phase)
	hookName := job.Labels[hookNameLabel]

	if jobs.IsSucceeded(job) {
		logger.Info("Hook job succeeded", "hookPhase", phase, "hook", hookName, "index", idx, "job", job.Name)
		r.MetricsReporter.RecordHookExecution(tu.Name, phase, hookName, "success")
		if err := r.advanceHookIndex(ctx, tu, phase, idx+1); err != nil {
			return ctrl.Result{}, false, err
		}
	} else {
		if phase == hookPhasePre {
			logger.Error(errors.New("hook job failed"), "Hook job failed", "hookPhase", phase, "hook", hookName, "index", idx, "job", job.Name)
		} else {
			logger.Info("Hook job failed", "hookPhase", phase, "hook", hookName, "index", idx, "job", job.Name)
		}
		r.MetricsReporter.RecordHookExecution(tu.Name, phase, hookName, "failure")
		if phase == hookPhasePre {
			// Skip remaining pre-hooks; processHookPhase will report done so the
			// caller can run post-hooks (cleanup) and reach Failed.
			if err := r.failPreHook(ctx, tu, total); err != nil {
				return ctrl.Result{}, false, err
			}
		} else {
			// Post-hook failures don't change the run's outcome.
			if err := r.advanceHookIndex(ctx, tu, phase, idx+1); err != nil {
				return ctrl.Result{}, false, err
			}
		}
	}

	if err := jobs.DeleteJob(ctx, r.Client, job); err != nil {
		logger.Error(err, "Failed to clean up hook job (continuing)", "job", job.Name)
	}
	return ctrl.Result{RequeueAfter: time.Second}, false, nil
}

func (r *Reconciler) advanceHookIndex(ctx context.Context, tu *tupprv1alpha1.TalosUpgrade, phase string, next int) error {
	updates := map[string]any{}
	if phase == hookPhasePre {
		updates[statusPreHookIndex] = next
		tu.Status.PreHookIndex = next
	} else {
		updates[statusPostHookIndex] = next
		tu.Status.PostHookIndex = next
	}
	return r.updateStatus(ctx, tu, updates)
}

func (r *Reconciler) failPreHook(ctx context.Context, tu *tupprv1alpha1.TalosUpgrade, total int) error {
	updates := map[string]any{
		statusPreHookFailed: true,
		statusPreHookIndex:  total,
	}
	tu.Status.PreHookFailed = true
	tu.Status.PreHookIndex = total
	return r.updateStatus(ctx, tu, updates)
}

func (r *Reconciler) buildHookJob(tu *tupprv1alpha1.TalosUpgrade, hook tupprv1alpha1.HookSpec, phase string, idx int) *batchv1.Job {
	jobName := nodeutil.GenerateSafeJobName(fmt.Sprintf("%s-%s-hook", tu.Name, phase), hook.Name)

	labels := map[string]string{
		appLabelKey:         hookJobAppName,
		appInstanceLabelKey: tu.Name,
		appPartOfLabelKey:   appPartOfTuppr,
		hookPhaseLabel:      phase,
		hookNameLabel:       hook.Name,
		hookIndexLabel:      fmt.Sprintf("%d", idx),
	}

	activeDeadline := hookJobActiveDeadline
	if hook.ActiveDeadlineSeconds != nil {
		activeDeadline = *hook.ActiveDeadlineSeconds
	}
	backoff := hookJobBackoffLimit
	if hook.BackoffLimit != nil {
		backoff = *hook.BackoffLimit
	}

	pod := jobs.BuildHookPodSpec(jobs.HookPodSpecOptions{
		ContainerName:      "hook",
		Image:              hook.Image,
		PullPolicy:         hook.ImagePullPolicy,
		Command:            hook.Command,
		Args:               hook.Args,
		Env:                hook.Env,
		EnvFrom:            hook.EnvFrom,
		VolumeMounts:       hook.VolumeMounts,
		Volumes:            hook.Volumes,
		ServiceAccountName: hook.ServiceAccountName,
	})
	pod.TerminationGracePeriodSeconds = ptr.To(hookJobGracePeriodSeconds)

	return &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      jobName,
			Namespace: r.ControllerNamespace,
			Labels:    labels,
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:            ptr.To(backoff),
			Completions:             ptr.To(int32(1)),
			Parallelism:             ptr.To(int32(1)),
			ActiveDeadlineSeconds:   ptr.To(activeDeadline),
			TTLSecondsAfterFinished: ptr.To(hookJobTTLAfterFinished),
			PodReplacementPolicy:    ptr.To(batchv1.Failed),
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: labels},
				Spec:       pod,
			},
		},
	}
}

func resetRunProgress(status *tupprv1alpha1.TalosUpgradeStatus) {
	status.PreHookIndex = 0
	status.PostHookIndex = 0
	status.PreHookFailed = false
	status.PrePulledNodes = nil
	status.PrePullFailure = nil
}

// hasRunProgress reports whether any field that a reset clears is set.
func hasRunProgress(status *tupprv1alpha1.TalosUpgradeStatus) bool {
	return len(status.CompletedNodes) > 0 || len(status.FailedNodes) > 0 || len(status.RebootingNodes) > 0 ||
		status.PreHookIndex > 0 || status.PostHookIndex > 0 || status.PreHookFailed ||
		len(status.PrePulledNodes) > 0 || status.PrePullFailure != nil || status.CompletionCycles > 0
}

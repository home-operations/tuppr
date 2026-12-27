package jobs

import (
	"context"
	"fmt"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/home-operations/tuppr/internal/constants"
)

// StopTimeout bounds how long tuppr waits for a deleted Job to go. A pod on a
// node that has gone down can stay Terminating until the node returns.
const StopTimeout = 2 * time.Minute

var (
	resourceCPU10m      = resource.MustParse("10m")
	resourceMemory64Mi  = resource.MustParse("64Mi")
	resourceMemory512Mi = resource.MustParse("512Mi")
)

// PodSpecOptions configures the shared talosctl pod spec.
type PodSpecOptions struct {
	ContainerName     string
	Image             string
	PullPolicy        corev1.PullPolicy
	Args              []string
	TalosConfigSecret string
	GracePeriod       int64
	Affinity          *corev1.Affinity
	HostAliases       []corev1.HostAlias
	PriorityClassName string
}

// BuildTalosctlPodSpec returns the shared pod spec used by both upgrade controllers.
func BuildTalosctlPodSpec(opts PodSpecOptions) corev1.PodSpec {
	priorityClassName := opts.PriorityClassName
	if priorityClassName == "" {
		priorityClassName = "system-node-critical"
	}

	spec := corev1.PodSpec{
		RestartPolicy:                 corev1.RestartPolicyNever,
		TerminationGracePeriodSeconds: ptr.To(opts.GracePeriod),
		PriorityClassName:             priorityClassName,
		SecurityContext: &corev1.PodSecurityContext{
			RunAsNonRoot: ptr.To(true),
			RunAsUser:    ptr.To(int64(65532)),
			RunAsGroup:   ptr.To(int64(65532)),
			FSGroup:      ptr.To(int64(65532)),
			SeccompProfile: &corev1.SeccompProfile{
				Type: corev1.SeccompProfileTypeRuntimeDefault,
			},
		},
		Tolerations: []corev1.Toleration{
			{
				Operator: corev1.TolerationOpExists,
			},
		},
		Containers: []corev1.Container{{
			Name:            opts.ContainerName,
			Image:           opts.Image,
			ImagePullPolicy: opts.PullPolicy,
			Args:            opts.Args,
			Env: []corev1.EnvVar{{
				Name:  "TALOSCONFIG",
				Value: "/var/run/secrets/talos.dev/talosconfig",
			}},
			SecurityContext: &corev1.SecurityContext{
				AllowPrivilegeEscalation: ptr.To(false),
				ReadOnlyRootFilesystem:   ptr.To(true),
				Capabilities: &corev1.Capabilities{
					Drop: []corev1.Capability{"ALL"},
				},
			},
			Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceCPU:    resourceCPU10m,
					corev1.ResourceMemory: resourceMemory64Mi,
				},
				Limits: corev1.ResourceList{
					corev1.ResourceMemory: resourceMemory512Mi,
				},
			},
			VolumeMounts: []corev1.VolumeMount{{
				Name:      constants.TalosSecretName,
				MountPath: "/var/run/secrets/talos.dev",
				ReadOnly:  true,
			}},
		}},
		Volumes: []corev1.Volume{{
			Name: constants.TalosSecretName,
			VolumeSource: corev1.VolumeSource{
				Secret: &corev1.SecretVolumeSource{
					SecretName:  opts.TalosConfigSecret,
					DefaultMode: ptr.To(int32(0o420)),
				},
			},
		}},
	}

	if opts.Affinity != nil {
		spec.Affinity = opts.Affinity
	}

	if len(opts.HostAliases) > 0 {
		spec.HostAliases = opts.HostAliases
	}

	return spec
}

// HookPodSpecOptions configures a hook Job pod.
type HookPodSpecOptions struct {
	ContainerName      string
	Image              string
	PullPolicy         corev1.PullPolicy
	Command            []string
	Args               []string
	Env                []corev1.EnvVar
	EnvFrom            []corev1.EnvFromSource
	VolumeMounts       []corev1.VolumeMount
	Volumes            []corev1.Volume
	ServiceAccountName string
}

func BuildHookPodSpec(opts HookPodSpecOptions) corev1.PodSpec {
	pullPolicy := opts.PullPolicy
	if pullPolicy == "" {
		pullPolicy = corev1.PullIfNotPresent
	}

	spec := corev1.PodSpec{
		RestartPolicy:      corev1.RestartPolicyNever,
		ServiceAccountName: opts.ServiceAccountName,
		SecurityContext: &corev1.PodSecurityContext{
			RunAsNonRoot: ptr.To(true),
			RunAsUser:    ptr.To(int64(65532)),
			RunAsGroup:   ptr.To(int64(65532)),
			FSGroup:      ptr.To(int64(65532)),
			SeccompProfile: &corev1.SeccompProfile{
				Type: corev1.SeccompProfileTypeRuntimeDefault,
			},
		},
		Tolerations: []corev1.Toleration{{Operator: corev1.TolerationOpExists}},
		Containers: []corev1.Container{{
			Name:            opts.ContainerName,
			Image:           opts.Image,
			ImagePullPolicy: pullPolicy,
			Command:         opts.Command,
			Args:            opts.Args,
			Env:             opts.Env,
			EnvFrom:         opts.EnvFrom,
			VolumeMounts:    opts.VolumeMounts,
			SecurityContext: &corev1.SecurityContext{
				AllowPrivilegeEscalation: ptr.To(false),
				ReadOnlyRootFilesystem:   ptr.To(true),
				Capabilities: &corev1.Capabilities{
					Drop: []corev1.Capability{"ALL"},
				},
			},
			Resources: corev1.ResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceCPU:    resourceCPU10m,
					corev1.ResourceMemory: resourceMemory64Mi,
				},
				Limits: corev1.ResourceList{
					corev1.ResourceMemory: resourceMemory512Mi,
				},
			},
		}},
		Volumes: opts.Volumes,
	}
	return spec
}

// ListJobsByLabel lists all Jobs in namespace matching the given app.kubernetes.io/name label.
func ListJobsByLabel(ctx context.Context, c client.Client, namespace, appName string) ([]batchv1.Job, error) {
	jobList := &batchv1.JobList{}
	if err := c.List(ctx, jobList,
		client.InNamespace(namespace),
		client.MatchingLabels{
			"app.kubernetes.io/name": appName,
		}); err != nil {
		return nil, fmt.Errorf("list jobs with app.kubernetes.io/name=%s in %s: %w", appName, namespace, err)
	}
	return jobList.Items, nil
}

// FindActiveJobByLabel returns the Job matching appName in namespace, nil if none, or an error if more than one.
func FindActiveJobByLabel(ctx context.Context, c client.Client, namespace, appName string) (*batchv1.Job, error) {
	jobs, err := ListJobsByLabel(ctx, c, namespace, appName)
	if err != nil {
		return nil, err
	}
	if len(jobs) == 0 {
		return nil, nil
	}
	if len(jobs) > 1 {
		names := make([]string, 0, len(jobs))
		for i := range jobs {
			names = append(names, jobs[i].Name)
		}
		return nil, fmt.Errorf("multiple jobs match app.kubernetes.io/name=%s in %s: %v", appName, namespace, names)
	}
	return &jobs[0], nil
}

// DeleteJob deletes a Job with foreground propagation. A Job already gone
// (TTL or garbage collection) is not an error.
func DeleteJob(ctx context.Context, c client.Client, job *batchv1.Job) error {
	return client.IgnoreNotFound(c.Delete(ctx, job, &client.DeleteOptions{
		PropagationPolicy: ptr.To(metav1.DeletePropagationForeground),
	}))
}

// IsSucceeded returns true once at least one pod of the Job has succeeded.
func IsSucceeded(job *batchv1.Job) bool {
	return job.Status.Succeeded > 0
}

// IsFailed returns true once the Job controller has marked the Job Failed
// (backoffLimit exhausted, activeDeadlineSeconds hit, or podFailurePolicy).
// Comparing Status.Failed against BackoffLimit locally is wrong: backoffLimit=0
// satisfies Failed >= limit before the pod has run, and Kubernetes only fails a
// Job when Failed exceeds (not reaches) the limit.
func IsFailed(job *batchv1.Job) bool {
	for _, c := range job.Status.Conditions {
		if c.Type == batchv1.JobFailed && c.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

// IsTerminal returns true when the Job has finished, successfully or not.
func IsTerminal(job *batchv1.Job) bool {
	return IsSucceeded(job) || IsFailed(job)
}

// IsStuck returns true when a deleted Job is still there after StopTimeout.
func IsStuck(job *batchv1.Job, now time.Time) bool {
	return job.DeletionTimestamp != nil && now.Sub(job.DeletionTimestamp.Time) >= StopTimeout
}

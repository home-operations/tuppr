package jobs

import (
	"fmt"
	"maps"

	batchv1 "k8s.io/api/batch/v1"
	"k8s.io/apimachinery/pkg/labels"
)

const (
	AppLabelKey         = "app.kubernetes.io/name"
	AppInstanceLabelKey = "app.kubernetes.io/instance"
	AppPartOfLabelKey   = "app.kubernetes.io/part-of"
	AppPartOfTuppr      = "tuppr"
	TargetNodeLabelKey  = "tuppr.home-operations.com/target-node"
)

// reservedPodLabelKeys are the labels that tuppr and the Kubernetes Job
// controller set on a Job pod. The API server rejects a Job whose pod template
// sets one of the Job controller's labels to a different value.
var reservedPodLabelKeys = []string{
	AppLabelKey,
	AppInstanceLabelKey,
	AppPartOfLabelKey,
	TargetNodeLabelKey,
	batchv1.JobNameLabel,
	batchv1.ControllerUidLabel,
	"job-name",
	"controller-uid",
}

// ParsePodLabels parses key=value pairs separated by commas into extra labels
// for Job pods, and rejects a reserved key.
func ParsePodLabels(s string) (map[string]string, error) {
	parsed, err := labels.ConvertSelectorToLabelsMap(s)
	if err != nil {
		return nil, fmt.Errorf("jobs: parse pod labels: %w", err)
	}
	for _, key := range reservedPodLabelKeys {
		if _, ok := parsed[key]; ok {
			return nil, fmt.Errorf("jobs: pod label %q is reserved", key)
		}
	}
	return parsed, nil
}

// PodLabels merges extra into a copy of the operator's own labels. The
// operator's labels win on a key collision.
func PodLabels(operator, extra map[string]string) map[string]string {
	merged := make(map[string]string, len(operator)+len(extra))
	maps.Copy(merged, extra)
	maps.Copy(merged, operator)
	return merged
}

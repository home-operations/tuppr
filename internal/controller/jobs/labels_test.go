package jobs

import (
	"maps"
	"testing"
)

const (
	testAppName       = "talos-upgrade"
	testExtraLabelKey = "egress.example.com/talos-api"
	testExtraLabelVal = "allow"
)

func TestParsePodLabels(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    map[string]string
		wantErr bool
	}{
		{name: "empty", input: "", want: map[string]string{}},
		{name: "one label", input: testExtraLabelKey + "=" + testExtraLabelVal, want: map[string]string{testExtraLabelKey: testExtraLabelVal}},
		{name: "two labels", input: "a=b,c=d", want: map[string]string{"a": "b", "c": "d"}},
		{name: "empty value", input: "a=", want: map[string]string{"a": ""}},
		{name: "no separator", input: "a", wantErr: true},
		{name: "trailing comma", input: "a=b,", wantErr: true},
		{name: "invalid key", input: "bad key=b", wantErr: true},
		{name: "invalid value", input: "a=bad value", wantErr: true},
		{name: "tuppr app label", input: AppLabelKey + "=other", wantErr: true},
		{name: "tuppr instance label", input: AppInstanceLabelKey + "=other", wantErr: true},
		{name: "tuppr part-of label", input: AppPartOfLabelKey + "=other", wantErr: true},
		{name: "tuppr target-node label", input: TargetNodeLabelKey + "=other", wantErr: true},
		{name: "job name label", input: "batch.kubernetes.io/job-name=other", wantErr: true},
		{name: "job controller uid label", input: "batch.kubernetes.io/controller-uid=other", wantErr: true},
		{name: "legacy job name label", input: "job-name=other", wantErr: true},
		{name: "legacy job controller uid label", input: "a=b,controller-uid=other", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePodLabels(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParsePodLabels(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if !tt.wantErr && !maps.Equal(got, tt.want) {
				t.Errorf("ParsePodLabels(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestPodLabels(t *testing.T) {
	operator := map[string]string{AppLabelKey: testAppName, AppPartOfLabelKey: AppPartOfTuppr}

	tests := []struct {
		name  string
		extra map[string]string
		want  map[string]string
	}{
		{
			name: "no extra labels",
			want: map[string]string{AppLabelKey: testAppName, AppPartOfLabelKey: AppPartOfTuppr},
		},
		{
			name:  "extra labels are added",
			extra: map[string]string{testExtraLabelKey: testExtraLabelVal},
			want: map[string]string{
				AppLabelKey:       testAppName,
				AppPartOfLabelKey: AppPartOfTuppr,
				testExtraLabelKey: testExtraLabelVal,
			},
		},
		{
			name:  "operator labels win on collision",
			extra: map[string]string{AppLabelKey: "other", testExtraLabelKey: testExtraLabelVal},
			want: map[string]string{
				AppLabelKey:       testAppName,
				AppPartOfLabelKey: AppPartOfTuppr,
				testExtraLabelKey: testExtraLabelVal,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PodLabels(operator, tt.extra)
			if !maps.Equal(got, tt.want) {
				t.Errorf("PodLabels() = %v, want %v", got, tt.want)
			}
			if len(operator) != 2 {
				t.Errorf("PodLabels() mutated the operator labels: %v", operator)
			}
		})
	}
}

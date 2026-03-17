package gpuaware

import (
	"context"
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	framework "k8s.io/kube-scheduler/framework"
)

func TestNormalizeScorePackPrefersLowerLeftoverGPU(t *testing.T) {
	plugin := &Plugin{args: Args{ScoringStrategy: ScoringStrategyPack}}
	pod := makePodWithGPU("gpu-pod", 1)

	scores := scoreNodes(t, plugin, pod, []framework.NodeInfo{
		makeNodeInfoWithGPU(4, makePodWithGPU("reserved-1", 1)), // avail=3, leftover=2
		makeNodeInfoWithGPU(4), // avail=4, leftover=3
		makeNodeInfoWithGPU(2, makePodWithGPU("reserved-1b", 1)), // avail=1, leftover=0
	})

	if st := plugin.NormalizeScore(context.Background(), nil, pod, scores); st.Code() != framework.Success {
		t.Fatalf("NormalizeScore() status = %v, want Success", st.Code())
	}

	if !(scores[2].Score > scores[0].Score && scores[0].Score > scores[1].Score) {
		t.Fatalf("pack ranking wrong, got scores=%v", scores)
	}
}

func TestNormalizeScoreSpreadPrefersHigherLeftoverGPU(t *testing.T) {
	plugin := &Plugin{args: Args{ScoringStrategy: ScoringStrategySpread}}
	pod := makePodWithGPU("gpu-pod", 1)

	scores := scoreNodes(t, plugin, pod, []framework.NodeInfo{
		makeNodeInfoWithGPU(4, makePodWithGPU("reserved-1", 1)), // leftover=2
		makeNodeInfoWithGPU(4), // leftover=3
		makeNodeInfoWithGPU(2, makePodWithGPU("reserved-1b", 1)), // leftover=0
	})

	if st := plugin.NormalizeScore(context.Background(), nil, pod, scores); st.Code() != framework.Success {
		t.Fatalf("NormalizeScore() status = %v, want Success", st.Code())
	}

	if !(scores[1].Score > scores[0].Score && scores[0].Score > scores[2].Score) {
		t.Fatalf("spread ranking wrong, got scores=%v", scores)
	}
}

func TestNormalizeScoreEqualRawScores(t *testing.T) {
	plugin := &Plugin{args: Args{ScoringStrategy: ScoringStrategyPack}}
	scores := framework.NodeScoreList{
		{Name: "n1", Score: 2},
		{Name: "n2", Score: 2},
	}

	if st := plugin.NormalizeScore(context.Background(), nil, nil, scores); st.Code() != framework.Success {
		t.Fatalf("NormalizeScore() status = %v, want Success", st.Code())
	}
	for i := range scores {
		if scores[i].Score != framework.MaxNodeScore {
			t.Fatalf("equal raw should normalize to max score, got=%d", scores[i].Score)
		}
	}
}

func TestNewParsesArgs(t *testing.T) {
	obj := &runtime.Unknown{
		Raw: []byte(`{"scoringStrategy":"spread"}`),
	}
	pl, err := New(context.Background(), obj, nil)
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}
	got := pl.(*Plugin).args.ScoringStrategy
	if got != ScoringStrategySpread {
		t.Fatalf("parsed scoring strategy = %q, want %q", got, ScoringStrategySpread)
	}
}

func TestNewDefaultsToPackWhenStrategyOmitted(t *testing.T) {
	pl, err := New(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}
	if got, want := pl.(*Plugin).args.ScoringStrategy, ScoringStrategyPack; got != want {
		t.Fatalf("default scoring strategy = %q, want %q", got, want)
	}
}

func TestNewNormalizesStrategyValue(t *testing.T) {
	obj := &runtime.Unknown{
		Raw: []byte(`{"scoringStrategy":"  SpReAd  "}`),
	}
	pl, err := New(context.Background(), obj, nil)
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}
	if got, want := pl.(*Plugin).args.ScoringStrategy, ScoringStrategySpread; got != want {
		t.Fatalf("normalized scoring strategy = %q, want %q", got, want)
	}
}

func TestNewRejectsInvalidArgs(t *testing.T) {
	obj := &runtime.Unknown{
		Raw: []byte(`{"scoringStrategy":"invalid"}`),
	}
	if _, err := New(context.Background(), obj, nil); err == nil {
		t.Fatal("expected error for invalid scoringStrategy, got nil")
	}
}

func TestScoreReturnsNeutralForNonGPUPod(t *testing.T) {
	plugin := &Plugin{args: defaultArgs()}
	pod := &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "cpu-only", Namespace: "default"},
		Spec: v1.PodSpec{
			Containers: []v1.Container{
				{Name: "worker"},
			},
		},
	}

	score, st := plugin.Score(context.Background(), nil, pod, makeNodeInfoWithGPU(4))
	if st.Code() != framework.Success {
		t.Fatalf("Score() status = %v, want Success", st.Code())
	}
	if score != framework.MaxNodeScore {
		t.Fatalf("Score() for non-GPU pod = %d, want %d", score, framework.MaxNodeScore)
	}
}

func TestScoreReturnsRawLeftoverGPU(t *testing.T) {
	plugin := &Plugin{args: defaultArgs()}
	pod := makePodWithGPU("needs-two", 2)
	nodeInfo := makeNodeInfoWithGPU(6,
		makePodWithGPU("reserved-a", 1),
		makePodWithGPU("reserved-b", 1),
	)

	score, st := plugin.Score(context.Background(), nil, pod, nodeInfo)
	if st.Code() != framework.Success {
		t.Fatalf("Score() status = %v, want Success", st.Code())
	}
	if got, want := score, int64(2); got != want {
		t.Fatalf("Score() raw leftover = %d, want %d", got, want)
	}
}

func TestScoreReturnsMinWhenInsufficientGPU(t *testing.T) {
	plugin := &Plugin{args: defaultArgs()}
	pod := makePodWithGPU("needs-three", 3)
	nodeInfo := makeNodeInfoWithGPU(4, makePodWithGPU("reserved-two", 2))

	score, st := plugin.Score(context.Background(), nil, pod, nodeInfo)
	if st.Code() != framework.Success {
		t.Fatalf("Score() status = %v, want Success", st.Code())
	}
	if got, want := score, int64(framework.MinNodeScore); got != want {
		t.Fatalf("Score() = %d, want %d when insufficient GPU", got, want)
	}
}

func TestScoreReturnsMinWhenNodeInfoMissing(t *testing.T) {
	plugin := &Plugin{args: defaultArgs()}
	pod := makePodWithGPU("gpu-pod", 1)

	score, st := plugin.Score(context.Background(), nil, pod, nil)
	if st.Code() != framework.Success {
		t.Fatalf("Score() status = %v, want Success", st.Code())
	}
	if got, want := score, int64(framework.MinNodeScore); got != want {
		t.Fatalf("Score() = %d, want %d when node info missing", got, want)
	}
}

func TestScoreExtensionsReturnsPlugin(t *testing.T) {
	plugin := &Plugin{args: defaultArgs()}
	if got := plugin.ScoreExtensions(); got != plugin {
		t.Fatalf("ScoreExtensions() did not return plugin instance")
	}
}

func TestNormalizeScoreHandlesEmptyList(t *testing.T) {
	plugin := &Plugin{args: defaultArgs()}
	var scores framework.NodeScoreList

	if st := plugin.NormalizeScore(context.Background(), nil, nil, scores); st.Code() != framework.Success {
		t.Fatalf("NormalizeScore() status = %v, want Success", st.Code())
	}
}

func TestNormalizeScoreUsesExpectedScaleForPackAndSpread(t *testing.T) {
	tests := []struct {
		name     string
		strategy string
		want     []int64
	}{
		{
			name:     "pack",
			strategy: ScoringStrategyPack,
			want:     []int64{framework.MaxNodeScore, framework.MaxNodeScore / 2, framework.MinNodeScore},
		},
		{
			name:     "spread",
			strategy: ScoringStrategySpread,
			want:     []int64{framework.MinNodeScore, framework.MaxNodeScore / 2, framework.MaxNodeScore},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			plugin := &Plugin{args: Args{ScoringStrategy: tc.strategy}}
			scores := framework.NodeScoreList{
				{Name: "n1", Score: 0},
				{Name: "n2", Score: 2},
				{Name: "n3", Score: 4},
			}

			if st := plugin.NormalizeScore(context.Background(), nil, nil, scores); st.Code() != framework.Success {
				t.Fatalf("NormalizeScore() status = %v, want Success", st.Code())
			}

			for i := range scores {
				if got := scores[i].Score; got != tc.want[i] {
					t.Fatalf("NormalizeScore() score[%d]=%d, want %d, scores=%v", i, got, tc.want[i], scores)
				}
			}
		})
	}
}

func scoreNodes(t *testing.T, plugin *Plugin, pod *v1.Pod, nodes []framework.NodeInfo) framework.NodeScoreList {
	t.Helper()

	out := make(framework.NodeScoreList, 0, len(nodes))
	for idx := range nodes {
		nodeName := nodes[idx].Node().Name
		score, st := plugin.Score(context.Background(), nil, pod, nodes[idx])
		if st.Code() != framework.Success {
			t.Fatalf("Score() for node %q returned %v", nodeName, st.Code())
		}
		out = append(out, framework.NodeScore{
			Name:  nodeName,
			Score: score,
		})
	}
	return out
}

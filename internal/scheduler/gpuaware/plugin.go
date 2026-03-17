package gpuaware

import (
	"context"

	orionmetrics "github.com/vincentchancc/orion/internal/metrics"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/klog/v2"
	framework "k8s.io/kube-scheduler/framework"
)

const Name = "OrionGPUAware"
const GPUResourceName = v1.ResourceName("nvidia.com/gpu")

// Plugin is the initial Orion scheduler plugin scaffold.
// Filter/Score logic is added in later roadmap steps.
type Plugin struct {
	handle framework.Handle
	args   Args
}

var _ framework.Plugin = &Plugin{}
var _ framework.FilterPlugin = &Plugin{}
var _ framework.ScorePlugin = &Plugin{}

func New(_ context.Context, cfg runtime.Object, handle framework.Handle) (framework.Plugin, error) {
	args, err := parseArgs(cfg)
	if err != nil {
		return nil, err
	}
	orionmetrics.Register()

	klog.InfoS("Initialized Orion GPU-aware scheduler plugin", "plugin", Name, "scoringStrategy", args.ScoringStrategy)

	return &Plugin{
		handle: handle,
		args:   args,
	}, nil
}

func (p *Plugin) Name() string {
	return Name
}

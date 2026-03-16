package gpuaware

import (
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"
	schedruntime "k8s.io/kubernetes/pkg/scheduler/framework/runtime"
)

const (
	ScoringStrategyPack   = "pack"
	ScoringStrategySpread = "spread"
)

// Args configures OrionGPUAware plugin behavior from scheduler pluginConfig.
type Args struct {
	// ScoringStrategy controls score normalization behavior.
	// Supported values: "pack", "spread".
	ScoringStrategy string `json:"scoringStrategy,omitempty"`
}

func defaultArgs() Args {
	return Args{
		ScoringStrategy: ScoringStrategyPack,
	}
}

func parseArgs(obj runtime.Object) (Args, error) {
	args := defaultArgs()

	switch v := obj.(type) {
	case nil:
		return args, nil
	case *runtime.Unknown:
		if err := schedruntime.DecodeInto(v, &args); err != nil {
			return Args{}, fmt.Errorf("decode args: %w", err)
		}
	default:
		return Args{}, fmt.Errorf("unsupported args type %T", obj)
	}

	if err := args.validateAndNormalize(); err != nil {
		return Args{}, err
	}
	return args, nil
}

func (a *Args) validateAndNormalize() error {
	if a.ScoringStrategy == "" {
		a.ScoringStrategy = ScoringStrategyPack
		return nil
	}

	s := strings.ToLower(strings.TrimSpace(a.ScoringStrategy))
	switch s {
	case ScoringStrategyPack, ScoringStrategySpread:
		a.ScoringStrategy = s
		return nil
	default:
		return fmt.Errorf("invalid scoringStrategy %q: expected %q or %q", a.ScoringStrategy, ScoringStrategyPack, ScoringStrategySpread)
	}
}

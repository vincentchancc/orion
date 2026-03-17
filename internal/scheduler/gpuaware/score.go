package gpuaware

import (
	"context"

	orionmetrics "github.com/vincentchancc/orion/internal/metrics"
	v1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
	framework "k8s.io/kube-scheduler/framework"
)

// Score returns a raw leftover-GPU value after scheduling the pod on the node.
// NormalizeScore later maps these raw values into Kubernetes' expected score range.
func (p *Plugin) Score(_ context.Context, _ framework.CycleState, pod *v1.Pod, nodeInfo framework.NodeInfo) (int64, *framework.Status) {
	podNamespace := "<unknown>"
	podName := "<unknown>"
	if pod != nil {
		podNamespace = pod.Namespace
		podName = pod.Name
	}

	if nodeInfo == nil || nodeInfo.Node() == nil {
		orionmetrics.IncScoreEvaluation("missing_node_info")
		klog.ErrorS(nil, "OrionGPUAware score missing node info", "plugin", Name, "podNamespace", podNamespace, "podName", podName)
		return framework.MinNodeScore, framework.NewStatus(framework.Success)
	}
	nodeName := nodeInfo.Node().Name

	requestedGPU := podGPURequest(pod)
	if requestedGPU == 0 {
		// Keep non-GPU pods neutral for this plugin.
		orionmetrics.IncScoreEvaluation("skipped_non_gpu")
		klog.V(5).InfoS("OrionGPUAware score skipped non-GPU pod", "plugin", Name, "podNamespace", podNamespace, "podName", podName, "node", nodeName)
		return framework.MaxNodeScore, framework.NewStatus(framework.Success)
	}

	allocatableGPU := nodeAllocatableGPU(nodeInfo)
	reservedOnNodeGPU := nodeRequestedGPU(nodeInfo)
	availableGPU := allocatableGPU - reservedOnNodeGPU
	if availableGPU < 0 {
		availableGPU = 0
	}

	if requestedGPU > availableGPU {
		// Filter should reject this already, but keep score defensive.
		orionmetrics.IncScoreEvaluation("insufficient_gpu")
		klog.InfoS(
			"OrionGPUAware score returned minimum due insufficient GPU",
			"plugin", Name,
			"podNamespace", podNamespace,
			"podName", podName,
			"node", nodeName,
			"requestedGPU", requestedGPU,
			"availableGPU", availableGPU,
			"allocatableGPU", allocatableGPU,
			"requestedOnNodeGPU", reservedOnNodeGPU,
		)
		return framework.MinNodeScore, framework.NewStatus(framework.Success)
	}

	leftoverGPU := availableGPU - requestedGPU
	orionmetrics.IncScoreEvaluation("scored")
	klog.V(4).InfoS(
		"OrionGPUAware scored pod on node",
		"plugin", Name,
		"podNamespace", podNamespace,
		"podName", podName,
		"node", nodeName,
		"requestedGPU", requestedGPU,
		"availableGPU", availableGPU,
		"leftoverGPU", leftoverGPU,
	)
	return leftoverGPU, framework.NewStatus(framework.Success)
}

func (p *Plugin) ScoreExtensions() framework.ScoreExtensions {
	return p
}

func (p *Plugin) NormalizeScore(_ context.Context, _ framework.CycleState, _ *v1.Pod, scores framework.NodeScoreList) *framework.Status {
	orionmetrics.IncNormalizeCall(p.args.ScoringStrategy)

	if len(scores) == 0 {
		return framework.NewStatus(framework.Success)
	}

	minRaw := scores[0].Score
	maxRaw := scores[0].Score
	for i := range scores {
		if scores[i].Score < minRaw {
			minRaw = scores[i].Score
		}
		if scores[i].Score > maxRaw {
			maxRaw = scores[i].Score
		}
	}

	if maxRaw == minRaw {
		for i := range scores {
			scores[i].Score = framework.MaxNodeScore
		}
		return framework.NewStatus(framework.Success)
	}

	denom := maxRaw - minRaw
	for i := range scores {
		raw := scores[i].Score
		var normalized int64
		if p.args.ScoringStrategy == ScoringStrategySpread {
			normalized = (raw - minRaw) * framework.MaxNodeScore / denom
		} else {
			normalized = (maxRaw - raw) * framework.MaxNodeScore / denom
		}
		scores[i].Score = clampNodeScore(normalized)
	}

	klog.V(4).InfoS(
		"OrionGPUAware normalized node scores",
		"plugin", Name,
		"strategy", p.args.ScoringStrategy,
		"nodeCount", len(scores),
		"minRaw", minRaw,
		"maxRaw", maxRaw,
	)

	return framework.NewStatus(framework.Success)
}

func clampNodeScore(s int64) int64 {
	if s < framework.MinNodeScore {
		return framework.MinNodeScore
	}
	if s > framework.MaxNodeScore {
		return framework.MaxNodeScore
	}
	return s
}

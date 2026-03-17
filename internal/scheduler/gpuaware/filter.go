package gpuaware

import (
	"context"
	"fmt"

	orionmetrics "github.com/vincentchancc/orion/internal/metrics"
	v1 "k8s.io/api/core/v1"
	"k8s.io/klog/v2"
	framework "k8s.io/kube-scheduler/framework"
)

func (p *Plugin) Filter(_ context.Context, _ framework.CycleState, pod *v1.Pod, nodeInfo framework.NodeInfo) *framework.Status {
	podNamespace := "<unknown>"
	podName := "<unknown>"
	if pod != nil {
		podNamespace = pod.Namespace
		podName = pod.Name
	}

	if nodeInfo == nil || nodeInfo.Node() == nil {
		orionmetrics.IncFilterEvaluation("missing_node_info")
		klog.ErrorS(nil, "OrionGPUAware filter missing node info", "plugin", Name, "podNamespace", podNamespace, "podName", podName)
		return framework.NewStatus(
			framework.UnschedulableAndUnresolvable,
			"node info is missing",
		)
	}
	nodeName := nodeInfo.Node().Name

	requestedGPU := podGPURequest(pod)
	if requestedGPU == 0 {
		orionmetrics.IncFilterEvaluation("skipped_non_gpu")
		klog.V(5).InfoS("OrionGPUAware filter skipped non-GPU pod", "plugin", Name, "podNamespace", podNamespace, "podName", podName, "node", nodeName)
		return framework.NewStatus(framework.Success)
	}

	allocatableGPU := nodeAllocatableGPU(nodeInfo)
	reservedOnNodeGPU := nodeRequestedGPU(nodeInfo)
	availableGPU := allocatableGPU - reservedOnNodeGPU

	if requestedGPU > availableGPU {
		orionmetrics.IncFilterEvaluation("rejected_insufficient_gpu")
		reason := fmt.Sprintf(
			"insufficient %s: podRequested=%d available=%d allocatable=%d requestedOnNode=%d",
			GPUResourceName,
			requestedGPU,
			availableGPU,
			allocatableGPU,
			reservedOnNodeGPU,
		)
		klog.InfoS(
			"OrionGPUAware filter rejected pod due insufficient GPU",
			"plugin", Name,
			"podNamespace", podNamespace,
			"podName", podName,
			"node", nodeName,
			"requestedGPU", requestedGPU,
			"availableGPU", availableGPU,
			"allocatableGPU", allocatableGPU,
			"requestedOnNodeGPU", reservedOnNodeGPU,
		)
		return framework.NewStatus(framework.Unschedulable, reason)
	}

	orionmetrics.IncFilterEvaluation("passed")
	klog.V(4).InfoS(
		"OrionGPUAware filter accepted pod",
		"plugin", Name,
		"podNamespace", podNamespace,
		"podName", podName,
		"node", nodeName,
		"requestedGPU", requestedGPU,
		"availableGPU", availableGPU,
	)
	return framework.NewStatus(framework.Success)
}

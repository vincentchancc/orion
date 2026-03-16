package gpuaware

import (
	"context"
	"fmt"

	v1 "k8s.io/api/core/v1"
	framework "k8s.io/kube-scheduler/framework"
)

func (p *Plugin) Filter(_ context.Context, _ framework.CycleState, pod *v1.Pod, nodeInfo framework.NodeInfo) *framework.Status {
	if nodeInfo == nil || nodeInfo.Node() == nil {
		return framework.NewStatus(
			framework.UnschedulableAndUnresolvable,
			"node info is missing",
		)
	}

	requestedGPU := podGPURequest(pod)
	if requestedGPU == 0 {
		return framework.NewStatus(framework.Success)
	}

	allocatableGPU := nodeAllocatableGPU(nodeInfo)
	reservedOnNodeGPU := nodeRequestedGPU(nodeInfo)
	availableGPU := allocatableGPU - reservedOnNodeGPU

	if requestedGPU > availableGPU {
		reason := fmt.Sprintf(
			"insufficient %s: podRequested=%d available=%d allocatable=%d requestedOnNode=%d",
			GPUResourceName,
			requestedGPU,
			availableGPU,
			allocatableGPU,
			reservedOnNodeGPU,
		)
		return framework.NewStatus(framework.Unschedulable, reason)
	}

	return framework.NewStatus(framework.Success)
}

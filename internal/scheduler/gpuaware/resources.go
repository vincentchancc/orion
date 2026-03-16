package gpuaware

import (
	v1 "k8s.io/api/core/v1"
	framework "k8s.io/kube-scheduler/framework"
)

// podGPURequest returns the total GPU request for a pod.
// Regular containers are summed; init containers contribute only their max value
// because they run sequentially.
func podGPURequest(pod *v1.Pod) int64 {
	if pod == nil {
		return 0
	}

	var total int64
	for i := range pod.Spec.Containers {
		total += containerGPURequest(pod.Spec.Containers[i])
	}

	// Init containers run sequentially; only the max GPU demand is concurrent.
	var maxInit int64
	for i := range pod.Spec.InitContainers {
		gpu := containerGPURequest(pod.Spec.InitContainers[i])
		if gpu > maxInit {
			maxInit = gpu
		}
	}

	return total + maxInit
}

// containerGPURequest prefers Requests, then falls back to Limits when request is omitted.
func containerGPURequest(c v1.Container) int64 {
	requested := resourceListGPUQuantity(c.Resources.Requests)
	if requested > 0 {
		return requested
	}
	return resourceListGPUQuantity(c.Resources.Limits)
}

// resourceListGPUQuantity extracts nvidia.com/gpu from a ResourceList.
func resourceListGPUQuantity(rl v1.ResourceList) int64 {
	if rl == nil {
		return 0
	}
	qty, ok := rl[GPUResourceName]
	if !ok {
		return 0
	}
	return qty.Value()
}

// nodeAllocatableGPU reads node allocatable GPU from scheduler NodeInfo.
func nodeAllocatableGPU(nodeInfo framework.NodeInfo) int64 {
	if nodeInfo == nil || nodeInfo.GetAllocatable() == nil {
		return 0
	}
	return scalarGPUQuantity(nodeInfo.GetAllocatable().GetScalarResources())
}

// nodeRequestedGPU reads currently requested GPU on the node from scheduler NodeInfo.
func nodeRequestedGPU(nodeInfo framework.NodeInfo) int64 {
	if nodeInfo == nil || nodeInfo.GetRequested() == nil {
		return 0
	}
	return scalarGPUQuantity(nodeInfo.GetRequested().GetScalarResources())
}

// scalarGPUQuantity reads nvidia.com/gpu from scheduler scalar resources.
func scalarGPUQuantity(scalars map[v1.ResourceName]int64) int64 {
	if scalars == nil {
		return 0
	}
	return scalars[GPUResourceName]
}

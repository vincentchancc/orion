package gpuaware

import (
	"testing"

	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	schedulerframework "k8s.io/kubernetes/pkg/scheduler/framework"
)

func TestPodGPURequestPrefersRequestsOverLimits(t *testing.T) {
	pod := &v1.Pod{
		Spec: v1.PodSpec{
			Containers: []v1.Container{
				{
					Name: "worker",
					Resources: v1.ResourceRequirements{
						Requests: v1.ResourceList{
							GPUResourceName: *resource.NewQuantity(2, resource.DecimalSI),
						},
						Limits: v1.ResourceList{
							GPUResourceName: *resource.NewQuantity(4, resource.DecimalSI),
						},
					},
				},
			},
		},
	}

	if got, want := podGPURequest(pod), int64(2); got != want {
		t.Fatalf("podGPURequest() = %d, want %d", got, want)
	}
}

func TestPodGPURequestFallsBackToLimits(t *testing.T) {
	pod := &v1.Pod{
		Spec: v1.PodSpec{
			Containers: []v1.Container{
				{
					Name: "worker",
					Resources: v1.ResourceRequirements{
						Limits: v1.ResourceList{
							GPUResourceName: *resource.NewQuantity(3, resource.DecimalSI),
						},
					},
				},
			},
		},
	}

	if got, want := podGPURequest(pod), int64(3); got != want {
		t.Fatalf("podGPURequest() = %d, want %d", got, want)
	}
}

func TestPodGPURequestIncludesMaxInitContainer(t *testing.T) {
	pod := &v1.Pod{
		Spec: v1.PodSpec{
			Containers: []v1.Container{
				makeGPUContainer("main-a", 1, 0),
				makeGPUContainer("main-b", 2, 0),
			},
			InitContainers: []v1.Container{
				makeGPUContainer("init-a", 4, 0),
				makeGPUContainer("init-b", 1, 0),
			},
		},
	}

	// Sum(regular)=3, max(init)=4, total=7.
	if got, want := podGPURequest(pod), int64(7); got != want {
		t.Fatalf("podGPURequest() = %d, want %d", got, want)
	}
}

func TestNodeGPUHelpers(t *testing.T) {
	usedPod := makePodWithGPU("used", 1)
	nodeInfo := schedulerframework.NewNodeInfo(usedPod)
	nodeInfo.SetNode(&v1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "gpu-node-1"},
		Status: v1.NodeStatus{
			Allocatable: v1.ResourceList{
				GPUResourceName: *resource.NewQuantity(4, resource.DecimalSI),
			},
		},
	})

	if got, want := nodeAllocatableGPU(nodeInfo), int64(4); got != want {
		t.Fatalf("nodeAllocatableGPU() = %d, want %d", got, want)
	}
	if got, want := nodeRequestedGPU(nodeInfo), int64(1); got != want {
		t.Fatalf("nodeRequestedGPU() = %d, want %d", got, want)
	}
}

func makePodWithGPU(name string, gpu int64) *v1.Pod {
	return &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "default",
		},
		Spec: v1.PodSpec{
			Containers: []v1.Container{
				makeGPUContainer("worker", gpu, 0),
			},
		},
	}
}

func makeGPUContainer(name string, requestGPU, limitGPU int64) v1.Container {
	rr := v1.ResourceRequirements{}
	if requestGPU > 0 {
		rr.Requests = v1.ResourceList{
			GPUResourceName: *resource.NewQuantity(requestGPU, resource.DecimalSI),
		}
	}
	if limitGPU > 0 {
		rr.Limits = v1.ResourceList{
			GPUResourceName: *resource.NewQuantity(limitGPU, resource.DecimalSI),
		}
	}
	return v1.Container{
		Name:      name,
		Resources: rr,
	}
}

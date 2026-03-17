package gpuaware

import (
	"context"
	"strings"
	"testing"

	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	framework "k8s.io/kube-scheduler/framework"
	schedulerframework "k8s.io/kubernetes/pkg/scheduler/framework"
)

func TestFilterPassesWhenPodDoesNotRequestGPU(t *testing.T) {
	plugin := &Plugin{}
	pod := &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: "cpu-only", Namespace: "default"},
		Spec: v1.PodSpec{
			Containers: []v1.Container{
				{Name: "worker"},
			},
		},
	}

	status := plugin.Filter(context.Background(), nil, pod, makeNodeInfoWithGPU(2))
	if got, want := status.Code(), framework.Success; got != want {
		t.Fatalf("Filter() status code = %v, want %v", got, want)
	}
}

func TestFilterRejectsWhenInsufficientGPU(t *testing.T) {
	plugin := &Plugin{}
	pod := makePodWithGPU("needs-two", 2)
	nodeInfo := makeNodeInfoWithGPU(2, makePodWithGPU("already-on-node", 1))

	status := plugin.Filter(context.Background(), nil, pod, nodeInfo)
	if got, want := status.Code(), framework.Unschedulable; got != want {
		t.Fatalf("Filter() status code = %v, want %v", got, want)
	}
	msg := status.Message()
	if !strings.Contains(msg, "insufficient nvidia.com/gpu") {
		t.Fatalf("Filter() message = %q, expected insufficient gpu reason", msg)
	}
	for _, token := range []string{
		"podRequested=2",
		"available=1",
		"allocatable=2",
		"requestedOnNode=1",
	} {
		if !strings.Contains(msg, token) {
			t.Fatalf("Filter() message = %q, expected token %q", msg, token)
		}
	}
}

func TestFilterPassesWhenEnoughGPU(t *testing.T) {
	plugin := &Plugin{}
	pod := makePodWithGPU("needs-two", 2)
	nodeInfo := makeNodeInfoWithGPU(4, makePodWithGPU("already-on-node", 1))

	status := plugin.Filter(context.Background(), nil, pod, nodeInfo)
	if got, want := status.Code(), framework.Success; got != want {
		t.Fatalf("Filter() status code = %v, want %v", got, want)
	}
}

func TestFilterPassesWhenRequestedEqualsAvailable(t *testing.T) {
	plugin := &Plugin{}
	pod := makePodWithGPU("needs-two", 2)
	nodeInfo := makeNodeInfoWithGPU(3, makePodWithGPU("already-on-node", 1))

	status := plugin.Filter(context.Background(), nil, pod, nodeInfo)
	if got, want := status.Code(), framework.Success; got != want {
		t.Fatalf("Filter() status code = %v, want %v", got, want)
	}
}

func TestFilterRejectsWhenNodeInfoMissing(t *testing.T) {
	plugin := &Plugin{}
	pod := makePodWithGPU("gpu-pod", 1)

	status := plugin.Filter(context.Background(), nil, pod, nil)
	if got, want := status.Code(), framework.UnschedulableAndUnresolvable; got != want {
		t.Fatalf("Filter() status code = %v, want %v", got, want)
	}
	if got, want := status.Message(), "node info is missing"; got != want {
		t.Fatalf("Filter() message = %q, want %q", got, want)
	}
}

func TestNewAndName(t *testing.T) {
	plugin, err := New(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("New() unexpected error: %v", err)
	}
	if got, want := plugin.Name(), Name; got != want {
		t.Fatalf("Name() = %q, want %q", got, want)
	}
}

func makeNodeInfoWithGPU(allocatableGPU int64, existingPods ...*v1.Pod) framework.NodeInfo {
	nodeInfo := schedulerframework.NewNodeInfo(existingPods...)
	nodeInfo.SetNode(&v1.Node{
		ObjectMeta: metav1.ObjectMeta{Name: "gpu-node"},
		Status: v1.NodeStatus{
			Allocatable: v1.ResourceList{
				GPUResourceName: *resource.NewQuantity(allocatableGPU, resource.DecimalSI),
			},
		},
	})
	return nodeInfo
}

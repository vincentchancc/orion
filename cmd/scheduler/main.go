package main

import (
	"os"

	"github.com/vincentchancc/orion/internal/scheduler/gpuaware"
	"k8s.io/component-base/cli"
	_ "k8s.io/component-base/metrics/prometheus/clientgo" // Register REST client metrics.
	_ "k8s.io/component-base/metrics/prometheus/version"  // Register version metric.
	"k8s.io/kubernetes/cmd/kube-scheduler/app"
)

// main is the Orion scheduler binary entrypoint.
// It starts Kubernetes kube-scheduler and is where out-of-tree plugins are registered.
func main() {
	// Register Orion out-of-tree plugins in kube-scheduler startup.
	command := app.NewSchedulerCommand(
		app.WithPlugin(gpuaware.Name, gpuaware.New),
	)
	os.Exit(cli.Run(command))
}

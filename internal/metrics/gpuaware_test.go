package orionmetrics

import (
	"testing"

	dto "github.com/prometheus/client_model/go"
	"k8s.io/component-base/metrics/legacyregistry"
)

func TestGPUAwareMetricsAreRegisteredAndIncremented(t *testing.T) {
	Register()

	IncFilterEvaluation("passed")
	IncScoreEvaluation("scored")
	IncNormalizeCall("pack")

	families, err := legacyregistry.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}

	assertCounterWithLabelAtLeast(t, families, "orion_gpuaware_filter_evaluations_total", "result", "passed", 1)
	assertCounterWithLabelAtLeast(t, families, "orion_gpuaware_score_evaluations_total", "result", "scored", 1)
	assertCounterWithLabelAtLeast(t, families, "orion_gpuaware_normalize_score_calls_total", "strategy", "pack", 1)
}

func assertCounterWithLabelAtLeast(t *testing.T, families []*dto.MetricFamily, familyName, labelName, labelValue string, minValue float64) {
	t.Helper()

	mf := findMetricFamily(families, familyName)
	if mf == nil {
		t.Fatalf("metric family %q not found", familyName)
	}
	if mf.GetType() != dto.MetricType_COUNTER {
		t.Fatalf("metric family %q type = %v, want COUNTER", familyName, mf.GetType())
	}

	for _, metric := range mf.Metric {
		if !hasLabel(metric, labelName, labelValue) {
			continue
		}
		if metric.GetCounter().GetValue() < minValue {
			t.Fatalf("metric %q{%s=%q} = %v, want >= %v", familyName, labelName, labelValue, metric.GetCounter().GetValue(), minValue)
		}
		return
	}

	t.Fatalf("metric %q with label %s=%q not found", familyName, labelName, labelValue)
}

func findMetricFamily(families []*dto.MetricFamily, name string) *dto.MetricFamily {
	for _, mf := range families {
		if mf.GetName() == name {
			return mf
		}
	}
	return nil
}

func hasLabel(metric *dto.Metric, name, value string) bool {
	for _, pair := range metric.GetLabel() {
		if pair.GetName() == name && pair.GetValue() == value {
			return true
		}
	}
	return false
}

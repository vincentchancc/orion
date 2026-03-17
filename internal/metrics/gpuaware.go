package orionmetrics

import (
	"sync"

	k8smetrics "k8s.io/component-base/metrics"
	"k8s.io/component-base/metrics/legacyregistry"
)

const (
	metricsNamespace = "orion"
	metricsSubsystem = "gpuaware"
)

var (
	registerOnce sync.Once

	filterEvaluationsTotal = k8smetrics.NewCounterVec(
		&k8smetrics.CounterOpts{
			Namespace:      metricsNamespace,
			Subsystem:      metricsSubsystem,
			Name:           "filter_evaluations_total",
			Help:           "Total number of Orion GPU-aware Filter evaluations grouped by result.",
			StabilityLevel: k8smetrics.STABLE,
		},
		[]string{"result"},
	)

	scoreEvaluationsTotal = k8smetrics.NewCounterVec(
		&k8smetrics.CounterOpts{
			Namespace:      metricsNamespace,
			Subsystem:      metricsSubsystem,
			Name:           "score_evaluations_total",
			Help:           "Total number of Orion GPU-aware Score evaluations grouped by result.",
			StabilityLevel: k8smetrics.STABLE,
		},
		[]string{"result"},
	)

	normalizeCallsTotal = k8smetrics.NewCounterVec(
		&k8smetrics.CounterOpts{
			Namespace:      metricsNamespace,
			Subsystem:      metricsSubsystem,
			Name:           "normalize_score_calls_total",
			Help:           "Total number of Orion GPU-aware NormalizeScore calls grouped by scoring strategy.",
			StabilityLevel: k8smetrics.STABLE,
		},
		[]string{"strategy"},
	)
)

// Register registers all Orion scheduler plugin metrics once.
func Register() {
	registerOnce.Do(func() {
		legacyregistry.MustRegister(filterEvaluationsTotal)
		legacyregistry.MustRegister(scoreEvaluationsTotal)
		legacyregistry.MustRegister(normalizeCallsTotal)
	})
}

func IncFilterEvaluation(result string) {
	filterEvaluationsTotal.WithLabelValues(result).Inc()
}

func IncScoreEvaluation(result string) {
	scoreEvaluationsTotal.WithLabelValues(result).Inc()
}

func IncNormalizeCall(strategy string) {
	normalizeCallsTotal.WithLabelValues(strategy).Inc()
}

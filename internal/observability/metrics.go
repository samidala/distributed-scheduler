package observability

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	JobsSubmitted = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "jobs_submitted_total",
		Help: "The total number of jobs submitted",
	}, []string{"type"})

	JobsProcessed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "jobs_processed_total",
		Help: "The total number of jobs processed",
	}, []string{"type", "status"})

	JobDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "job_processing_duration_seconds",
		Help:    "Duration of job processing in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"type"})

	WorkerUtilization = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "active_workers_count",
		Help: "The number of active workers currently processing jobs",
	})

	QueueDepth = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "job_queue_depth",
		Help: "Current number of jobs in the in-memory queue",
	})
)

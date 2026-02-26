package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/samidala/distributed-scheduler/internal/job"
	"github.com/samidala/distributed-scheduler/internal/observability"
	"github.com/samidala/distributed-scheduler/internal/resiliency"
	"github.com/samidala/distributed-scheduler/internal/store"
	"github.com/sony/gobreaker"
)

// Dispatcher manages the worker pool and job distribution
type Dispatcher struct {
	store       store.Store
	jobQueue    chan *job.Job
	maxWorkers  int
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
	cb          *gobreaker.CircuitBreaker
	rateLimiter *resiliency.RateLimiter
}

func NewDispatcher(ctx context.Context, s store.Store, maxWorkers int, queueSize int) *Dispatcher {
	childCtx, cancel := context.WithCancel(ctx)
	return &Dispatcher{
		store:       s,
		jobQueue:    make(chan *job.Job, queueSize),
		maxWorkers:  maxWorkers,
		ctx:         childCtx,
		cancel:      cancel,
		cb:          resiliency.NewCircuitBreaker("downstream-service"),
		rateLimiter: resiliency.NewRateLimiter(5, 10), // 5 ops/sec, burst 10
	}
}

// Start initializes the worker pool
func (d *Dispatcher) Start() {
	for i := 1; i <= d.maxWorkers; i++ {
		d.wg.Add(1)
		go d.worker(i)
	}
	log.Info().Int("workers", d.maxWorkers).Msg("Started worker pool")

	// Periodically update queue depth metric
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		for {
			select {
			case <-d.ctx.Done():
				return
			case <-ticker.C:
				observability.QueueDepth.Set(float64(len(d.jobQueue)))
			}
		}
	}()
}

// Submit enqueues a job for processing
func (d *Dispatcher) Submit(j *job.Job) error {
	select {
	case d.jobQueue <- j:
		observability.JobsSubmitted.WithLabelValues(j.Type).Inc()
		return nil
	case <-d.ctx.Done():
		return d.ctx.Err()
	default:
		// Backpressure: if queue is full, return error or handle accordingly
		return fmt.Errorf("job queue is full, applying backpressure")
	}
}

func (d *Dispatcher) worker(id int) {
	defer d.wg.Done()
	log.Debug().Int("worker_id", id).Msg("Worker started")

	for {
		select {
		case <-d.ctx.Done():
			log.Debug().Int("worker_id", id).Msg("Worker shutting down")
			return
		case j, ok := <-d.jobQueue:
			if !ok {
				return
			}
			d.process(id, j)
		}
	}
}

func (d *Dispatcher) process(workerID int, j *job.Job) {
	start := time.Now()
	observability.WorkerUtilization.Inc()
	defer observability.WorkerUtilization.Dec()

	l := log.With().
		Str("job_id", j.ID).
		Str("type", j.Type).
		Int("worker_id", workerID).
		Str("correlation_id", j.CorrelationID).
		Logger()

	defer func() {
		if r := recover(); r != nil {
			l.Error().Msgf("Worker panicked: %v", r)
			_ = d.store.UpdateJobStatus(context.Background(), j.ID, job.StatusFailed, nil, fmt.Sprintf("panic: %v", r))
			observability.JobsProcessed.WithLabelValues(j.Type, "panic").Inc()
		}
	}()

	l.Info().Msg("Processing job")

	// Idempotency: try to acquire the job first (atomic check-and-set)
	acquired, err := d.store.AcquireJob(d.ctx, j.ID)
	if err != nil {
		l.Error().Err(err).Msg("Failed to acquire job")
		return
	}
	if !acquired {
		l.Info().Msg("Job already acquired or processed, skipping")
		return
	}

	if err := d.rateLimiter.Wait(d.ctx); err != nil {
		l.Warn().Err(err).Msg("Rate limited")
		_ = d.store.UpdateJobStatus(d.ctx, j.ID, job.StatusFailed, nil, "rate limited")
		observability.JobsProcessed.WithLabelValues(j.Type, "rate_limited").Inc()
		return
	}

	var result map[string]interface{}
	_, err = d.cb.Execute(func() (interface{}, error) {
		return nil, resiliency.ExecuteWithRetry(d.ctx, resiliency.RetryConfig{
			MaxRetries:      j.MaxRetries,
			InitialInterval: 500 * time.Millisecond,
			MaxInterval:     5 * time.Second,
		}, func() error {
			var logicErr error
			result, logicErr = d.executeJobLogic(j)
			return logicErr
		})
	})

	duration := time.Since(start).Seconds()
	observability.JobDuration.WithLabelValues(j.Type).Observe(duration)

	if err != nil {
		l.Error().Err(err).Msg("Job failed after resiliency layers")
		_ = d.store.UpdateJobStatus(d.ctx, j.ID, job.StatusFailed, nil, err.Error())
		observability.JobsProcessed.WithLabelValues(j.Type, "failed").Inc()
		return
	}

	l.Info().Float64("duration_sec", duration).Msg("Job completed")
	_ = d.store.UpdateJobStatus(d.ctx, j.ID, job.StatusCompleted, result, "")
	observability.JobsProcessed.WithLabelValues(j.Type, "completed").Inc()
}

func (d *Dispatcher) executeJobLogic(j *job.Job) (map[string]interface{}, error) {
	// Simulate work
	time.Sleep(2 * time.Second)

	// Example logic based on job type
	return map[string]interface{}{
		"processed_at": time.Now().Format(time.RFC3339),
		"status":       "success",
	}, nil
}

// Shutdown wait for all workers to finish
func (d *Dispatcher) Shutdown(timeout time.Duration) {
	d.cancel()

	done := make(chan struct{})
	go func() {
		d.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Info().Msg("All workers finished gracefully")
	case <-time.After(timeout):
		log.Warn().Msg("Shutdown timed out, some workers may still be running")
	}
	close(d.jobQueue)
}

package resiliency

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/sony/gobreaker"
)

// RetryConfig defines the configuration for exponential backoff retries
type RetryConfig struct {
	MaxRetries      int
	InitialInterval time.Duration
	MaxInterval     time.Duration
}

// ExecuteWithRetry retries a function with exponential backoff
func ExecuteWithRetry(ctx context.Context, config RetryConfig, fn func() error) error {
	var lastErr error
	for i := 0; i < config.MaxRetries; i++ {
		err := fn()
		if err == nil {
			return nil
		}
		lastErr = err

		interval := time.Duration(float64(config.InitialInterval) * math.Pow(2, float64(i)))
		if interval > config.MaxInterval {
			interval = config.MaxInterval
		}

		log.Printf("Retry %d/%d after %v due to error: %v", i+1, config.MaxRetries, interval, err)

		select {
		case <-time.After(interval):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return fmt.Errorf("failed after %d retries: %w", config.MaxRetries, lastErr)
}

// CircuitBreaker wraps a function call with a circuit breaker
func NewCircuitBreaker(name string) *gobreaker.CircuitBreaker {
	settings := gobreaker.Settings{
		Name:     name,
		Interval: time.Minute,
		Timeout:  30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			return counts.Requests >= 3 && failureRatio >= 0.6
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			log.Printf("Circuit Breaker %s changed from %s to %s", name, from, to)
		},
	}
	return gobreaker.NewCircuitBreaker(settings)
}

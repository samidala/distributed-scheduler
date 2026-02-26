package store

import (
	"context"

	"github.com/samidala/distributed-scheduler/internal/job"
)

type Store interface {
	CreateJob(ctx context.Context, j *job.Job) error
	GetJob(ctx context.Context, id string) (*job.Job, error)
	UpdateJobStatus(ctx context.Context, id string, status job.Status, result map[string]interface{}, errMsg string) error
	ListPendingJobs(ctx context.Context, limit int) ([]*job.Job, error)
	// For idempotency and atomic updates
	AcquireJob(ctx context.Context, id string) (bool, error)
}

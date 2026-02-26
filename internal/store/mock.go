package store

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/samidala/distributed-scheduler/internal/job"
)

type MockStore struct {
	mu   sync.RWMutex
	jobs map[string]*job.Job
}

func NewMockStore() *MockStore {
	return &MockStore{
		jobs: make(map[string]*job.Job),
	}
}

func (s *MockStore) CreateJob(ctx context.Context, j *job.Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.jobs[j.ID]; exists {
		return fmt.Errorf("job %s already exists", j.ID)
	}

	j.CreatedAt = time.Now()
	j.UpdatedAt = time.Now()
	s.jobs[j.ID] = j
	return nil
}

func (s *MockStore) GetJob(ctx context.Context, id string) (*job.Job, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	j, exists := s.jobs[id]
	if !exists {
		return nil, fmt.Errorf("job %s not found", id)
	}
	return j, nil
}

func (s *MockStore) UpdateJobStatus(ctx context.Context, id string, status job.Status, result map[string]interface{}, errMsg string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	j, exists := s.jobs[id]
	if !exists {
		return fmt.Errorf("job %s not found", id)
	}

	j.Status = status
	j.Result = result
	j.Error = errMsg
	j.UpdatedAt = time.Now()
	return nil
}

func (s *MockStore) ListPendingJobs(ctx context.Context, limit int) ([]*job.Job, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var pending []*job.Job
	for _, j := range s.jobs {
		if j.Status == job.StatusPending {
			pending = append(pending, j)
			if len(pending) >= limit {
				break
			}
		}
	}
	return pending, nil
}

func (s *MockStore) AcquireJob(ctx context.Context, id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	j, exists := s.jobs[id]
	if !exists {
		return false, fmt.Errorf("job %s not found", id)
	}

	if j.Status != job.StatusPending {
		return false, nil
	}

	j.Status = job.StatusProcessing
	j.UpdatedAt = time.Now()
	return true, nil
}

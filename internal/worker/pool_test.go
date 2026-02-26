package worker

import (
	"context"
	"testing"
	"time"

	"github.com/samidala/distributed-scheduler/internal/job"
	"github.com/samidala/distributed-scheduler/internal/store"
)

func TestWorkerPool(t *testing.T) {
	ctx := context.Background()
	mockStore := store.NewMockStore()

	// Create dispatcher with 2 workers and queue size 5
	dispatcher := NewDispatcher(ctx, mockStore, 2, 5)
	dispatcher.Start()
	defer dispatcher.Shutdown(1 * time.Second)

	j := &job.Job{
		ID:         "test-job-1",
		Type:       "test",
		Status:     job.StatusPending,
		MaxRetries: 1,
	}

	err := mockStore.CreateJob(ctx, j)
	if err != nil {
		t.Fatalf("Failed to create job: %v", err)
	}

	err = dispatcher.Submit(j)
	if err != nil {
		t.Fatalf("Failed to submit job: %v", err)
	}

	// Wait for processing
	time.Sleep(3 * time.Second)

	updatedJob, _ := mockStore.GetJob(ctx, j.ID)
	if updatedJob.Status != job.StatusCompleted {
		t.Errorf("Expected job status COMPLETED, got %s", updatedJob.Status)
	}
}

func TestBackpressure(t *testing.T) {
	ctx := context.Background()
	mockStore := store.NewMockStore()

	// Small queue size to trigger backpressure
	dispatcher := NewDispatcher(ctx, mockStore, 1, 1)
	dispatcher.Start()
	defer dispatcher.Shutdown(1 * time.Second)

	// Fill the queue
	j1 := &job.Job{ID: "j1", Type: "t"}
	_ = mockStore.CreateJob(ctx, j1)
	_ = dispatcher.Submit(j1)

	j2 := &job.Job{ID: "j2", Type: "t"}
	_ = mockStore.CreateJob(ctx, j2)
	_ = dispatcher.Submit(j2)

	// Third job should fail due to backpressure
	j3 := &job.Job{ID: "j3", Type: "t"}
	_ = mockStore.CreateJob(ctx, j3)
	err := dispatcher.Submit(j3)

	if err == nil {
		t.Error("Expected error due to backpressure, got nil")
	}
}

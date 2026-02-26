package api

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/samidala/distributed-scheduler/internal/job"
	"github.com/samidala/distributed-scheduler/internal/store"
	"github.com/samidala/distributed-scheduler/internal/worker"
)

type Server struct {
	store      store.Store
	dispatcher *worker.Dispatcher
}

func NewServer(s store.Store, d *worker.Dispatcher) *Server {
	return &Server{
		store:      s,
		dispatcher: d,
	}
}

func (s *Server) RegisterRoutes(e *echo.Echo) {
	e.POST("/jobs", s.HandleSubmitJob)
	e.GET("/jobs/:id", s.HandleGetJob)
	e.GET("/health", s.HandleHealth)
	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))
}

func (s *Server) HandleSubmitJob(c echo.Context) error {
	var input struct {
		Type    string                 `json:"type"`
		Payload map[string]interface{} `json:"payload"`
	}

	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid input"})
	}

	j := &job.Job{
		ID:            uuid.New().String(),
		Type:          input.Type,
		Status:        job.StatusPending,
		Payload:       input.Payload,
		CorrelationID: c.Request().Header.Get("X-Correlation-ID"),
		MaxRetries:    3, // Default
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Persist job metadata first (API-to-DB boundary)
	if err := s.store.CreateJob(context.Background(), j); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "failed to persist job"})
	}

	// Submit to worker pool (Backpressure applied here)
	if err := s.dispatcher.Submit(j); err != nil {
		return c.JSON(http.StatusTooManyRequests, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusAccepted, j)
}

func (s *Server) HandleGetJob(c echo.Context) error {
	id := c.Param("id")
	j, err := s.store.GetJob(context.Background(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "job not found"})
	}

	return c.JSON(http.StatusOK, j)
}

func (s *Server) HandleHealth(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "UP"})
}

package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/rs/zerolog/log"
	"github.com/samidala/distributed-scheduler/internal/api"
	"github.com/samidala/distributed-scheduler/internal/observability"
	"github.com/samidala/distributed-scheduler/internal/store"
	"github.com/samidala/distributed-scheduler/internal/worker"
)

func main() {
	// 1. Initialize observability
	observability.InitLogger()

	// 2. Initialize dependencies
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mockStore := store.NewMockStore()

	maxWorkers := 5
	queueSize := 100
	dispatcher := worker.NewDispatcher(ctx, mockStore, maxWorkers, queueSize)

	// 3. Start Worker Pool
	dispatcher.Start()

	// 4. Initialize API Server
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.RequestID())
	e.Use(middleware.Recover())
	e.Use(middleware.TimeoutWithConfig(middleware.TimeoutConfig{
		Timeout: 30 * time.Second,
	}))

	server := api.NewServer(mockStore, dispatcher)
	server.RegisterRoutes(e)

	// 5. Handle Graceful Shutdown
	go func() {
		log.Info().Msg("Starting server on :8080")
		if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed to start")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down gracefully...")

	// Shutdown API server first (stop accepting new requests)
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := e.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	// Shutdown worker pool (drain in-flight jobs)
	dispatcher.Shutdown(20 * time.Second)

	log.Info().Msg("Service exited")
}

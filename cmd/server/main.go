package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/assylzhan-a/databus/internal/api"
	"github.com/assylzhan-a/databus/internal/config"
	"github.com/assylzhan-a/databus/internal/processor"
	"github.com/assylzhan-a/databus/internal/store"
)

func main() {
	logger := log.New(os.Stdout, "databus: ", log.LstdFlags|log.Lshortfile)

	cfg := config.NewConfig()
	logger.Printf("Starting server with configuration: Port=%d, NumWorkers=%d",
		cfg.Server.Port, cfg.Processor.NumWorkers)

	eventStore := store.NewEventStore(&cfg.Store)

	eventProcessor := processor.NewEventProcessor(eventStore, logger, &cfg.Processor)
	go eventProcessor.Start()

	router := api.NewRouter(eventStore, logger)
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	go func() {
		logger.Printf("Server starting on port %d", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Server failed to start: %v", err)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	eventProcessor.Stop()

	// Shutdown the server
	if err := server.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Println("Server gracefully stopped")
}

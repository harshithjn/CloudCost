package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log.Println(" Starting CloudCost API Service")

	// Load configuration
	config := LoadConfig()
	if err := config.Validate(); err != nil {
		log.Fatalf(" Configuration error: %v", err)
	}

	log.Printf(" Configuration loaded - Server: %s, DB: %s:%d", 
		config.ServerAddress(), config.PostgresHost, config.PostgresPort)

	// Initialize database service
	dbService, err := NewDatabaseService(config.PostgresDSN())
	if err != nil {
		log.Fatalf(" Failed to initialize database service: %v", err)
	}
	defer dbService.Close()

	// Initialize ingestion service
	ingestionService, err := NewIngestionService(dbService, config)
	if err != nil {
		log.Fatalf(" Failed to initialize ingestion service: %v", err)
	}
	defer ingestionService.Close()

	// Initialize API server
	apiServer := NewAPIServer(config, dbService, ingestionService)
	
	// Setup routes
	mux := apiServer.SetupRoutes()

	// Create HTTP server
	server := &http.Server{
		Addr:         config.ServerAddress(),
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf(" API server starting on %s", config.ServerAddress())
		log.Println("📡 Available endpoints:")
		log.Println("   GET  /health           - Health check")
		log.Println("   POST /ingest           - Trigger data ingestion")
		log.Println("   GET  /jobs             - List recent ingestion jobs")
		log.Println("   GET  /jobs/{id}        - Get job status")
		log.Println("   GET  /cost/summary     - Get cost summary")
		log.Println("   GET  /cost/daily       - Get daily cost breakdown")
		log.Println("   GET  /cost/spikes      - Get cost spikes")
		log.Println("   GET  /cost/trends      - Get cost trends")
		log.Println("   GET  /analytics/report - Get analytics report")
		log.Println("   GET  /analytics/insights - Get service insights")
		
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf(" Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println(" Shutting down server...")

	// Create a deadline for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Printf(" Server forced to shutdown: %v", err)
	}

	log.Println(" Server shutdown complete")
}
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// APIServer handles HTTP requests
type APIServer struct {
	config           *Config
	dbService        *DatabaseService
	ingestionService *IngestionService
}

// NewAPIServer creates a new API server
func NewAPIServer(config *Config, dbService *DatabaseService, ingestionService *IngestionService) *APIServer {
	return &APIServer{
		config:           config,
		dbService:        dbService,
		ingestionService: ingestionService,
	}
}

// SetupRoutes configures HTTP routes
func (s *APIServer) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", s.handleHealth)

	// Ingestion endpoints
	mux.HandleFunc("/ingest", s.handleIngest)
	mux.HandleFunc("/jobs", s.handleJobs)
	mux.HandleFunc("/jobs/", s.handleJobStatus)

	// Analytics endpoints
	mux.HandleFunc("/cost/summary", s.handleCostSummary)
	mux.HandleFunc("/cost/daily", s.handleDailyCosts)

	// Add CORS middleware
	return s.corsMiddleware(mux)
}

// corsMiddleware adds CORS headers
func (s *APIServer) corsMiddleware(next *http.ServeMux) *http.ServeMux {
	corsHandler := http.NewServeMux()
	corsHandler.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// Log request
		log.Printf("%s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)

		// Serve request
		next.ServeHTTP(w, r)
	})

	return corsHandler
}

// Health check endpoint
func (s *APIServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Check database connectivity
	dbConnected, dbStatus := s.dbService.HealthCheck()

	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
		Database: struct {
			Connected bool   `json:"connected"`
			Status    string `json:"status"`
		}{
			Connected: dbConnected,
			Status:    dbStatus,
		},
		Services: struct {
			DuckDB     bool `json:"duckdb"`
			PostgreSQL bool `json:"postgresql"`
		}{
			DuckDB:     true, // Assume DuckDB is working if we got this far
			PostgreSQL: dbConnected,
		},
	}

	if !dbConnected {
		response.Status = "unhealthy"
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	s.writeJSON(w, APIResponse{
		Success: dbConnected,
		Data:    response,
	})
}

// Ingestion endpoint
func (s *APIServer) handleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req IngestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "Invalid JSON request")
		return
	}

	// Validate request
	if req.Source == "" {
		req.Source = "s3" // Default to S3
	}
	if req.FilePath == "" {
		req.FilePath = s.config.S3Path() // Use default S3 path
	}

	log.Printf("🔄 Ingestion request: source=%s, path=%s", req.Source, req.FilePath)

	var response *IngestResponse
	var err error

	// Process based on source
	switch req.Source {
	case "s3":
		response, err = s.ingestionService.IngestFromS3(req.FilePath)
	case "local":
		response, err = s.ingestionService.IngestFromLocal(req.FilePath)
	default:
		s.writeError(w, http.StatusBadRequest, "Invalid source. Must be 's3' or 'local'")
		return
	}

	if err != nil {
		log.Printf("❌ Ingestion failed: %v", err)
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Ingestion failed: %v", err))
		return
	}

	log.Printf("✅ Ingestion completed: job_id=%s", response.JobID)
	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    response,
		Message: "Ingestion completed successfully",
	})
}

// Jobs listing endpoint
func (s *APIServer) handleJobs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Get limit parameter
	limit := 10
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	jobs, err := s.dbService.GetRecentJobs(limit)
	if err != nil {
		log.Printf("❌ Failed to get jobs: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve jobs")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    jobs,
		Message: fmt.Sprintf("Retrieved %d recent jobs", len(jobs)),
	})
}

// Job status endpoint
func (s *APIServer) handleJobStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract job ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/jobs/")
	if path == "" {
		s.writeError(w, http.StatusBadRequest, "Job ID is required")
		return
	}

	job, err := s.dbService.GetJobStatus(path)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			s.writeError(w, http.StatusNotFound, "Job not found")
		} else {
			log.Printf("❌ Failed to get job status: %v", err)
			s.writeError(w, http.StatusInternalServerError, "Failed to retrieve job status")
		}
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    job,
	})
}

// Cost summary endpoint
func (s *APIServer) handleCostSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	servicesStr := r.URL.Query().Get("services")

	// Default to last 30 days if no dates provided
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	if startDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = parsed
		}
	}
	if endDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = parsed
		}
	}

	// Parse services filter
	var services []string
	if servicesStr != "" {
		services = strings.Split(servicesStr, ",")
		for i, service := range services {
			services[i] = strings.TrimSpace(service)
		}
	}

	log.Printf("📊 Cost summary request: %s to %s, services: %v", 
		startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), services)

	summary, err := s.dbService.GetCostSummary(startDate, endDate, services)
	if err != nil {
		log.Printf("❌ Failed to get cost summary: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve cost summary")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    summary,
		Message: fmt.Sprintf("Cost summary for %s to %s", 
			startDate.Format("2006-01-02"), endDate.Format("2006-01-02")),
	})
}

// Daily costs endpoint
func (s *APIServer) handleDailyCosts(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	limitStr := r.URL.Query().Get("limit")

	// Default to last 30 days
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)
	limit := 30

	if startDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", startDateStr); err == nil {
			startDate = parsed
		}
	}
	if endDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", endDateStr); err == nil {
			endDate = parsed
		}
	}
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 365 {
			limit = l
		}
	}

	dailyCosts, err := s.dbService.GetDailyCosts(startDate, endDate, limit)
	if err != nil {
		log.Printf("❌ Failed to get daily costs: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve daily costs")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    dailyCosts,
		Message: fmt.Sprintf("Retrieved %d daily cost records", len(dailyCosts)),
	})
}

// Helper methods
func (s *APIServer) writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("❌ Failed to encode JSON: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (s *APIServer) writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := APIResponse{
		Success: false,
		Error:   message,
	}
	
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("❌ Failed to encode error JSON: %v", err)
	}
}
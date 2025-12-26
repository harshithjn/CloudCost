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
	mux.HandleFunc("/cost/spikes", s.handleCostSpikes)
	mux.HandleFunc("/cost/trends", s.handleCostTrends)
	mux.HandleFunc("/analytics/report", s.handleAnalyticsReport)
	mux.HandleFunc("/analytics/insights", s.handleServiceInsights)

	// Recommendation endpoints
	mux.HandleFunc("/recommendations", s.handleRecommendations)
	mux.HandleFunc("/recommendations/finops", s.handleFinOpsRecommendations)
	mux.HandleFunc("/recommendations/report", s.handleRecommendationReport)

	// Forecasting endpoints
	mux.HandleFunc("/forecast", s.handleForecast)
	mux.HandleFunc("/forecast/comprehensive", s.handleComprehensiveForecast)

	// Automation endpoints
	mux.HandleFunc("/automation/shutdown", s.handleAutomationShutdown)
	mux.HandleFunc("/automation/startup", s.handleAutomationStartup)
	mux.HandleFunc("/automation/status", s.handleAutomationStatus)
	mux.HandleFunc("/automation/history", s.handleAutomationHistory)
	mux.HandleFunc("/automation/actions", s.handleAutomationActions)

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

	log.Printf(" Ingestion request: source=%s, path=%s", req.Source, req.FilePath)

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
		log.Printf(" Ingestion failed: %v", err)
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Ingestion failed: %v", err))
		return
	}

	log.Printf(" Ingestion completed: job_id=%s", response.JobID)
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
		log.Printf(" Failed to get jobs: %v", err)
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
			log.Printf(" Failed to get job status: %v", err)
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

	log.Printf(" Cost summary request: %s to %s, services: %v", 
		startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), services)

	summary, err := s.dbService.GetCostSummary(startDate, endDate, services)
	if err != nil {
		log.Printf(" Failed to get cost summary: %v", err)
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
		log.Printf(" Failed to get daily costs: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve daily costs")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    dailyCosts,
		Message: fmt.Sprintf("Retrieved %d daily cost records", len(dailyCosts)),
	})
}

// Cost spikes endpoint
func (s *APIServer) handleCostSpikes(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	severity := r.URL.Query().Get("severity")
	limitStr := r.URL.Query().Get("limit")

	// Default to last 30 days
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)
	limit := 50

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
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}

	log.Printf("🚨 Cost spikes request: %s to %s, severity: %s, limit: %d", 
		startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), severity, limit)

	// Get spikes from analytics database
	spikes, err := s.getAnalyticsSpikes(startDate, endDate, severity, limit)
	if err != nil {
		log.Printf(" Failed to get cost spikes: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve cost spikes")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    spikes,
		Message: fmt.Sprintf("Retrieved %d cost spikes", len(spikes)),
	})
}

// Cost trends endpoint
func (s *APIServer) handleCostTrends(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")
	serviceName := r.URL.Query().Get("service")

	// Default to last 8 weeks
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -56)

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

	log.Printf(" Cost trends request: %s to %s, service: %s", 
		startDate.Format("2006-01-02"), endDate.Format("2006-01-02"), serviceName)

	// Get trends from analytics database
	trends, err := s.getAnalyticsTrends(startDate, endDate, serviceName)
	if err != nil {
		log.Printf(" Failed to get cost trends: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve cost trends")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    trends,
		Message: fmt.Sprintf("Retrieved %d cost trends", len(trends)),
	})
}

// Analytics report endpoint
func (s *APIServer) handleAnalyticsReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	log.Printf(" Analytics report request from %s", r.RemoteAddr)

	// Run analytics (this would typically be cached or run periodically)
	report, err := s.runAnalytics()
	if err != nil {
		log.Printf(" Failed to generate analytics report: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to generate analytics report")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    report,
		Message: "Analytics report generated successfully",
	})
}

// Service insights endpoint
func (s *APIServer) handleServiceInsights(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	serviceName := r.URL.Query().Get("service")

	log.Printf(" Service insights request: service=%s", serviceName)

	// Get service insights
	insights, err := s.getServiceInsights(serviceName)
	if err != nil {
		log.Printf(" Failed to get service insights: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve service insights")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    insights,
		Message: fmt.Sprintf("Retrieved insights for %d services", len(insights)),
	})
}

// Helper methods for analytics integration

// getAnalyticsSpikes retrieves cost spikes (placeholder - would integrate with analytics service)
func (s *APIServer) getAnalyticsSpikes(startDate, endDate time.Time, severity string, limit int) ([]map[string]interface{}, error) {
	// This is a placeholder implementation
	// In a real system, this would call the analytics service or database
	spikes := []map[string]interface{}{
		{
			"detected_date":    "2025-12-25",
			"service_name":     "AmazonElastiCache",
			"spike_cost":       15.67,
			"baseline_cost":    5.23,
			"spike_multiplier": 3.0,
			"severity":         "high",
			"spike_reason":     "Cost increased by $10.44 (199.6%) from baseline",
		},
		{
			"detected_date":    "2025-12-24",
			"service_name":     "AmazonRedshift",
			"spike_cost":       8.45,
			"baseline_cost":    3.12,
			"spike_multiplier": 2.7,
			"severity":         "medium",
			"spike_reason":     "Cost increased by $5.33 (170.8%) from baseline",
		},
	}

	// Filter by severity if specified
	if severity != "" {
		var filtered []map[string]interface{}
		for _, spike := range spikes {
			if spike["severity"] == severity {
				filtered = append(filtered, spike)
			}
		}
		spikes = filtered
	}

	// Apply limit
	if limit > 0 && len(spikes) > limit {
		spikes = spikes[:limit]
	}

	return spikes, nil
}

// getAnalyticsTrends retrieves cost trends (placeholder)
func (s *APIServer) getAnalyticsTrends(startDate, endDate time.Time, serviceName string) ([]map[string]interface{}, error) {
	trends := []map[string]interface{}{
		{
			"service_name":        "AmazonElastiCache",
			"week_start_date":     "2025-12-23",
			"total_cost":          45.67,
			"avg_daily_cost":      6.52,
			"cost_change_percent": 15.3,
			"trend_direction":     "increasing",
		},
		{
			"service_name":        "AmazonRedshift",
			"week_start_date":     "2025-12-23",
			"total_cost":          28.34,
			"avg_daily_cost":      4.05,
			"cost_change_percent": -8.2,
			"trend_direction":     "decreasing",
		},
		{
			"service_name":        "AmazonEBS",
			"week_start_date":     "2025-12-23",
			"total_cost":          22.11,
			"avg_daily_cost":      3.16,
			"cost_change_percent": 2.1,
			"trend_direction":     "stable",
		},
	}

	// Filter by service if specified
	if serviceName != "" {
		var filtered []map[string]interface{}
		for _, trend := range trends {
			if trend["service_name"] == serviceName {
				filtered = append(filtered, trend)
			}
		}
		trends = filtered
	}

	return trends, nil
}

// runAnalytics generates a comprehensive analytics report (placeholder)
func (s *APIServer) runAnalytics() (map[string]interface{}, error) {
	return map[string]interface{}{
		"generated_at":    time.Now(),
		"analysis_period": "2025-12-12 to 2025-12-26",
		"summary": map[string]interface{}{
			"total_cost":                  156.78,
			"services_analyzed":           12,
			"spikes_detected":             3,
			"trends_identified":           8,
			"optimization_opportunities":  5,
			"potential_savings":           23.45,
			"cost_efficiency_score":       78.5,
		},
		"top_spikes": []map[string]interface{}{
			{
				"service_name":     "AmazonElastiCache",
				"spike_cost":       15.67,
				"spike_multiplier": 3.0,
				"severity":         "high",
			},
		},
		"optimization_opportunities": []map[string]interface{}{
			{
				"service_name":       "AmazonEC2",
				"opportunity_type":   "reserved_instances",
				"potential_savings":  12.34,
				"savings_percent":    25.0,
				"recommended_action": "Purchase Reserved Instances for predictable workloads",
			},
		},
		"recommendations": []string{
			"Set up cost alerts to detect future spikes early",
			"Implement identified cost optimization opportunities",
			"Review resource scaling policies for increasing cost trends",
		},
	}, nil
}

// getServiceInsights retrieves service-specific insights (placeholder)
func (s *APIServer) getServiceInsights(serviceName string) ([]map[string]interface{}, error) {
	insights := []map[string]interface{}{
		{
			"service_name":         "AmazonElastiCache",
			"total_cost":           45.67,
			"avg_daily_cost":       6.52,
			"cost_trend":           "increasing",
			"trend_percentage":     15.3,
			"spike_count":          2,
			"cost_variability":     0.34,
			"recommended_actions": []string{
				"Monitor cache hit rates and consider right-sizing instances",
				"High cost variability detected - consider implementing cost monitoring alerts",
			},
		},
		{
			"service_name":         "AmazonRedshift",
			"total_cost":           28.34,
			"avg_daily_cost":       4.05,
			"cost_trend":           "decreasing",
			"trend_percentage":     -8.2,
			"spike_count":          1,
			"cost_variability":     0.21,
			"recommended_actions": []string{
				"Cost patterns appear normal - continue monitoring",
			},
		},
	}

	// Filter by service if specified
	if serviceName != "" {
		var filtered []map[string]interface{}
		for _, insight := range insights {
			if insight["service_name"] == serviceName {
				filtered = append(filtered, insight)
			}
		}
		insights = filtered
	}

	return insights, nil
}

// Recommendation endpoints

// handleRecommendations handles GET /recommendations
func (s *APIServer) handleRecommendations(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	serviceName := r.URL.Query().Get("service")
	priority := r.URL.Query().Get("priority")
	status := r.URL.Query().Get("status")
	limitStr := r.URL.Query().Get("limit")

	// Default values
	if status == "" {
		status = "active"
	}
	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	log.Printf(" Recommendations request: service=%s, priority=%s, status=%s, limit=%d", 
		serviceName, priority, status, limit)

	// Get recommendations (placeholder - would integrate with recommendations service)
	recommendations, err := s.getRecommendations(serviceName, priority, status, limit)
	if err != nil {
		log.Printf(" Failed to get recommendations: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve recommendations")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    recommendations,
		Message: fmt.Sprintf("Retrieved %d recommendations", len(recommendations)),
	})
}

// handleFinOpsRecommendations handles GET /recommendations/finops
func (s *APIServer) handleFinOpsRecommendations(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	serviceName := r.URL.Query().Get("service")
	category := r.URL.Query().Get("category")
	limitStr := r.URL.Query().Get("limit")

	limit := 10
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}

	log.Printf(" FinOps recommendations request: service=%s, category=%s, limit=%d", 
		serviceName, category, limit)

	// Get FinOps recommendations (placeholder)
	recommendations, err := s.getFinOpsRecommendations(serviceName, category, limit)
	if err != nil {
		log.Printf(" Failed to get FinOps recommendations: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve FinOps recommendations")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    recommendations,
		Message: fmt.Sprintf("Retrieved %d FinOps recommendations", len(recommendations)),
	})
}

// handleRecommendationReport handles GET /recommendations/report
func (s *APIServer) handleRecommendationReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	log.Printf(" Recommendation report request from %s", r.RemoteAddr)

	// Generate recommendation report (placeholder)
	report, err := s.generateRecommendationReport()
	if err != nil {
		log.Printf(" Failed to generate recommendation report: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to generate recommendation report")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    report,
		Message: "Recommendation report generated successfully",
	})
}

// Helper methods for recommendations

// getRecommendations retrieves standard recommendations (placeholder)
func (s *APIServer) getRecommendations(serviceName, priority, status string, limit int) ([]map[string]interface{}, error) {
	recommendations := []map[string]interface{}{
		{
			"id":                   1,
			"recommendation_type":  "reserved_instances",
			"service_name":         "AmazonEC2",
			"title":                "Consider Reserved Instances for EC2",
			"description":          "Your EC2 costs suggest Reserved Instances could provide significant savings",
			"current_cost":         156.78,
			"potential_savings":    47.03,
			"savings_percent":      30.0,
			"confidence":           0.8,
			"priority":             "high",
			"category":             "cost_optimization",
			"estimated_effort":     "low",
			"time_to_implement":    "hours",
			"impact_area":          "long_term",
			"status":               "active",
			"created_at":           "2025-12-26T10:00:00Z",
		},
		{
			"id":                   2,
			"recommendation_type":  "storage_optimization",
			"service_name":         "AmazonS3",
			"title":                "Optimize S3 Storage Classes",
			"description":          "Implementing lifecycle policies could save up to 20% on S3 costs",
			"current_cost":         45.23,
			"potential_savings":    9.05,
			"savings_percent":      20.0,
			"confidence":           0.7,
			"priority":             "medium",
			"category":             "cost_optimization",
			"estimated_effort":     "low",
			"time_to_implement":    "hours",
			"impact_area":          "long_term",
			"status":               "active",
			"created_at":           "2025-12-26T10:00:00Z",
		},
		{
			"id":                   3,
			"recommendation_type":  "underutilized_resource",
			"service_name":         "AmazonElastiCache",
			"resource_id":          "cache-cluster-001",
			"title":                "Underutilized ElastiCache Resource",
			"description":          "Resource shows low utilization (25%) with 18 idle days out of 30",
			"current_cost":         28.45,
			"potential_savings":    7.11,
			"savings_percent":      25.0,
			"confidence":           0.9,
			"priority":             "high",
			"category":             "cost_optimization",
			"estimated_effort":     "low",
			"time_to_implement":    "hours",
			"impact_area":          "immediate",
			"status":               "active",
			"created_at":           "2025-12-26T10:00:00Z",
		},
		{
			"id":                   4,
			"recommendation_type":  "spot_instances",
			"service_name":         "AmazonEC2",
			"title":                "Consider Spot Instances for Fault-Tolerant Workloads",
			"description":          "Spot Instances can provide up to 60% savings for fault-tolerant workloads",
			"current_cost":         89.12,
			"potential_savings":    53.47,
			"savings_percent":      60.0,
			"confidence":           0.6,
			"priority":             "medium",
			"category":             "cost_optimization",
			"estimated_effort":     "medium",
			"time_to_implement":    "days",
			"impact_area":          "immediate",
			"status":               "active",
			"created_at":           "2025-12-26T10:00:00Z",
		},
		{
			"id":                   5,
			"recommendation_type":  "rds_reserved_instances",
			"service_name":         "AmazonRDS",
			"title":                "Consider RDS Reserved Instances",
			"description":          "Your RDS costs suggest Reserved Instances could provide 30% savings",
			"current_cost":         67.89,
			"potential_savings":    20.37,
			"savings_percent":      30.0,
			"confidence":           0.8,
			"priority":             "high",
			"category":             "cost_optimization",
			"estimated_effort":     "low",
			"time_to_implement":    "hours",
			"impact_area":          "long_term",
			"status":               "active",
			"created_at":           "2025-12-26T10:00:00Z",
		},
	}

	// Filter by service
	if serviceName != "" {
		var filtered []map[string]interface{}
		for _, rec := range recommendations {
			if rec["service_name"] == serviceName {
				filtered = append(filtered, rec)
			}
		}
		recommendations = filtered
	}

	// Filter by priority
	if priority != "" {
		var filtered []map[string]interface{}
		for _, rec := range recommendations {
			if rec["priority"] == priority {
				filtered = append(filtered, rec)
			}
		}
		recommendations = filtered
	}

	// Filter by status
	if status != "" {
		var filtered []map[string]interface{}
		for _, rec := range recommendations {
			if rec["status"] == status {
				filtered = append(filtered, rec)
			}
		}
		recommendations = filtered
	}

	// Apply limit
	if limit > 0 && len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	return recommendations, nil
}

// getFinOpsRecommendations retrieves FinOps recommendations (placeholder)
func (s *APIServer) getFinOpsRecommendations(serviceName, category string, limit int) ([]map[string]interface{}, error) {
	recommendations := []map[string]interface{}{
		{
			"id":                     1,
			"recommendation_type":    "cost_governance",
			"service_name":           "Multi-Service",
			"title":                  "Implement Cost Governance Framework",
			"description":            "Implementing a cost governance framework will help control and optimize cloud costs",
			"business_justification": "Cost governance ensures accountability and prevents cost overruns",
			"current_spend":          387.45,
			"projected_savings":      58.12,
			"roi":                    3.0,
			"payback_period":         "3-6 months",
			"finops_category":        "governance",
			"stakeholders":           []string{"finance", "engineering", "procurement"},
			"approval_required":      true,
			"status":                 "active",
			"created_at":             "2025-12-26T10:00:00Z",
		},
		{
			"id":                     2,
			"recommendation_type":    "cost_visibility",
			"service_name":           "Multi-Service",
			"title":                  "Enhance Cost Visibility and Reporting",
			"description":            "Implement comprehensive cost visibility tools for better insights",
			"business_justification": "Better cost visibility enables informed decision-making",
			"current_spend":          387.45,
			"projected_savings":      38.75,
			"roi":                    5.0,
			"payback_period":         "1-3 months",
			"finops_category":        "visibility",
			"stakeholders":           []string{"finance", "engineering", "management"},
			"approval_required":      false,
			"status":                 "active",
			"created_at":             "2025-12-26T10:00:00Z",
		},
		{
			"id":                     3,
			"recommendation_type":    "service_optimization",
			"service_name":           "AmazonEC2",
			"title":                  "Optimize AmazonEC2 Spending",
			"description":            "AmazonEC2 represents significant spend. Targeted optimization can reduce costs",
			"business_justification": "As a top spending service, optimizing EC2 will have immediate budget impact",
			"current_spend":          156.78,
			"projected_savings":      31.36,
			"roi":                    4.0,
			"payback_period":         "immediate",
			"finops_category":        "optimization",
			"stakeholders":           []string{"engineering", "finance"},
			"approval_required":      false,
			"status":                 "active",
			"created_at":             "2025-12-26T10:00:00Z",
		},
	}

	// Filter by service
	if serviceName != "" {
		var filtered []map[string]interface{}
		for _, rec := range recommendations {
			if rec["service_name"] == serviceName {
				filtered = append(filtered, rec)
			}
		}
		recommendations = filtered
	}

	// Filter by category
	if category != "" {
		var filtered []map[string]interface{}
		for _, rec := range recommendations {
			if rec["finops_category"] == category {
				filtered = append(filtered, rec)
			}
		}
		recommendations = filtered
	}

	// Apply limit
	if limit > 0 && len(recommendations) > limit {
		recommendations = recommendations[:limit]
	}

	return recommendations, nil
}

// generateRecommendationReport generates a comprehensive recommendation report (placeholder)
func (s *APIServer) generateRecommendationReport() (map[string]interface{}, error) {
	return map[string]interface{}{
		"generated_at":    time.Now(),
		"analysis_period": "2025-11-26 to 2025-12-26",
		"summary": map[string]interface{}{
			"total_recommendations":       15,
			"high_priority_count":         6,
			"medium_priority_count":       7,
			"low_priority_count":          2,
			"total_potential_savings":     187.23,
			"annualized_savings":          2246.76,
			"quick_wins":                  4,
			"long_term_initiatives":       3,
			"average_confidence":          0.75,
			"services_analyzed":           8,
		},
		"priority_matrix": map[string]interface{}{
			"high_impact_low_effort":  []string{"AmazonEC2-reserved_instances", "AmazonElastiCache-underutilized_resource"},
			"high_impact_high_effort": []string{"AmazonRedshift-data_warehouse_optimization"},
			"low_impact_low_effort":   []string{"AmazonS3-storage_optimization"},
			"low_impact_high_effort":  []string{},
		},
		"cost_projections": map[string]interface{}{
			"current_monthly_cost":   387.45,
			"projected_monthly_cost": 200.22,
			"monthly_savings":        187.23,
			"annual_savings":         2246.76,
			"implementation_cost":    224.68,
			"payback_period_months":  1,
			"roi":                    900.5,
			"confidence_level":       0.75,
		},
		"top_recommendations": []map[string]interface{}{
			{
				"title":             "Consider Reserved Instances for EC2",
				"service_name":      "AmazonEC2",
				"potential_savings": 47.03,
				"priority":          "high",
				"confidence":        0.8,
			},
			{
				"title":             "Underutilized ElastiCache Resource",
				"service_name":      "AmazonElastiCache",
				"potential_savings": 7.11,
				"priority":          "high",
				"confidence":        0.9,
			},
			{
				"title":             "Consider RDS Reserved Instances",
				"service_name":      "AmazonRDS",
				"potential_savings": 20.37,
				"priority":          "high",
				"confidence":        0.8,
			},
		},
	}, nil
}

// Forecasting endpoints

// handleForecast handles GET /forecast
func (s *APIServer) handleForecast(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	serviceName := r.URL.Query().Get("service")
	method := r.URL.Query().Get("method")
	horizonStr := r.URL.Query().Get("horizon")

	// Default values
	if method == "" {
		method = "linear_trend"
	}
	horizon := 60
	if horizonStr != "" {
		if h, err := strconv.Atoi(horizonStr); err == nil && h > 0 && h <= 1440 {
			horizon = h
		}
	}

	log.Printf("🔮 Forecast request: service=%s, method=%s, horizon=%d", 
		serviceName, method, horizon)

	// Get forecast (placeholder - would integrate with forecasting service)
	forecast, err := s.getForecast(serviceName, method, horizon)
	if err != nil {
		log.Printf(" Failed to get forecast: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve forecast")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    forecast,
		Message: fmt.Sprintf("Forecast generated for %s", serviceName),
	})
}

// handleComprehensiveForecast handles GET /forecast/comprehensive
func (s *APIServer) handleComprehensiveForecast(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	method := r.URL.Query().Get("method")
	horizonStr := r.URL.Query().Get("horizon")

	// Default values
	if method == "" {
		method = "linear_trend"
	}
	horizon := 60
	if horizonStr != "" {
		if h, err := strconv.Atoi(horizonStr); err == nil && h > 0 && h <= 1440 {
			horizon = h
		}
	}

	log.Printf("🔮 Comprehensive forecast request: method=%s, horizon=%d", method, horizon)

	// Generate comprehensive forecast (placeholder)
	forecast, err := s.getComprehensiveForecast(method, horizon)
	if err != nil {
		log.Printf(" Failed to generate comprehensive forecast: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to generate comprehensive forecast")
		return
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    forecast,
		Message: "Comprehensive forecast generated successfully",
	})
}

// Helper methods for forecasting

// getForecast retrieves forecast for a specific service (placeholder)
func (s *APIServer) getForecast(serviceName, method string, horizon int) (map[string]interface{}, error) {
	// This is a placeholder implementation
	// In a real system, this would call the forecasting service
	
	if serviceName == "" {
		serviceName = "AmazonEC2" // Default for demo
	}

	// Simulate forecast data
	forecast := map[string]interface{}{
		"service_name":               serviceName,
		"forecast_method":            method,
		"generated_at":               time.Now(),
		"forecast_horizon_minutes":   horizon,
		"confidence_level":           0.95,
		"current_value":              67.45,
		"predicted_change":           3.21,
		"predicted_change_percent":   4.8,
		"trend_direction":            "increasing",
		"model_accuracy":             0.847,
		"mean_absolute_error":        2.34,
		"root_mean_square_error":     3.12,
		"data_points_used":           14,
		"forecast_points": []map[string]interface{}{
			{
				"timestamp":        time.Now().Add(1 * time.Minute),
				"predicted_value":  67.50,
				"confidence_lower": 65.20,
				"confidence_upper": 69.80,
				"confidence_level": 0.95,
			},
			{
				"timestamp":        time.Now().Add(5 * time.Minute),
				"predicted_value":  67.75,
				"confidence_lower": 65.40,
				"confidence_upper": 70.10,
				"confidence_level": 0.95,
			},
			{
				"timestamp":        time.Now().Add(15 * time.Minute),
				"predicted_value":  68.25,
				"confidence_lower": 65.80,
				"confidence_upper": 70.70,
				"confidence_level": 0.95,
			},
			{
				"timestamp":        time.Now().Add(30 * time.Minute),
				"predicted_value":  69.00,
				"confidence_lower": 66.40,
				"confidence_upper": 71.60,
				"confidence_level": 0.95,
			},
			{
				"timestamp":        time.Now().Add(60 * time.Minute),
				"predicted_value":  70.66,
				"confidence_lower": 67.80,
				"confidence_upper": 73.52,
				"confidence_level": 0.95,
			},
		},
		"model_parameters": map[string]interface{}{
			"slope":         0.053,
			"intercept":     67.12,
			"residual_std":  1.45,
		},
	}

	return forecast, nil
}

// getComprehensiveForecast generates comprehensive forecast for all services (placeholder)
func (s *APIServer) getComprehensiveForecast(method string, horizon int) (map[string]interface{}, error) {
	// Simulate comprehensive forecast data
	forecast := map[string]interface{}{
		"generated_at":               time.Now(),
		"forecast_horizon_minutes":   horizon,
		"total_services":             8,
		"current_total_cost":         387.45,
		"predicted_total_cost":       402.18,
		"total_cost_change":          14.73,
		"total_cost_change_percent":  3.8,
		"forecast_method":            method,
		"confidence_level":           0.95,
		"data_quality_score":         0.85,
		
		"service_forecasts": []map[string]interface{}{
			{
				"service_name":         "AmazonEC2",
				"current_daily_cost":   67.45,
				"predicted_daily_cost": 70.66,
				"cost_change":          3.21,
				"cost_change_percent":  4.8,
				"confidence_level":     0.95,
				"trend_direction":      "increasing",
			},
			{
				"service_name":         "AmazonRDS",
				"current_daily_cost":   45.23,
				"predicted_daily_cost": 47.89,
				"cost_change":          2.66,
				"cost_change_percent":  5.9,
				"confidence_level":     0.95,
				"trend_direction":      "increasing",
			},
			{
				"service_name":         "AmazonS3",
				"current_daily_cost":   28.67,
				"predicted_daily_cost": 26.45,
				"cost_change":          -2.22,
				"cost_change_percent":  -7.7,
				"confidence_level":     0.95,
				"trend_direction":      "decreasing",
			},
			{
				"service_name":         "AmazonElastiCache",
				"current_daily_cost":   15.34,
				"predicted_daily_cost": 16.12,
				"cost_change":          0.78,
				"cost_change_percent":  5.1,
				"confidence_level":     0.95,
				"trend_direction":      "increasing",
			},
		},
		
		"top_increasing_services": []string{"AmazonRDS", "AmazonEC2", "AmazonElastiCache"},
		"top_decreasing_services": []string{"AmazonS3"},
		
		"cost_alerts": []string{
			"Significant cost increase predicted for AmazonRDS: 5.9%",
			"Total cost increase predicted: 3.8%",
		},
		
		"insights": []string{
			"Services with increasing costs: AmazonEC2, AmazonRDS, AmazonElastiCache",
			"AmazonS3 showing cost reduction trend",
			"Overall upward cost trend detected across 75% of services",
		},
		
		"summary": map[string]interface{}{
			"trending_up_services":   6,
			"trending_down_services": 1,
			"stable_services":        1,
			"high_confidence_forecasts": 7,
			"data_quality_issues":    0,
		},
	}

	return forecast, nil
}

// Automation endpoints

// handleAutomationShutdown handles POST /automation/shutdown
func (s *APIServer) handleAutomationShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	log.Printf("🌙 Automation shutdown request from %s", r.RemoteAddr)

	// This is a placeholder implementation
	// In a real system, this would call the autoscaler service
	response := map[string]interface{}{
		"job_id":           "shutdown-" + fmt.Sprintf("%d", time.Now().Unix()),
		"execution_time":   time.Now(),
		"dry_run":          true,
		"environment":      "dev",
		"resources_found":  3,
		"resources_stopped": 0, // Dry run
		"estimated_savings": 45.67,
		"actions": []map[string]interface{}{
			{
				"resource_type": "ec2",
				"resource_id":   "i-1234567890abcdef0",
				"action":        "stop",
				"status":        "dry_run",
				"cost_per_hour": 0.096,
			},
			{
				"resource_type": "rds",
				"resource_id":   "mydb-instance",
				"action":        "stop",
				"status":        "dry_run",
				"cost_per_hour": 0.145,
			},
		},
		"summary": "Shutdown automation completed in dry run mode",
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    response,
		Message: "Shutdown automation completed (dry run)",
	})
}

// handleAutomationStartup handles POST /automation/startup
func (s *APIServer) handleAutomationStartup(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	log.Printf("🌅 Automation startup request from %s", r.RemoteAddr)

	// This is a placeholder implementation
	response := map[string]interface{}{
		"job_id":            "startup-" + fmt.Sprintf("%d", time.Now().Unix()),
		"execution_time":    time.Now(),
		"dry_run":           true,
		"environment":       "dev",
		"resources_found":   3,
		"resources_started": 0, // Dry run
		"actions": []map[string]interface{}{
			{
				"resource_type": "ec2",
				"resource_id":   "i-1234567890abcdef0",
				"action":        "start",
				"status":        "dry_run",
			},
			{
				"resource_type": "rds",
				"resource_id":   "mydb-instance",
				"action":        "start",
				"status":        "dry_run",
			},
		},
		"summary": "Startup automation completed in dry run mode",
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    response,
		Message: "Startup automation completed (dry run)",
	})
}

// handleAutomationStatus handles GET /automation/status
func (s *APIServer) handleAutomationStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	log.Printf(" Automation status request from %s", r.RemoteAddr)

	// This is a placeholder implementation
	status := map[string]interface{}{
		"report_date":       time.Now().Format("2006-01-02"),
		"environment":       "dev",
		"dry_run_mode":      true,
		"total_actions":     12,
		"successful_actions": 12,
		"failed_actions":    0,
		"estimated_savings": 156.78,
		"actual_savings":    0.0, // Dry run mode
		"resources_managed": map[string]interface{}{
			"ec2_instances": 5,
			"rds_instances": 2,
			"total":         7,
		},
		"last_shutdown": "2025-12-25T22:00:00Z",
		"last_startup":  "2025-12-26T08:00:00Z",
		"next_shutdown": "2025-12-26T22:00:00Z",
		"next_startup":  "2025-12-27T08:00:00Z",
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    status,
		Message: "Automation status retrieved successfully",
	})
}

// handleAutomationHistory handles GET /automation/history
func (s *APIServer) handleAutomationHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	daysStr := r.URL.Query().Get("days")
	days := 7 // Default to 7 days
	if daysStr != "" {
		if d, err := strconv.Atoi(daysStr); err == nil && d > 0 && d <= 30 {
			days = d
		}
	}

	log.Printf(" Automation history request: %d days from %s", days, r.RemoteAddr)

	// This is a placeholder implementation
	history := []map[string]interface{}{
		{
			"date":              "2025-12-26",
			"shutdown_time":     "22:00:00",
			"startup_time":      "08:00:00",
			"resources_stopped": 7,
			"resources_started": 7,
			"estimated_savings": 23.45,
			"status":            "completed",
		},
		{
			"date":              "2025-12-25",
			"shutdown_time":     "22:00:00",
			"startup_time":      "08:00:00",
			"resources_stopped": 6,
			"resources_started": 6,
			"estimated_savings": 21.34,
			"status":            "completed",
		},
		{
			"date":              "2025-12-24",
			"shutdown_time":     "22:00:00",
			"startup_time":      "08:00:00",
			"resources_stopped": 8,
			"resources_started": 8,
			"estimated_savings": 25.67,
			"status":            "completed",
		},
	}

	// Filter by days requested
	if days < len(history) {
		history = history[:days]
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    history,
		Message: fmt.Sprintf("Retrieved %d days of automation history", len(history)),
	})
}

// handleAutomationActions handles GET /automation/actions
func (s *APIServer) handleAutomationActions(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	limitStr := r.URL.Query().Get("limit")
	limit := 20 // Default limit
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	log.Printf(" Automation actions request: limit=%d from %s", limit, r.RemoteAddr)

	// This is a placeholder implementation
	actions := []map[string]interface{}{
		{
			"id":             1,
			"execution_time": "2025-12-26T22:00:00Z",
			"job_type":       "shutdown",
			"resource_type":  "ec2",
			"resource_id":    "i-1234567890abcdef0",
			"action":         "stop",
			"status":         "completed",
			"dry_run":        true,
			"cost_per_hour":  0.096,
			"estimated_savings": 0.96,
		},
		{
			"id":             2,
			"execution_time": "2025-12-26T22:00:00Z",
			"job_type":       "shutdown",
			"resource_type":  "rds",
			"resource_id":    "mydb-instance",
			"action":         "stop",
			"status":         "completed",
			"dry_run":        true,
			"cost_per_hour":  0.145,
			"estimated_savings": 1.45,
		},
		{
			"id":             3,
			"execution_time": "2025-12-26T08:00:00Z",
			"job_type":       "startup",
			"resource_type":  "ec2",
			"resource_id":    "i-1234567890abcdef0",
			"action":         "start",
			"status":         "completed",
			"dry_run":        true,
			"cost_per_hour":  0.096,
		},
		{
			"id":             4,
			"execution_time": "2025-12-26T08:00:00Z",
			"job_type":       "startup",
			"resource_type":  "rds",
			"resource_id":    "mydb-instance",
			"action":         "start",
			"status":         "completed",
			"dry_run":        true,
			"cost_per_hour":  0.145,
		},
	}

	// Apply limit
	if limit > 0 && len(actions) > limit {
		actions = actions[:limit]
	}

	s.writeJSON(w, APIResponse{
		Success: true,
		Data:    actions,
		Message: fmt.Sprintf("Retrieved %d recent automation actions", len(actions)),
	})
}

// Helper methods
func (s *APIServer) writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf(" Failed to encode JSON: %v", err)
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
		log.Printf(" Failed to encode error JSON: %v", err)
	}
}
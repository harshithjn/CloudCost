package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	// Parse command line flags
	var (
		serverFlag       = flag.Bool("server", false, "Start HTTP server")
		statusFlag       = flag.Bool("status", false, "Show system status")
		healthCheckFlag  = flag.Bool("health-check", false, "Perform health checks")
		metricsReportFlag = flag.Bool("metrics-report", false, "Generate metrics report")
		testAlertsFlag   = flag.Bool("test-alerts", false, "Test alert configuration")
		validateConfigFlag = flag.Bool("validate-config", false, "Validate configuration")
		testConnectivityFlag = flag.Bool("test-connectivity", false, "Test service connectivity")
		verboseFlag      = flag.Bool("verbose", false, "Verbose output")
		helpFlag         = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *helpFlag {
		showHelp()
		return
	}

	// Load configuration
	config := LoadConfig()
	if err := config.Validate(); err != nil {
		log.Fatalf(" Configuration error: %v", err)
	}

	// Connect to database
	db, err := NewDatabaseService(config.PostgresDSN())
	if err != nil {
		log.Fatalf(" Database connection failed: %v", err)
	}
	defer db.Close()

	// Create monitoring engine
	monitoring := NewMonitoringEngine(config, db)

	// Execute based on flags
	switch {
	case *validateConfigFlag:
		validateConfiguration(config)
	case *testConnectivityFlag:
		testConnectivity(config, db, *verboseFlag)
	case *healthCheckFlag:
		performHealthChecks(monitoring, *verboseFlag)
	case *statusFlag:
		showSystemStatus(monitoring, *verboseFlag)
	case *metricsReportFlag:
		generateMetricsReport(monitoring, db)
	case *testAlertsFlag:
		testAlerts(monitoring)
	case *serverFlag:
		startServer(config, db, monitoring)
	default:
		fmt.Println("Use -help to see available commands")
		os.Exit(1)
	}
}

// validateConfiguration validates the configuration
func validateConfiguration(config *Config) {
	log.Println(" Validating configuration...")

	// Check basic configuration
	if err := config.Validate(); err != nil {
		log.Printf(" Configuration validation failed: %v", err)
		os.Exit(1)
	}

	// Check service configurations
	enabledServices := 0
	for name, service := range config.Services {
		if service.Enabled {
			enabledServices++
			log.Printf(" Service %s: %s:%d%s", name, service.Host, service.Port, service.HealthPath)
		} else {
			log.Printf("⏸ Service %s: disabled", name)
		}
	}

	log.Printf(" Configuration valid: %d services enabled", enabledServices)
	log.Printf(" Metrics interval: %v", config.MetricsInterval)
	log.Printf("⏱ Health check timeout: %v", config.HealthCheckTimeout)
	log.Printf("📝 Log level: %s", config.LogLevel)
	
	if config.AlertWebhookURL != "" {
		log.Printf("🔔 Alert webhook configured: %s", config.AlertWebhookURL)
	} else {
		log.Printf(" No alert webhook configured")
	}
}

// testConnectivity tests connectivity to all services
func testConnectivity(config *Config, db *DatabaseService, verbose bool) {
	log.Println(" Testing connectivity...")

	// Test database connectivity
	if connected, status := db.HealthCheck(); connected {
		log.Printf(" Database: %s", status)
	} else {
		log.Printf(" Database: %s", status)
	}

	// Test service connectivity
	client := &http.Client{Timeout: config.HealthCheckTimeout}
	
	for name, service := range config.Services {
		if !service.Enabled {
			if verbose {
				log.Printf("⏸ Service %s: disabled", name)
			}
			continue
		}

		healthURL := config.ServiceHealthURL(name)
		startTime := time.Now()
		
		resp, err := client.Get(healthURL)
		responseTime := time.Since(startTime)
		
		if err != nil {
			log.Printf(" Service %s: %v (response time: %v)", name, err, responseTime)
			continue
		}
		resp.Body.Close()

		if resp.StatusCode == http.StatusOK {
			log.Printf(" Service %s: healthy (response time: %v)", name, responseTime)
		} else {
			log.Printf(" Service %s: HTTP %d (response time: %v)", name, resp.StatusCode, responseTime)
		}
	}

	log.Println(" Connectivity test completed")
}

// performHealthChecks performs health checks on all services
func performHealthChecks(monitoring *MonitoringEngine, verbose bool) {
	log.Println(" Performing health checks...")

	// Start monitoring temporarily to perform checks
	monitoring.Start()
	defer monitoring.Stop()

	// Wait for initial health checks to complete
	time.Sleep(2 * time.Second)

	// Get system status
	status := monitoring.GetSystemStatus()

	log.Printf(" System Status: %s", strings.ToUpper(status.Status))
	log.Printf(" Services: %d total, %d healthy, %d unhealthy", 
		status.TotalServices, status.HealthyServices, status.UnhealthyServices)

	if verbose {
		for serviceName, health := range status.Services {
			statusIcon := ""
			if health.Status == "healthy" {
				statusIcon = ""
			} else if health.Status == "unknown" {
				statusIcon = "❓"
			}

			log.Printf("%s %s: %s (response time: %v)", 
				statusIcon, serviceName, health.Status, health.ResponseTime)
			
			if health.ErrorMessage != "" {
				log.Printf("   Error: %s", health.ErrorMessage)
			}
			if health.Version != "" {
				log.Printf("   Version: %s", health.Version)
			}
		}
	}

	log.Println(" Health checks completed")
}

// showSystemStatus shows detailed system status
func showSystemStatus(monitoring *MonitoringEngine, verbose bool) {
	log.Println(" Retrieving system status...")

	// Start monitoring temporarily
	monitoring.Start()
	defer monitoring.Stop()

	// Wait for metrics collection
	time.Sleep(3 * time.Second)

	status := monitoring.GetSystemStatus()

	// Display system overview
	fmt.Printf("\n🖥  SYSTEM STATUS: %s\n", strings.ToUpper(status.Status))
	fmt.Printf("⏰ Timestamp: %s\n", status.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf(" Services: %d total, %d healthy, %d unhealthy\n\n", 
		status.TotalServices, status.HealthyServices, status.UnhealthyServices)

	// Display service health
	fmt.Println(" SERVICE HEALTH:")
	fmt.Printf("%-20s %-12s %-15s %s\n", "SERVICE", "STATUS", "RESPONSE TIME", "VERSION")
	fmt.Println(strings.Repeat("-", 70))
	
	for serviceName, health := range status.Services {
		statusDisplay := health.Status
		if health.Status == "healthy" {
			statusDisplay = " " + health.Status
		} else if health.Status == "unhealthy" {
			statusDisplay = " " + health.Status
		} else {
			statusDisplay = "❓ " + health.Status
		}

		fmt.Printf("%-20s %-12s %-15s %s\n", 
			serviceName, statusDisplay, health.ResponseTime, health.Version)
		
		if verbose && health.ErrorMessage != "" {
			fmt.Printf("%-20s Error: %s\n", "", health.ErrorMessage)
		}
	}

	// Display system metrics
	fmt.Printf("\n SYSTEM METRICS:\n")
	fmt.Printf("CPU Usage:    %.1f%%\n", status.SystemMetrics.CPUUsagePercent)
	fmt.Printf("Memory Usage: %.1f%%\n", status.SystemMetrics.MemoryUsagePercent)
	fmt.Printf("Disk Usage:   %.1f%%\n", status.SystemMetrics.DiskUsagePercent)
	fmt.Printf("Load Average: %.2f\n", status.SystemMetrics.LoadAverage)
	fmt.Printf("Uptime:       %d seconds\n", status.SystemMetrics.Uptime)

	if verbose {
		fmt.Printf("Network In:   %d bytes\n", status.SystemMetrics.NetworkBytesIn)
		fmt.Printf("Network Out:  %d bytes\n", status.SystemMetrics.NetworkBytesOut)
	}

	fmt.Println()
}

// generateMetricsReport generates a comprehensive metrics report
func generateMetricsReport(monitoring *MonitoringEngine, db *DatabaseService) {
	log.Println(" Generating metrics report...")

	// Start monitoring temporarily
	monitoring.Start()
	defer monitoring.Stop()

	// Wait for metrics collection
	time.Sleep(5 * time.Second)

	// Get dashboard data
	dashboardData := monitoring.GetDashboardData()

	// Get recent metrics
	since := time.Now().Add(-24 * time.Hour)
	recentMetrics, _ := db.GetMetrics("", "", since, 100)

	// Get active alerts
	activeAlerts, _ := db.GetActiveAlerts()

	// Create comprehensive report
	report := MetricsReport{
		GeneratedAt:     time.Now(),
		ReportPeriod:    "Last 24 hours",
		SystemStatus:    dashboardData.SystemStatus,
		BusinessMetrics: dashboardData.BusinessMetrics,
		ActiveAlerts:    activeAlerts,
		Recommendations: generateRecommendations(dashboardData),
	}

	// Display report
	fmt.Printf("\n CLOUDCOST OBSERVABILITY REPORT\n")
	fmt.Printf("Generated: %s\n", report.GeneratedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Period: %s\n\n", report.ReportPeriod)

	// System Status
	fmt.Printf("🖥  SYSTEM STATUS: %s\n", strings.ToUpper(report.SystemStatus.Status))
	fmt.Printf("Services: %d total, %d healthy, %d unhealthy\n\n", 
		report.SystemStatus.TotalServices, 
		report.SystemStatus.HealthyServices, 
		report.SystemStatus.UnhealthyServices)

	// Business Metrics
	fmt.Printf("💼 BUSINESS METRICS:\n")
	fmt.Printf("Total Cost Analyzed:         $%.2f\n", report.BusinessMetrics.TotalCostAnalyzed)
	fmt.Printf("Recommendations Generated:   %d\n", report.BusinessMetrics.RecommendationsGenerated)
	fmt.Printf("Automation Savings:          $%.2f\n", report.BusinessMetrics.AutomationSavings)
	fmt.Printf("Forecast Accuracy:           %.1f%%\n", report.BusinessMetrics.ForecastAccuracy)
	fmt.Printf("Data Processing Rate:        %.1f MB/hour\n", report.BusinessMetrics.DataProcessingRate)
	fmt.Printf("User Satisfaction Score:     %.1f/5.0\n\n", report.BusinessMetrics.UserSatisfactionScore)

	// Active Alerts
	if len(report.ActiveAlerts) > 0 {
		fmt.Printf("🚨 ACTIVE ALERTS (%d):\n", len(report.ActiveAlerts))
		for _, alert := range report.ActiveAlerts {
			fmt.Printf("- %s (%s): %s\n", alert.Name, alert.Severity, alert.Description)
		}
		fmt.Println()
	} else {
		fmt.Printf(" No active alerts\n\n")
	}

	// Recent Metrics Summary
	if len(recentMetrics) > 0 {
		fmt.Printf(" RECENT METRICS (%d collected):\n", len(recentMetrics))
		
		// Group metrics by service
		serviceMetrics := make(map[string]int)
		for _, metric := range recentMetrics {
			serviceMetrics[metric.ServiceName]++
		}
		
		for service, count := range serviceMetrics {
			fmt.Printf("- %s: %d metrics\n", service, count)
		}
		fmt.Println()
	}

	// Recommendations
	if len(report.Recommendations) > 0 {
		fmt.Printf(" RECOMMENDATIONS:\n")
		for i, rec := range report.Recommendations {
			fmt.Printf("%d. %s\n", i+1, rec)
		}
		fmt.Println()
	}

	log.Println(" Metrics report generated")
}

// generateRecommendations generates recommendations based on dashboard data
func generateRecommendations(data DashboardData) []string {
	var recommendations []string

	// Check system status
	if data.SystemStatus.Status == "unhealthy" {
		recommendations = append(recommendations, "Investigate unhealthy services immediately")
	} else if data.SystemStatus.Status == "degraded" {
		recommendations = append(recommendations, "Monitor degraded services and consider scaling")
	}

	// Check active alerts
	if len(data.ActiveAlerts) > 0 {
		recommendations = append(recommendations, fmt.Sprintf("Address %d active alerts", len(data.ActiveAlerts)))
	}

	// Check business metrics
	if data.BusinessMetrics.ForecastAccuracy < 80 && data.BusinessMetrics.ForecastAccuracy > 0 {
		recommendations = append(recommendations, "Review forecasting models to improve accuracy")
	}

	if data.BusinessMetrics.AutomationSavings < 5000 {
		recommendations = append(recommendations, "Explore additional automation opportunities")
	}

	// Check uptime
	for service, uptime := range data.Uptime {
		if uptime < 99.0 {
			recommendations = append(recommendations, fmt.Sprintf("Improve reliability for %s service (%.1f%% uptime)", service, uptime))
		}
	}

	if len(recommendations) == 0 {
		recommendations = append(recommendations, "System is operating normally - continue monitoring")
	}

	return recommendations
}

// testAlerts tests the alert configuration
func testAlerts(monitoring *MonitoringEngine) {
	log.Println("🚨 Testing alert configuration...")

	// Start monitoring temporarily
	monitoring.Start()
	defer monitoring.Stop()

	// Test alert notification
	if err := monitoring.alerting.TestAlert(); err != nil {
		log.Printf(" Alert test failed: %v", err)
	} else {
		log.Println(" Test alert sent successfully")
	}

	// Show alert statistics
	stats := monitoring.alerting.GetAlertStats()
	log.Printf(" Alert Statistics:")
	log.Printf("   Active alerts: %v", stats["active_alerts"])
	log.Printf("   Total rules: %v", stats["total_rules"])
	log.Printf("   Enabled rules: %v", stats["enabled_rules"])
	log.Printf("   Webhook configured: %v", stats["webhook_configured"])

	log.Println(" Alert test completed")
}

// startServer starts the HTTP server
func startServer(config *Config, db *DatabaseService, monitoring *MonitoringEngine) {
	log.Printf(" Starting observability server on port %d", config.Port)

	// Start monitoring engine
	monitoring.Start()
	defer monitoring.Stop()

	// Create API server
	server := NewAPIServer(config, db, monitoring)
	mux := server.SetupRoutes()

	log.Printf(" Server running at http://localhost:%d", config.Port)
	log.Printf("📖 API endpoints:")
	log.Printf("  GET  /health                    - Service health check")
	log.Printf("  GET  /status                    - Overall system status")
	log.Printf("  GET  /services                  - List monitored services")
	log.Printf("  GET  /services/{service}/health - Specific service health")
	log.Printf("  GET  /metrics                   - Prometheus-style metrics")
	log.Printf("  GET  /metrics/system            - System resource metrics")
	log.Printf("  GET  /metrics/business          - Business KPI metrics")
	log.Printf("  GET  /alerts                    - List active alerts")
	log.Printf("  POST /alerts/test               - Test alert configuration")
	log.Printf("  GET  /logs                      - Query logs")
	log.Printf("  GET  /dashboard                 - Dashboard data")

	if err := http.ListenAndServe(fmt.Sprintf(":%d", config.Port), mux); err != nil {
		log.Fatalf(" Server failed to start: %v", err)
	}
}

// showHelp displays help information
func showHelp() {
	fmt.Println("CloudCost Observability Service")
	fmt.Println("===============================")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  go run . [OPTIONS]")
	fmt.Println()
	fmt.Println("OPTIONS:")
	fmt.Println("  -server              Start HTTP server")
	fmt.Println("  -status              Show system status")
	fmt.Println("  -health-check        Perform health checks")
	fmt.Println("  -metrics-report      Generate metrics report")
	fmt.Println("  -test-alerts         Test alert configuration")
	fmt.Println("  -validate-config     Validate configuration")
	fmt.Println("  -test-connectivity   Test service connectivity")
	fmt.Println("  -verbose             Verbose output")
	fmt.Println("  -help                Show this help")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  # Start the observability server")
	fmt.Println("  go run . -server")
	fmt.Println()
	fmt.Println("  # Check system status")
	fmt.Println("  go run . -status")
	fmt.Println()
	fmt.Println("  # Generate comprehensive report")
	fmt.Println("  go run . -metrics-report")
	fmt.Println()
	fmt.Println("  # Test all service connectivity")
	fmt.Println("  go run . -test-connectivity -verbose")
	fmt.Println()
	fmt.Println("  # Test alert configuration")
	fmt.Println("  go run . -test-alerts")
	fmt.Println()
	fmt.Println("ENVIRONMENT VARIABLES:")
	fmt.Println("  OBSERVABILITY_PORT       HTTP server port (default: 9090)")
	fmt.Println("  METRICS_INTERVAL         Metrics collection interval (default: 30s)")
	fmt.Println("  HEALTH_CHECK_TIMEOUT     Health check timeout (default: 5s)")
	fmt.Println("  LOG_LEVEL                Logging level (default: info)")
	fmt.Println("  ALERT_WEBHOOK_URL        Webhook URL for alerts")
	fmt.Println("  POSTGRES_HOST            PostgreSQL host (default: localhost)")
	fmt.Println("  POSTGRES_PORT            PostgreSQL port (default: 5433)")
	fmt.Println("  POSTGRES_PASSWORD        PostgreSQL password (required)")
	fmt.Println()
	fmt.Println("SERVICE DISCOVERY:")
	fmt.Println("  The observability service automatically discovers and monitors:")
	fmt.Println("  - API Service (port 8080)")
	fmt.Println("  - Analytics Service (port 8081)")
	fmt.Println("  - Recommendations Service (port 8082)")
	fmt.Println("  - Forecasting Service (port 8000)")
	fmt.Println("  - Autoscaler Service (port 8083)")
	fmt.Println()
	fmt.Println("For more information, see the README.md file.")
}

// APIServer handles HTTP requests for the observability service
type APIServer struct {
	config     *Config
	db         *DatabaseService
	monitoring *MonitoringEngine
}

// NewAPIServer creates a new API server
func NewAPIServer(config *Config, db *DatabaseService, monitoring *MonitoringEngine) *APIServer {
	return &APIServer{
		config:     config,
		db:         db,
		monitoring: monitoring,
	}
}

// SetupRoutes configures HTTP routes
func (s *APIServer) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// Health and status endpoints
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/status", s.handleStatus)
	mux.HandleFunc("/services", s.handleServices)
	mux.HandleFunc("/services/", s.handleServiceHealth)

	// Metrics endpoints
	mux.HandleFunc("/metrics", s.handleMetrics)
	mux.HandleFunc("/metrics/system", s.handleSystemMetrics)
	mux.HandleFunc("/metrics/business", s.handleBusinessMetrics)

	// Alert endpoints
	mux.HandleFunc("/alerts", s.handleAlerts)
	mux.HandleFunc("/alerts/test", s.handleTestAlert)
	mux.HandleFunc("/alerts/history", s.handleAlertHistory)

	// Log endpoints
	mux.HandleFunc("/logs", s.handleLogs)
	mux.HandleFunc("/logs/services/", s.handleServiceLogs)
	mux.HandleFunc("/logs/errors", s.handleErrorLogs)

	// Dashboard endpoint
	mux.HandleFunc("/dashboard", s.handleDashboard)

	return s.addCORSMiddleware(mux)
}

// addCORSMiddleware adds CORS headers
func (s *APIServer) addCORSMiddleware(next *http.ServeMux) *http.ServeMux {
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
	dbConnected, dbStatus := s.db.HealthCheck()

	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"version":   "1.0.0",
		"database": map[string]interface{}{
			"connected": dbConnected,
			"status":    dbStatus,
		},
		"monitoring": map[string]interface{}{
			"enabled":          true,
			"services_monitored": len(s.config.Services),
		},
	}

	if !dbConnected {
		health["status"] = "unhealthy"
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	s.writeJSON(w, APIResponse{
		Success:   dbConnected,
		Data:      health,
		Timestamp: time.Now(),
	})
}

// System status endpoint
func (s *APIServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	status := s.monitoring.GetSystemStatus()

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      status,
		Message:   "System status retrieved successfully",
		Timestamp: time.Now(),
	})
}

// Services list endpoint
func (s *APIServer) handleServices(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	services := make([]map[string]interface{}, 0)
	
	for name, config := range s.config.Services {
		health, exists := s.monitoring.GetServiceHealth(name)
		
		service := map[string]interface{}{
			"name":    name,
			"host":    config.Host,
			"port":    config.Port,
			"enabled": config.Enabled,
			"status":  "unknown",
		}
		
		if exists {
			service["status"] = health.Status
			service["last_checked"] = health.LastChecked
			service["response_time"] = health.ResponseTime
			service["version"] = health.Version
		}
		
		services = append(services, service)
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      services,
		Message:   fmt.Sprintf("Retrieved %d services", len(services)),
		Timestamp: time.Now(),
	})
}

// Service health endpoint
func (s *APIServer) handleServiceHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract service name from URL path
	path := strings.TrimPrefix(r.URL.Path, "/services/")
	serviceName := strings.TrimSuffix(path, "/health")

	if serviceName == "" {
		s.writeError(w, http.StatusBadRequest, "Service name is required")
		return
	}

	health, exists := s.monitoring.GetServiceHealth(serviceName)
	if !exists {
		s.writeError(w, http.StatusNotFound, "Service not found")
		return
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      health,
		Message:   fmt.Sprintf("Health status for %s", serviceName),
		Timestamp: time.Now(),
	})
}

// Metrics endpoint (Prometheus-style)
func (s *APIServer) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Get recent metrics
	since := time.Now().Add(-1 * time.Hour)
	metrics, err := s.db.GetMetrics("", "", since, 1000)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve metrics")
		return
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      metrics,
		Message:   fmt.Sprintf("Retrieved %d metrics", len(metrics)),
		Timestamp: time.Now(),
	})
}

// System metrics endpoint
func (s *APIServer) handleSystemMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	systemMetrics, err := s.db.GetLatestSystemMetrics()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve system metrics")
		return
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      systemMetrics,
		Message:   "System metrics retrieved successfully",
		Timestamp: time.Now(),
	})
}

// Business metrics endpoint
func (s *APIServer) handleBusinessMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	businessMetrics, err := s.db.GetLatestBusinessMetrics()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve business metrics")
		return
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      businessMetrics,
		Message:   "Business metrics retrieved successfully",
		Timestamp: time.Now(),
	})
}

// Alerts endpoint
func (s *APIServer) handleAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	alerts, err := s.db.GetActiveAlerts()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve alerts")
		return
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      alerts,
		Message:   fmt.Sprintf("Retrieved %d active alerts", len(alerts)),
		Timestamp: time.Now(),
	})
}

// Test alert endpoint
func (s *APIServer) handleTestAlert(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if err := s.monitoring.alerting.TestAlert(); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to send test alert: %v", err))
		return
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Message:   "Test alert sent successfully",
		Timestamp: time.Now(),
	})
}

// Alert history endpoint
func (s *APIServer) handleAlertHistory(w http.ResponseWriter, r *http.Request) {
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

	// This would typically query historical alerts
	// For now, return placeholder data
	history := []map[string]interface{}{
		{
			"date":         time.Now().AddDate(0, 0, -1).Format("2006-01-02"),
			"total_alerts": 3,
			"critical":     1,
			"warning":      2,
			"info":         0,
		},
		{
			"date":         time.Now().AddDate(0, 0, -2).Format("2006-01-02"),
			"total_alerts": 1,
			"critical":     0,
			"warning":      1,
			"info":         0,
		},
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      history,
		Message:   fmt.Sprintf("Retrieved %d days of alert history", days),
		Timestamp: time.Now(),
	})
}

// Logs endpoint
func (s *APIServer) handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Parse query parameters
	serviceName := r.URL.Query().Get("service")
	level := r.URL.Query().Get("level")
	limitStr := r.URL.Query().Get("limit")
	
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}

	since := time.Now().Add(-24 * time.Hour)
	logs, err := s.db.GetLogEntries(serviceName, level, since, limit)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve logs")
		return
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      logs,
		Message:   fmt.Sprintf("Retrieved %d log entries", len(logs)),
		Timestamp: time.Now(),
	})
}

// Service logs endpoint
func (s *APIServer) handleServiceLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract service name from URL path
	path := strings.TrimPrefix(r.URL.Path, "/logs/services/")
	serviceName := path

	if serviceName == "" {
		s.writeError(w, http.StatusBadRequest, "Service name is required")
		return
	}

	since := time.Now().Add(-24 * time.Hour)
	logs, err := s.db.GetLogEntries(serviceName, "", since, 100)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve service logs")
		return
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      logs,
		Message:   fmt.Sprintf("Retrieved %d log entries for %s", len(logs), serviceName),
		Timestamp: time.Now(),
	})
}

// Error logs endpoint
func (s *APIServer) handleErrorLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	since := time.Now().Add(-24 * time.Hour)
	logs, err := s.db.GetLogEntries("", "error", since, 100)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve error logs")
		return
	}

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      logs,
		Message:   fmt.Sprintf("Retrieved %d error log entries", len(logs)),
		Timestamp: time.Now(),
	})
}

// Dashboard endpoint
func (s *APIServer) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	dashboardData := s.monitoring.GetDashboardData()

	s.writeJSON(w, APIResponse{
		Success:   true,
		Data:      dashboardData,
		Message:   "Dashboard data retrieved successfully",
		Timestamp: time.Now(),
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
		Success:   false,
		Error:     message,
		Timestamp: time.Now(),
	}
	
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf(" Failed to encode error JSON: %v", err)
	}
}
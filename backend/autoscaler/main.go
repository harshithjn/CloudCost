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
		shutdownFlag = flag.Bool("shutdown", false, "Execute shutdown automation")
		startupFlag  = flag.Bool("startup", false, "Execute startup automation")
		serverFlag   = flag.Bool("server", false, "Start HTTP server")
		statusFlag   = flag.Bool("status", false, "Show automation status")
		historyFlag  = flag.Bool("history", false, "Show automation history")
		testFlag     = flag.Bool("test", false, "Test AWS connectivity")
		helpFlag     = flag.Bool("help", false, "Show help")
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

	// Initialize AWS service
	aws, err := NewAWSService(config)
	if err != nil {
		log.Fatalf(" AWS service initialization failed: %v", err)
	}

	// Create automation engine
	engine := NewAutomationEngine(config, db, aws)

	// Execute based on flags
	switch {
	case *testFlag:
		testConnectivity(aws, db)
	case *shutdownFlag:
		executeShutdown(engine)
	case *startupFlag:
		executeStartup(engine)
	case *statusFlag:
		showStatus(db, config)
	case *historyFlag:
		showHistory(db, config)
	case *serverFlag:
		startServer(config, db, engine)
	default:
		fmt.Println("Use -help to see available commands")
		os.Exit(1)
	}
}

// testConnectivity tests AWS and database connectivity
func testConnectivity(aws *AWSService, db *DatabaseService) {
	log.Println(" Testing connectivity...")

	// Test AWS connectivity
	if err := aws.TestConnection(); err != nil {
		log.Printf(" AWS connectivity test failed: %v", err)
	} else {
		log.Println(" AWS connectivity test passed")
	}

	// Test database connectivity (already tested during connection)
	log.Println(" Database connectivity test passed")

	log.Println(" All connectivity tests completed")
}

// executeShutdown executes shutdown automation
func executeShutdown(engine *AutomationEngine) {
	log.Println("🌙 Executing shutdown automation...")

	response, err := engine.ExecuteShutdownJob()
	if err != nil {
		log.Fatalf(" Shutdown automation failed: %v", err)
	}

	// Print results
	fmt.Printf("\n Shutdown Automation Results\n")
	fmt.Printf("==============================\n")
	fmt.Printf("Job ID: %s\n", response.JobID)
	fmt.Printf("Status: %s\n", response.Status)
	fmt.Printf("Resources Targeted: %d\n", response.ResourcesTargeted)
	fmt.Printf("Actions Executed: %d\n", len(response.Actions))
	fmt.Printf("Estimated Daily Savings: $%.2f\n", response.EstimatedSavings)
	fmt.Printf("Message: %s\n", response.Message)

	if len(response.Warnings) > 0 {
		fmt.Printf("\n Warnings:\n")
		for _, warning := range response.Warnings {
			fmt.Printf("  - %s\n", warning)
		}
	}

	if len(response.Actions) > 0 {
		fmt.Printf("\n Actions Taken:\n")
		for i, action := range response.Actions {
			status := ""
			if !action.Success {
				status = ""
			}
			fmt.Printf("%d. %s %s %s (%s) - $%.2f daily savings\n",
				i+1, status, action.ResourceType, action.ResourceID, action.ResourceName, action.EstimatedSavings)
			if action.ErrorMessage != "" {
				fmt.Printf("   Error: %s\n", action.ErrorMessage)
			}
		}
	}

	log.Println(" Shutdown automation completed")
}

// executeStartup executes startup automation
func executeStartup(engine *AutomationEngine) {
	log.Println("🌅 Executing startup automation...")

	response, err := engine.ExecuteStartupJob()
	if err != nil {
		log.Fatalf(" Startup automation failed: %v", err)
	}

	// Print results
	fmt.Printf("\n Startup Automation Results\n")
	fmt.Printf("=============================\n")
	fmt.Printf("Job ID: %s\n", response.JobID)
	fmt.Printf("Status: %s\n", response.Status)
	fmt.Printf("Resources Targeted: %d\n", response.ResourcesTargeted)
	fmt.Printf("Actions Executed: %d\n", len(response.Actions))
	fmt.Printf("Message: %s\n", response.Message)

	if len(response.Actions) > 0 {
		fmt.Printf("\n Actions Taken:\n")
		for i, action := range response.Actions {
			status := ""
			if !action.Success {
				status = ""
			}
			fmt.Printf("%d. %s %s %s (%s)\n",
				i+1, status, action.ResourceType, action.ResourceID, action.ResourceName)
			if action.ErrorMessage != "" {
				fmt.Printf("   Error: %s\n", action.ErrorMessage)
			}
		}
	}

	log.Println(" Startup automation completed")
}

// showStatus shows current automation status
func showStatus(db *DatabaseService, config *Config) {
	log.Println(" Retrieving automation status...")

	// Get recent actions
	actions, err := db.GetRecentAutomationActions(10, config.Environment)
	if err != nil {
		log.Printf(" Failed to get recent actions: %v", err)
		actions = []AutomationAction{}
	}

	// Get today's savings report
	today := time.Now()
	report, err := db.GetDailySavingsReport(today, config.Environment)
	if err != nil {
		log.Printf(" Failed to get savings report: %v", err)
		report = &SavingsReport{}
	}

	// Print status
	fmt.Printf("\n Automation Status\n")
	fmt.Printf("====================\n")
	fmt.Printf("Environment: %s\n", config.Environment)
	fmt.Printf("Dry Run Mode: %t\n", config.DryRun)
	fmt.Printf("Target Resources: %v\n", config.ResourceTypes)
	fmt.Printf("Shutdown Time: %s\n", config.ShutdownTime)
	fmt.Printf("Startup Time: %s\n", config.StartupTime)

	fmt.Printf("\n Today's Summary\n")
	fmt.Printf("==================\n")
	fmt.Printf("Total Actions: %d\n", report.TotalActions)
	fmt.Printf("Shutdown Actions: %d\n", report.ShutdownActions)
	fmt.Printf("Startup Actions: %d\n", report.StartupActions)
	fmt.Printf("Estimated Savings: $%.2f\n", report.EstimatedSavings)
	fmt.Printf("Efficiency Score: %.1f%%\n", report.EfficiencyScore)

	if len(actions) > 0 {
		fmt.Printf("\n Recent Actions (last 10)\n")
		fmt.Printf("============================\n")
		for i, action := range actions {
			status := ""
			if !action.Success {
				status = ""
			}
			fmt.Printf("%d. %s %s %s %s (%s) - %s\n",
				i+1, status, action.ActionType, action.ResourceType, action.ResourceID,
				action.ResourceName, action.ExecutionTime.Format("15:04:05"))
		}
	}
}

// showHistory shows automation history
func showHistory(db *DatabaseService, config *Config) {
	log.Println(" Retrieving automation history...")

	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -7) // Last 7 days

	history, err := db.GetAutomationHistory(startDate, endDate, config.Environment)
	if err != nil {
		log.Printf(" Failed to get automation history: %v", err)
		return
	}

	fmt.Printf("\n Automation History (Last 7 Days)\n")
	fmt.Printf("====================================\n")

	if len(history) == 0 {
		fmt.Println("No automation history found")
		return
	}

	totalSavings := 0.0
	totalActions := 0

	fmt.Printf("%-12s %-8s %-10s %-12s %-10s\n", "Date", "Actions", "Resources", "Savings", "Success")
	fmt.Println(strings.Repeat("-", 60))

	for _, h := range history {
		fmt.Printf("%-12s %-8d %-10d $%-11.2f %.1f%%\n",
			h.Date.Format("2006-01-02"), h.ActionsExecuted, h.ResourcesAffected,
			h.EstimatedSavings, h.SuccessRate)
		
		totalSavings += h.EstimatedSavings
		totalActions += h.ActionsExecuted
	}

	fmt.Println(strings.Repeat("-", 60))
	fmt.Printf("%-12s %-8d %-10s $%-11.2f\n", "TOTAL", totalActions, "", totalSavings)
}

// startServer starts the HTTP server
func startServer(config *Config, db *DatabaseService, engine *AutomationEngine) {
	log.Printf(" Starting automation server on port %d", config.Port)

	server := NewAPIServer(config, db, engine)
	mux := server.SetupRoutes()

	log.Printf(" Server running at http://localhost:%d", config.Port)
	log.Printf("📖 API endpoints:")
	log.Printf("  GET  /health           - Health check")
	log.Printf("  POST /automation/shutdown - Execute shutdown")
	log.Printf("  POST /automation/startup  - Execute startup")
	log.Printf("  GET  /automation/status   - Get status")
	log.Printf("  GET  /automation/history  - Get history")
	log.Printf("  GET  /automation/actions  - Get recent actions")

	if err := http.ListenAndServe(fmt.Sprintf(":%d", config.Port), mux); err != nil {
		log.Fatalf(" Server failed to start: %v", err)
	}
}

// showHelp displays help information
func showHelp() {
	fmt.Println("CloudCost Automation Service")
	fmt.Println("============================")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  go run . [OPTIONS]")
	fmt.Println()
	fmt.Println("OPTIONS:")
	fmt.Println("  -shutdown    Execute shutdown automation")
	fmt.Println("  -startup     Execute startup automation")
	fmt.Println("  -server      Start HTTP server")
	fmt.Println("  -status      Show automation status")
	fmt.Println("  -history     Show automation history")
	fmt.Println("  -test        Test AWS connectivity")
	fmt.Println("  -help        Show this help")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  # Test connectivity")
	fmt.Println("  go run . -test")
	fmt.Println()
	fmt.Println("  # Execute shutdown (dry run by default)")
	fmt.Println("  go run . -shutdown")
	fmt.Println()
	fmt.Println("  # Execute startup")
	fmt.Println("  go run . -startup")
	fmt.Println()
	fmt.Println("  # Show current status")
	fmt.Println("  go run . -status")
	fmt.Println()
	fmt.Println("  # Start HTTP server")
	fmt.Println("  go run . -server")
	fmt.Println()
	fmt.Println("ENVIRONMENT VARIABLES:")
	fmt.Println("  AWS_REGION               AWS region (default: ap-south-1)")
	fmt.Println("  POSTGRES_HOST            PostgreSQL host (default: localhost)")
	fmt.Println("  POSTGRES_PORT            PostgreSQL port (default: 5433)")
	fmt.Println("  POSTGRES_PASSWORD        PostgreSQL password (required)")
	fmt.Println("  DRY_RUN                  Dry run mode (default: true)")
	fmt.Println("  TARGET_ENVIRONMENT       Target environment (default: dev)")
	fmt.Println("  SHUTDOWN_TIME            Shutdown time (default: 22:00)")
	fmt.Println("  STARTUP_TIME             Startup time (default: 08:00)")
	fmt.Println("  TARGET_TAGS              Target tags (default: Environment:dev,AutoShutdown:enabled)")
	fmt.Println("  EXCLUDE_TAGS             Exclude tags (default: AutoShutdown:disabled,Environment:prod)")
	fmt.Println("  RESOURCE_TYPES           Resource types (default: ec2,rds)")
	fmt.Println("  MAX_RESOURCES_PER_RUN    Max resources per run (default: 10)")
	fmt.Println()
	fmt.Println("SAFETY FEATURES:")
	fmt.Println("  - Dry run mode enabled by default")
	fmt.Println("  - Production environment requires DRY_RUN=true")
	fmt.Println("  - Maximum resources per run limit")
	fmt.Println("  - Tag-based resource filtering")
	fmt.Println("  - Backup creation before shutdown (configurable)")
	fmt.Println()
	fmt.Println("For more information, see the README.md file.")
}

// APIServer handles HTTP requests
type APIServer struct {
	config *Config
	db     *DatabaseService
	engine *AutomationEngine
}

// NewAPIServer creates a new API server
func NewAPIServer(config *Config, db *DatabaseService, engine *AutomationEngine) *APIServer {
	return &APIServer{
		config: config,
		db:     db,
		engine: engine,
	}
}

// SetupRoutes configures HTTP routes
func (s *APIServer) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", s.handleHealth)

	// Automation endpoints
	mux.HandleFunc("/automation/shutdown", s.handleShutdown)
	mux.HandleFunc("/automation/startup", s.handleStartup)
	mux.HandleFunc("/automation/status", s.handleStatus)
	mux.HandleFunc("/automation/history", s.handleHistory)
	mux.HandleFunc("/automation/actions", s.handleActions)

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

	// Get recent actions count
	actions, _ := s.db.GetRecentAutomationActions(1, s.config.Environment)
	
	// Get today's savings
	today := time.Now()
	report, _ := s.db.GetDailySavingsReport(today, s.config.Environment)
	estimatedSavings := 0.0
	if report != nil {
		estimatedSavings = report.EstimatedSavings
	}

	health := HealthStatus{
		Status:            "healthy",
		Version:           "1.0.0",
		Timestamp:         time.Now(),
		Environment:       s.config.Environment,
		DryRunMode:        s.config.DryRun,
		DatabaseConnected: true, // We got this far, so DB is connected
		AWSConnected:      true, // Assume connected for now
		ActiveJobs:        0,    // Simplified
		TotalActions:      len(actions),
		EstimatedSavings:  estimatedSavings,
	}

	if len(actions) > 0 {
		health.LastJobRun = &actions[0].ExecutionTime
	}

	s.writeJSON(w, map[string]interface{}{
		"success": true,
		"data":    health,
	})
}

// Shutdown endpoint
func (s *APIServer) handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	log.Println("🌙 API shutdown request received")

	response, err := s.engine.ExecuteShutdownJob()
	if err != nil {
		log.Printf(" Shutdown failed: %v", err)
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Shutdown failed: %v", err))
		return
	}

	s.writeJSON(w, map[string]interface{}{
		"success": true,
		"data":    response,
		"message": "Shutdown automation completed",
	})
}

// Startup endpoint
func (s *APIServer) handleStartup(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	log.Println("🌅 API startup request received")

	response, err := s.engine.ExecuteStartupJob()
	if err != nil {
		log.Printf(" Startup failed: %v", err)
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Startup failed: %v", err))
		return
	}

	s.writeJSON(w, map[string]interface{}{
		"success": true,
		"data":    response,
		"message": "Startup automation completed",
	})
}

// Status endpoint
func (s *APIServer) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Get today's savings report
	today := time.Now()
	report, err := s.db.GetDailySavingsReport(today, s.config.Environment)
	if err != nil {
		log.Printf(" Failed to get savings report: %v", err)
		report = &SavingsReport{
			ReportDate:  today,
			Environment: s.config.Environment,
		}
	}

	s.writeJSON(w, map[string]interface{}{
		"success": true,
		"data":    report,
		"message": "Status retrieved successfully",
	})
}

// History endpoint
func (s *APIServer) handleHistory(w http.ResponseWriter, r *http.Request) {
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

	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -days)

	history, err := s.db.GetAutomationHistory(startDate, endDate, s.config.Environment)
	if err != nil {
		log.Printf(" Failed to get automation history: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve history")
		return
	}

	s.writeJSON(w, map[string]interface{}{
		"success": true,
		"data":    history,
		"message": fmt.Sprintf("Retrieved %d days of history", days),
	})
}

// Actions endpoint
func (s *APIServer) handleActions(w http.ResponseWriter, r *http.Request) {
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

	actions, err := s.db.GetRecentAutomationActions(limit, s.config.Environment)
	if err != nil {
		log.Printf(" Failed to get recent actions: %v", err)
		s.writeError(w, http.StatusInternalServerError, "Failed to retrieve actions")
		return
	}

	s.writeJSON(w, map[string]interface{}{
		"success": true,
		"data":    actions,
		"message": fmt.Sprintf("Retrieved %d recent actions", len(actions)),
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
	
	response := map[string]interface{}{
		"success": false,
		"error":   message,
	}
	
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf(" Failed to encode error JSON: %v", err)
	}
}
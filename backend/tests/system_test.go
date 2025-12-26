package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

// TestConfig holds configuration for system tests
type TestConfig struct {
	PostgresHost     string
	PostgresPort     string
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	APIBaseURL       string
	TestDataPath     string
}

// APIResponse represents the standard API response format
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
	Error   string      `json:"error"`
}

// CostSummary represents cost summary data structure
type CostSummary struct {
	Summary struct {
		TotalCost     float64 `json:"total_cost"`
		ServicesUsed  int     `json:"services_used"`
		DateRange     struct {
			StartDate string `json:"start_date"`
			EndDate   string `json:"end_date"`
		} `json:"date_range"`
	} `json:"summary"`
	ServiceCosts []struct {
		Service    string  `json:"service"`
		TotalCost  float64 `json:"total_cost"`
		Percentage float64 `json:"percentage"`
	} `json:"service_costs"`
}

// loadTestConfig loads configuration from environment variables
func loadTestConfig() *TestConfig {
	return &TestConfig{
		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnv("POSTGRES_PORT", "5433"),
		PostgresUser:     getEnv("POSTGRES_USER", "cost_admin"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "cost_pass"),
		PostgresDB:       getEnv("POSTGRES_DB", "cost_optimizer"),
		APIBaseURL:       getEnv("API_BASE_URL", "http://localhost:8080"),
		TestDataPath:     getEnv("TEST_DATA_PATH", "sample_cur.parquet"),
	}
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// TestSystemIntegration runs comprehensive system integration tests
func TestSystemIntegration(t *testing.T) {
	config := loadTestConfig()
	
	log.Println("Starting CloudCost System Integration Tests")
	
	// Test 1: Database Connectivity
	t.Run("DatabaseConnectivity", func(t *testing.T) {
		testDatabaseConnectivity(t, config)
	})
	
	// Test 2: Sample Data Generation
	t.Run("SampleDataGeneration", func(t *testing.T) {
		testSampleDataGeneration(t, config)
	})
	
	// Test 3: Data Ingestion
	t.Run("DataIngestion", func(t *testing.T) {
		testDataIngestion(t, config)
	})
	
	// Test 4: Analytics Processing
	t.Run("AnalyticsProcessing", func(t *testing.T) {
		testAnalyticsProcessing(t, config)
	})
	
	// Test 5: API Endpoints
	t.Run("APIEndpoints", func(t *testing.T) {
		testAPIEndpoints(t, config)
	})
	
	// Test 6: Data Consistency
	t.Run("DataConsistency", func(t *testing.T) {
		testDataConsistency(t, config)
	})
	
	log.Println("System Integration Tests Completed")
}

// testDatabaseConnectivity verifies PostgreSQL database connection
func testDatabaseConnectivity(t *testing.T, config *TestConfig) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.PostgresHost, config.PostgresPort, config.PostgresUser, 
		config.PostgresPassword, config.PostgresDB)
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	
	// Test connection
	if err := db.Ping(); err != nil {
		t.Fatalf("Database ping failed: %v", err)
	}
	
	// Verify required tables exist
	tables := []string{
		"daily_cost_summary",
		"resource_costs", 
		"ingestion_jobs",
		"cost_spikes",
		"service_trends",
		"recommendations",
	}
	
	for _, table := range tables {
		var exists bool
		query := `SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = $1
		)`
		
		err := db.QueryRow(query, table).Scan(&exists)
		if err != nil {
			t.Errorf("Failed to check table %s: %v", table, err)
			continue
		}
		
		if !exists {
			t.Errorf("Required table %s does not exist", table)
		}
	}
	
	log.Println("Database connectivity test passed")
}

// testSampleDataGeneration verifies sample data generation
func testSampleDataGeneration(t *testing.T, config *TestConfig) {
	// Remove existing sample data
	if err := os.Remove(config.TestDataPath); err != nil && !os.IsNotExist(err) {
		t.Logf("Warning: Could not remove existing test data: %v", err)
	}
	
	// Generate sample data
	cmd := exec.Command("python", "scripts/generate_cur_data.py", 
		"--days", "3", "--records-per-day", "20")
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Sample data generation failed: %v\nOutput: %s", err, output)
	}
	
	// Verify file was created
	if _, err := os.Stat(config.TestDataPath); os.IsNotExist(err) {
		t.Fatalf("Sample data file was not created: %s", config.TestDataPath)
	}
	
	// Verify file size is reasonable
	fileInfo, err := os.Stat(config.TestDataPath)
	if err != nil {
		t.Fatalf("Could not stat sample data file: %v", err)
	}
	
	if fileInfo.Size() < 1000 { // Minimum expected size
		t.Errorf("Sample data file seems too small: %d bytes", fileInfo.Size())
	}
	
	log.Printf("Sample data generation test passed: %d bytes", fileInfo.Size())
}

// testDataIngestion verifies data ingestion process
func testDataIngestion(t *testing.T, config *TestConfig) {
	// Copy sample data to ingestion directory
	srcPath := config.TestDataPath
	dstPath := filepath.Join("backend", "ingestion", "sample_cur.parquet")
	
	if err := copyFile(srcPath, dstPath); err != nil {
		t.Fatalf("Failed to copy sample data: %v", err)
	}
	
	// Run ingestion
	cmd := exec.Command("go", "run", ".")
	cmd.Dir = filepath.Join("backend", "ingestion")
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Ingestion failed: %v\nOutput: %s", err, output)
	}
	
	// Verify ingestion success indicators in output
	outputStr := string(output)
	if !strings.Contains(outputStr, "Ingestion completed successfully") {
		t.Errorf("Ingestion output does not indicate success: %s", outputStr)
	}
	
	// Verify data was inserted into database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.PostgresHost, config.PostgresPort, config.PostgresUser, 
		config.PostgresPassword, config.PostgresDB)
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	
	// Check daily_cost_summary table
	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM daily_cost_summary").Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query daily_cost_summary: %v", err)
	}
	
	if count == 0 {
		t.Error("No records found in daily_cost_summary after ingestion")
	}
	
	log.Printf("Data ingestion test passed: %d records in daily_cost_summary", count)
}

// testAnalyticsProcessing verifies analytics processing
func testAnalyticsProcessing(t *testing.T, config *TestConfig) {
	// Run analytics
	cmd := exec.Command("go", "run", ".", "analyze")
	cmd.Dir = filepath.Join("backend", "analytics")
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Analytics processing failed: %v\nOutput: %s", err, output)
	}
	
	// Verify analytics success indicators
	outputStr := string(output)
	if !strings.Contains(outputStr, "Analysis completed successfully") {
		t.Errorf("Analytics output does not indicate success: %s", outputStr)
	}
	
	// Verify analytics results in database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.PostgresHost, config.PostgresPort, config.PostgresUser, 
		config.PostgresPassword, config.PostgresDB)
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	
	// Check service_trends table
	var trendCount int
	err = db.QueryRow("SELECT COUNT(*) FROM service_trends").Scan(&trendCount)
	if err != nil {
		t.Fatalf("Failed to query service_trends: %v", err)
	}
	
	log.Printf("Analytics processing test passed: %d trends generated", trendCount)
}

// testAPIEndpoints verifies API endpoint functionality
func testAPIEndpoints(t *testing.T, config *TestConfig) {
	// Wait for API service to be available (assume it's running)
	time.Sleep(2 * time.Second)
	
	// Test health endpoint
	t.Run("HealthEndpoint", func(t *testing.T) {
		resp, err := http.Get(config.APIBaseURL + "/health")
		if err != nil {
			t.Fatalf("Health endpoint request failed: %v", err)
		}
		defer resp.Body.Close()
		
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Health endpoint returned status %d", resp.StatusCode)
		}
		
		var apiResp APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			t.Fatalf("Failed to decode health response: %v", err)
		}
		
		if !apiResp.Success {
			t.Errorf("Health endpoint indicates unhealthy: %s", apiResp.Error)
		}
	})
	
	// Test cost summary endpoint
	t.Run("CostSummaryEndpoint", func(t *testing.T) {
		resp, err := http.Get(config.APIBaseURL + "/cost/summary")
		if err != nil {
			t.Fatalf("Cost summary request failed: %v", err)
		}
		defer resp.Body.Close()
		
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			t.Fatalf("Cost summary returned status %d: %s", resp.StatusCode, body)
		}
		
		var apiResp APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			t.Fatalf("Failed to decode cost summary response: %v", err)
		}
		
		if !apiResp.Success {
			t.Errorf("Cost summary endpoint failed: %s", apiResp.Error)
		}
		
		// Verify data structure
		dataBytes, _ := json.Marshal(apiResp.Data)
		var costSummary CostSummary
		if err := json.Unmarshal(dataBytes, &costSummary); err != nil {
			t.Errorf("Cost summary data structure invalid: %v", err)
		}
		
		if costSummary.Summary.TotalCost <= 0 {
			t.Errorf("Cost summary shows zero or negative cost: %f", costSummary.Summary.TotalCost)
		}
	})
	
	// Test daily costs endpoint
	t.Run("DailyCostsEndpoint", func(t *testing.T) {
		resp, err := http.Get(config.APIBaseURL + "/cost/daily?limit=5")
		if err != nil {
			t.Fatalf("Daily costs request failed: %v", err)
		}
		defer resp.Body.Close()
		
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Daily costs returned status %d", resp.StatusCode)
		}
		
		var apiResp APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			t.Fatalf("Failed to decode daily costs response: %v", err)
		}
		
		if !apiResp.Success {
			t.Errorf("Daily costs endpoint failed: %s", apiResp.Error)
		}
	})
	
	// Test recommendations endpoint
	t.Run("RecommendationsEndpoint", func(t *testing.T) {
		resp, err := http.Get(config.APIBaseURL + "/recommendations")
		if err != nil {
			t.Fatalf("Recommendations request failed: %v", err)
		}
		defer resp.Body.Close()
		
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Recommendations returned status %d", resp.StatusCode)
		}
		
		var apiResp APIResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
			t.Fatalf("Failed to decode recommendations response: %v", err)
		}
		
		if !apiResp.Success {
			t.Errorf("Recommendations endpoint failed: %s", apiResp.Error)
		}
	})
	
	log.Println("API endpoints test passed")
}

// testDataConsistency verifies data consistency across the system
func testDataConsistency(t *testing.T, config *TestConfig) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.PostgresHost, config.PostgresPort, config.PostgresUser, 
		config.PostgresPassword, config.PostgresDB)
	
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	
	// Test 1: Verify total costs match between tables
	var dailySummaryTotal, resourceCostTotal float64
	
	err = db.QueryRow("SELECT COALESCE(SUM(total_cost), 0) FROM daily_cost_summary").Scan(&dailySummaryTotal)
	if err != nil {
		t.Fatalf("Failed to sum daily_cost_summary: %v", err)
	}
	
	err = db.QueryRow("SELECT COALESCE(SUM(cost), 0) FROM resource_costs").Scan(&resourceCostTotal)
	if err != nil {
		t.Fatalf("Failed to sum resource_costs: %v", err)
	}
	
	// Allow for small rounding differences
	if abs(dailySummaryTotal-resourceCostTotal) > 0.01 {
		t.Errorf("Cost totals don't match: daily_summary=%.2f, resource_costs=%.2f", 
			dailySummaryTotal, resourceCostTotal)
	}
	
	// Test 2: Verify service names are consistent
	var dailyServices, resourceServices int
	
	err = db.QueryRow("SELECT COUNT(DISTINCT service_name) FROM daily_cost_summary").Scan(&dailyServices)
	if err != nil {
		t.Fatalf("Failed to count daily services: %v", err)
	}
	
	err = db.QueryRow("SELECT COUNT(DISTINCT service_name) FROM resource_costs").Scan(&resourceServices)
	if err != nil {
		t.Fatalf("Failed to count resource services: %v", err)
	}
	
	if dailyServices != resourceServices {
		t.Errorf("Service count mismatch: daily=%d, resource=%d", dailyServices, resourceServices)
	}
	
	// Test 3: Verify date ranges are reasonable
	var minDate, maxDate time.Time
	
	err = db.QueryRow("SELECT MIN(date), MAX(date) FROM daily_cost_summary").Scan(&minDate, &maxDate)
	if err != nil {
		t.Fatalf("Failed to get date range: %v", err)
	}
	
	daysDiff := maxDate.Sub(minDate).Hours() / 24
	if daysDiff < 0 || daysDiff > 30 {
		t.Errorf("Unexpected date range: %v to %v (%.0f days)", minDate, maxDate, daysDiff)
	}
	
	log.Printf("Data consistency test passed: %.2f total cost, %d services, %.0f days", 
		dailySummaryTotal, dailyServices, daysDiff)
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()
	
	// Create destination directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	
	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()
	
	_, err = io.Copy(destFile, sourceFile)
	return err
}

// abs returns absolute value of float64
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// main function for running tests directly
func main() {
	// This allows running the test file directly with: go run backend/tests/system_test.go
	log.Println("Running CloudCost System Tests")
	
	config := loadTestConfig()
	
	// Create a test instance
	t := &testing.T{}
	
	TestSystemIntegration(t)
	
	if t.Failed() {
		log.Println("Some tests failed")
		os.Exit(1)
	}
	
	log.Println("All system tests passed successfully")
}
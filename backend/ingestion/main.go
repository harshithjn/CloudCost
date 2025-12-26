package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

func main() {
	log.Println("🚀 Starting CloudCost Ingestion Service")

	// Load configuration
	config := LoadConfig()
	if err := config.Validate(); err != nil {
		log.Fatalf("❌ Configuration error: %v", err)
	}

	log.Printf("📋 Configuration loaded - DB: %s:%d, Bucket: %s", 
		config.PostgresHost, config.PostgresPort, config.S3Bucket)

	// Initialize PostgreSQL store
	pgStore, err := NewPostgresStore(config.PostgresDSN())
	if err != nil {
		log.Fatalf("❌ Failed to initialize PostgreSQL: %v", err)
	}
	defer pgStore.Close()

	// Initialize DuckDB analyzer
	analyzer, err := NewDuckDBAnalyzer()
	if err != nil {
		log.Fatalf("❌ Failed to initialize DuckDB: %v", err)
	}
	defer analyzer.Close()

	// Check if we have a local Parquet file to process
	localFile := "sample_cur.parquet"
	if _, err := os.Stat(localFile); err == nil {
		log.Printf("📁 Found local Parquet file: %s", localFile)
		if err := processLocalFile(analyzer, pgStore, localFile); err != nil {
			log.Fatalf("❌ Failed to process local file: %v", err)
		}
	} else {
		log.Printf("📁 No local Parquet file found, generating sample data...")
		if err := generateAndProcessSampleData(analyzer, pgStore); err != nil {
			log.Fatalf("❌ Failed to generate and process sample data: %v", err)
		}
	}

	// Display summary
	if err := displaySummary(pgStore); err != nil {
		log.Printf("⚠️ Failed to display summary: %v", err)
	}

	log.Println("✅ Ingestion completed successfully!")
}

// processLocalFile processes an existing Parquet file
func processLocalFile(analyzer *DuckDBAnalyzer, pgStore *PostgresStore, filePath string) error {
	log.Printf("🔄 Processing file: %s", filePath)

	// Start ingestion job tracking
	jobID, err := pgStore.StartIngestionJob(filePath)
	if err != nil {
		return fmt.Errorf("failed to start job tracking: %w", err)
	}

	// Analyze daily cost summaries
	summaries, err := analyzer.AnalyzeCostDataFromFile(filePath)
	if err != nil {
		pgStore.UpdateIngestionJob(jobID, "failed", 0, 0, err.Error())
		return fmt.Errorf("failed to analyze cost data: %w", err)
	}

	// Insert daily summaries
	recordsInserted := 0
	for _, summary := range summaries {
		if err := pgStore.InsertDailyCostSummary(summary); err != nil {
			log.Printf("⚠️ Failed to insert summary for %s/%s: %v", 
				summary.Date.Format("2006-01-02"), summary.Service, err)
			continue
		}
		recordsInserted++
	}

	// Analyze and insert resource costs
	resources, err := analyzer.AnalyzeResourceCostsFromFile(filePath)
	if err != nil {
		log.Printf("⚠️ Failed to analyze resource costs: %v", err)
	} else {
		for _, resource := range resources {
			if err := pgStore.InsertResourceCost(resource); err != nil {
				log.Printf("⚠️ Failed to insert resource cost: %v", err)
				continue
			}
			recordsInserted++
		}
	}

	// Update job status
	totalRecords := len(summaries) + len(resources)
	if err := pgStore.UpdateIngestionJob(jobID, "completed", totalRecords, recordsInserted, ""); err != nil {
		log.Printf("⚠️ Failed to update job status: %v", err)
	}

	log.Printf("✅ Processed %d daily summaries and %d resource records", 
		len(summaries), len(resources))
	return nil
}

// generateAndProcessSampleData generates sample data and processes it
func generateAndProcessSampleData(analyzer *DuckDBAnalyzer, pgStore *PostgresStore) error {
	log.Println("🎲 Generating sample CUR data...")

	// Generate sample data using Python script
	scriptPath := filepath.Join("..", "..", "scripts", "generate_cur_data.py")
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		// Try current directory
		scriptPath = "../../scripts/generate_cur_data.py"
		if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
			return fmt.Errorf("sample data generation script not found")
		}
	}

	// For now, we'll assume the sample data exists or create a minimal one
	sampleFile := "sample_cur.parquet"
	if _, err := os.Stat(sampleFile); os.IsNotExist(err) {
		log.Println("📝 Please run 'python scripts/generate_cur_data.py' to generate sample data")
		log.Println("💡 Or run 'make generate-data' from the project root")
		return fmt.Errorf("sample data file not found: %s", sampleFile)
	}

	return processLocalFile(analyzer, pgStore, sampleFile)
}

// displaySummary shows a summary of the ingested data
func displaySummary(pgStore *PostgresStore) error {
	log.Println("\n📊 === INGESTION SUMMARY ===")

	// Get date range for last 30 days
	endDate := time.Now()
	startDate := endDate.AddDate(0, 0, -30)

	// Get cost summary
	summaries, err := pgStore.GetCostSummary(startDate, endDate)
	if err != nil {
		return fmt.Errorf("failed to get cost summary: %w", err)
	}

	if len(summaries) == 0 {
		log.Println("📭 No cost data found")
		return nil
	}

	// Calculate totals
	totalCost := 0.0
	serviceCount := make(map[string]bool)
	for _, summary := range summaries {
		totalCost += summary.TotalCost
		serviceCount[summary.Service] = true
	}

	log.Printf("💰 Total Cost (30 days): $%.2f", totalCost)
	log.Printf("🏷️  Services Used: %d", len(serviceCount))
	log.Printf("📅 Records: %d daily summaries", len(summaries))

	// Get service breakdown
	serviceCosts, err := pgStore.GetTotalCostByService(startDate, endDate)
	if err != nil {
		return fmt.Errorf("failed to get service costs: %w", err)
	}

	log.Println("\n🏆 Top Services by Cost:")
	count := 0
	for service, cost := range serviceCosts {
		if count >= 5 {
			break
		}
		percentage := (cost / totalCost) * 100
		log.Printf("   %s: $%.2f (%.1f%%)", service, cost, percentage)
		count++
	}

	// Show recent data
	log.Println("\n📈 Recent Daily Costs:")
	recentCount := 0
	for _, summary := range summaries {
		if recentCount >= 5 {
			break
		}
		log.Printf("   %s - %s: $%.2f", 
			summary.Date.Format("2006-01-02"), summary.Service, summary.TotalCost)
		recentCount++
	}

	log.Println("=========================\n")
	return nil
}

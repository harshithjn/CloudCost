package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	_ "github.com/marcboeker/go-duckdb"
)

// IngestionService handles data ingestion operations
type IngestionService struct {
	db       *sql.DB
	dbStore  *DatabaseService
	config   *Config
}

// NewIngestionService creates a new ingestion service
func NewIngestionService(dbStore *DatabaseService, config *Config) (*IngestionService, error) {
	// Create DuckDB connection
	db, err := sql.Open("duckdb", "")
	if err != nil {
		return nil, fmt.Errorf("failed to open DuckDB: %w", err)
	}

	service := &IngestionService{
		db:      db,
		dbStore: dbStore,
		config:  config,
	}

	// Initialize DuckDB extensions
	if err := service.initializeExtensions(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize DuckDB: %w", err)
	}

	log.Println("✅ Ingestion service initialized")
	return service, nil
}

// Close closes the ingestion service
func (i *IngestionService) Close() error {
	if i.db != nil {
		return i.db.Close()
	}
	return nil
}

// initializeExtensions loads required DuckDB extensions
func (i *IngestionService) initializeExtensions() error {
	extensions := []string{
		"INSTALL httpfs; LOAD httpfs;",
		"INSTALL parquet; LOAD parquet;",
	}

	for _, ext := range extensions {
		if _, err := i.db.Exec(ext); err != nil {
			return fmt.Errorf("failed to load extension %s: %w", ext, err)
		}
	}

	log.Println("✅ DuckDB extensions loaded")
	return nil
}

// IngestFromS3 ingests data directly from S3
func (i *IngestionService) IngestFromS3(s3Path string) (*IngestResponse, error) {
	startTime := time.Now()
	
	// Start job tracking
	jobID := uuid.New().String()
	if err := i.startIngestionJob(jobID, s3Path); err != nil {
		return nil, fmt.Errorf("failed to start job tracking: %w", err)
	}

	log.Printf("🚀 Starting S3 ingestion job: %s", jobID)
	log.Printf("📂 S3 Path: %s", s3Path)

	// Set AWS credentials if provided
	if i.config.AWSAccessKeyID != "" && i.config.AWSSecretAccessKey != "" {
		if err := i.setAWSCredentials(); err != nil {
			i.updateIngestionJob(jobID, "failed", 0, 0, err.Error())
			return nil, fmt.Errorf("failed to set AWS credentials: %w", err)
		}
	}

	// Analyze data from S3
	summaries, err := i.analyzeCostDataFromS3(s3Path)
	if err != nil {
		i.updateIngestionJob(jobID, "failed", 0, 0, err.Error())
		return nil, fmt.Errorf("failed to analyze S3 data: %w", err)
	}

	// Insert summaries into PostgreSQL
	recordsInserted := 0
	for _, summary := range summaries {
		if err := i.insertDailyCostSummary(summary); err != nil {
			log.Printf("⚠️ Failed to insert summary: %v", err)
			continue
		}
		recordsInserted++
	}

	// Analyze and insert resource costs
	resources, err := i.analyzeResourceCostsFromS3(s3Path)
	if err != nil {
		log.Printf("⚠️ Failed to analyze resource costs: %v", err)
	} else {
		for _, resource := range resources {
			if err := i.insertResourceCost(resource); err != nil {
				log.Printf("⚠️ Failed to insert resource cost: %v", err)
				continue
			}
			recordsInserted++
		}
	}

	// Update job status
	totalRecords := len(summaries) + len(resources)
	processingTime := time.Since(startTime)
	
	if err := i.updateIngestionJob(jobID, "completed", totalRecords, recordsInserted, ""); err != nil {
		log.Printf("⚠️ Failed to update job status: %v", err)
	}

	log.Printf("✅ S3 ingestion completed: %d records processed, %d inserted", totalRecords, recordsInserted)

	return &IngestResponse{
		JobID:             jobID,
		Status:            "completed",
		Message:           fmt.Sprintf("Successfully processed %d records from S3", totalRecords),
		RecordsProcessed:  totalRecords,
		RecordsInserted:   recordsInserted,
		ProcessingTimeMs:  processingTime.Milliseconds(),
		StartedAt:         startTime,
		CompletedAt:       &[]time.Time{time.Now()}[0],
	}, nil
}

// IngestFromLocal ingests data from a local file
func (i *IngestionService) IngestFromLocal(filePath string) (*IngestResponse, error) {
	startTime := time.Now()
	
	// Start job tracking
	jobID := uuid.New().String()
	if err := i.startIngestionJob(jobID, filePath); err != nil {
		return nil, fmt.Errorf("failed to start job tracking: %w", err)
	}

	log.Printf("🚀 Starting local ingestion job: %s", jobID)
	log.Printf("📁 File Path: %s", filePath)

	// Analyze data from local file
	summaries, err := i.analyzeCostDataFromFile(filePath)
	if err != nil {
		i.updateIngestionJob(jobID, "failed", 0, 0, err.Error())
		return nil, fmt.Errorf("failed to analyze local data: %w", err)
	}

	// Insert summaries into PostgreSQL
	recordsInserted := 0
	for _, summary := range summaries {
		if err := i.insertDailyCostSummary(summary); err != nil {
			log.Printf("⚠️ Failed to insert summary: %v", err)
			continue
		}
		recordsInserted++
	}

	// Analyze and insert resource costs
	resources, err := i.analyzeResourceCostsFromFile(filePath)
	if err != nil {
		log.Printf("⚠️ Failed to analyze resource costs: %v", err)
	} else {
		for _, resource := range resources {
			if err := i.insertResourceCost(resource); err != nil {
				log.Printf("⚠️ Failed to insert resource cost: %v", err)
				continue
			}
			recordsInserted++
		}
	}

	// Update job status
	totalRecords := len(summaries) + len(resources)
	processingTime := time.Since(startTime)
	
	if err := i.updateIngestionJob(jobID, "completed", totalRecords, recordsInserted, ""); err != nil {
		log.Printf("⚠️ Failed to update job status: %v", err)
	}

	log.Printf("✅ Local ingestion completed: %d records processed, %d inserted", totalRecords, recordsInserted)

	return &IngestResponse{
		JobID:             jobID,
		Status:            "completed",
		Message:           fmt.Sprintf("Successfully processed %d records from local file", totalRecords),
		RecordsProcessed:  totalRecords,
		RecordsInserted:   recordsInserted,
		ProcessingTimeMs:  processingTime.Milliseconds(),
		StartedAt:         startTime,
		CompletedAt:       &[]time.Time{time.Now()}[0],
	}, nil
}

// setAWSCredentials configures AWS credentials in DuckDB
func (i *IngestionService) setAWSCredentials() error {
	credentials := []struct {
		key   string
		value string
	}{
		{"s3_access_key_id", i.config.AWSAccessKeyID},
		{"s3_secret_access_key", i.config.AWSSecretAccessKey},
		{"s3_region", i.config.AWSRegion},
	}

	for _, cred := range credentials {
		if _, err := i.db.Exec(fmt.Sprintf("SET %s = ?", cred.key), cred.value); err != nil {
			return fmt.Errorf("failed to set %s: %w", cred.key, err)
		}
	}

	log.Println("🔐 AWS credentials configured")
	return nil
}

// analyzeCostDataFromS3 analyzes cost data from S3
func (i *IngestionService) analyzeCostDataFromS3(s3Path string) ([]DailyCostSummary, error) {
	query := `
	SELECT
		CAST(line_item_usage_start_date AS DATE) AS usage_date,
		line_item_product_code AS service,
		SUM(line_item_unblended_cost) AS total_cost,
		SUM(line_item_usage_amount) AS total_usage_amount,
		COUNT(*) AS record_count,
		AVG(line_item_unblended_cost / NULLIF(line_item_usage_amount, 0)) AS avg_cost_per_unit
	FROM read_parquet(?)
	WHERE line_item_unblended_cost > 0
	GROUP BY usage_date, service
	ORDER BY usage_date DESC, total_cost DESC;
	`

	return i.executeCostQuery(query, s3Path)
}

// analyzeCostDataFromFile analyzes cost data from local file
func (i *IngestionService) analyzeCostDataFromFile(filePath string) ([]DailyCostSummary, error) {
	query := `
	SELECT
		CAST(line_item_usage_start_date AS DATE) AS usage_date,
		line_item_product_code AS service,
		SUM(line_item_unblended_cost) AS total_cost,
		SUM(line_item_usage_amount) AS total_usage_amount,
		COUNT(*) AS record_count,
		AVG(line_item_unblended_cost / NULLIF(line_item_usage_amount, 0)) AS avg_cost_per_unit
	FROM read_parquet(?)
	WHERE line_item_unblended_cost > 0
	GROUP BY usage_date, service
	ORDER BY usage_date DESC, total_cost DESC;
	`

	return i.executeCostQuery(query, filePath)
}

// executeCostQuery executes a cost analysis query
func (i *IngestionService) executeCostQuery(query, path string) ([]DailyCostSummary, error) {
	rows, err := i.db.Query(query, path)
	if err != nil {
		return nil, fmt.Errorf("failed to execute cost query: %w", err)
	}
	defer rows.Close()

	var summaries []DailyCostSummary
	for rows.Next() {
		var summary DailyCostSummary
		var avgCostPerUnit sql.NullFloat64

		err := rows.Scan(
			&summary.Date,
			&summary.Service,
			&summary.TotalCost,
			&summary.TotalUsageAmount,
			&summary.RecordCount,
			&avgCostPerUnit,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}

		if avgCostPerUnit.Valid {
			summary.AvgCostPerUnit = avgCostPerUnit.Float64
		}

		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// analyzeResourceCostsFromS3 analyzes resource costs from S3
func (i *IngestionService) analyzeResourceCostsFromS3(s3Path string) ([]ResourceCost, error) {
	return i.analyzeResourceCosts(s3Path)
}

// analyzeResourceCostsFromFile analyzes resource costs from local file
func (i *IngestionService) analyzeResourceCostsFromFile(filePath string) ([]ResourceCost, error) {
	return i.analyzeResourceCosts(filePath)
}

// analyzeResourceCosts analyzes resource-level costs
func (i *IngestionService) analyzeResourceCosts(path string) ([]ResourceCost, error) {
	query := `
	SELECT
		CAST(line_item_usage_start_date AS DATE) AS usage_date,
		line_item_product_code AS service,
		COALESCE(line_item_resource_id, '') AS resource_id,
		COALESCE(line_item_availability_zone, '') AS availability_zone,
		COALESCE(line_item_usage_type, '') AS usage_type,
		SUM(line_item_unblended_cost) AS total_cost,
		SUM(line_item_usage_amount) AS total_usage_amount
	FROM read_parquet(?)
	WHERE line_item_unblended_cost > 0
	GROUP BY usage_date, service, resource_id, availability_zone, usage_type
	HAVING total_cost > 0.01
	ORDER BY usage_date DESC, total_cost DESC
	LIMIT 500;
	`

	rows, err := i.db.Query(query, path)
	if err != nil {
		return nil, fmt.Errorf("failed to query resource costs: %w", err)
	}
	defer rows.Close()

	var resources []ResourceCost
	for rows.Next() {
		var resource ResourceCost

		err := rows.Scan(
			&resource.Date,
			&resource.Service,
			&resource.ResourceID,
			&resource.Zone,
			&resource.UsageType,
			&resource.Cost,
			&resource.UsageAmount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan resource row: %w", err)
		}

		resource.Tags = make(map[string]string)
		resources = append(resources, resource)
	}

	return resources, nil
}

// Database operations (simplified versions of the ingestion service)
func (i *IngestionService) startIngestionJob(jobID, sourceFile string) error {
	query := `
		INSERT INTO ingestion_jobs (job_id, source_file, status, started_at)
		VALUES ($1, $2, 'started', CURRENT_TIMESTAMP)
	`
	_, err := i.dbStore.db.Exec(query, jobID, sourceFile)
	return err
}

func (i *IngestionService) updateIngestionJob(jobID, status string, recordsProcessed, recordsInserted int, errorMessage string) error {
	query := `
		UPDATE ingestion_jobs 
		SET status = $1, records_processed = $2, records_inserted = $3, 
			error_message = $4, completed_at = CURRENT_TIMESTAMP,
			processing_time_seconds = EXTRACT(EPOCH FROM (CURRENT_TIMESTAMP - started_at))
		WHERE job_id = $5
	`
	_, err := i.dbStore.db.Exec(query, status, recordsProcessed, recordsInserted, errorMessage, jobID)
	return err
}

func (i *IngestionService) insertDailyCostSummary(summary DailyCostSummary) error {
	query := `
		INSERT INTO daily_cost_summary 
		(usage_date, service_name, total_cost, total_usage_amount, record_count, avg_cost_per_unit, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, CURRENT_TIMESTAMP)
		ON CONFLICT (usage_date, service_name) 
		DO UPDATE SET 
			total_cost = EXCLUDED.total_cost,
			total_usage_amount = EXCLUDED.total_usage_amount,
			record_count = EXCLUDED.record_count,
			avg_cost_per_unit = EXCLUDED.avg_cost_per_unit,
			updated_at = CURRENT_TIMESTAMP
	`
	_, err := i.dbStore.db.Exec(query, summary.Date, summary.Service, summary.TotalCost, 
		summary.TotalUsageAmount, summary.RecordCount, summary.AvgCostPerUnit)
	return err
}

func (i *IngestionService) insertResourceCost(resource ResourceCost) error {
	tagsJSON, _ := json.Marshal(resource.Tags)
	query := `
		INSERT INTO resource_costs 
		(usage_date, service_name, resource_id, availability_zone, usage_type, total_cost, usage_amount, tags)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := i.dbStore.db.Exec(query, resource.Date, resource.Service, resource.ResourceID,
		resource.Zone, resource.UsageType, resource.Cost, resource.UsageAmount, tagsJSON)
	return err
}
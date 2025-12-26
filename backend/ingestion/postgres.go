package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// PostgresStore handles all PostgreSQL operations
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore creates a new PostgreSQL store instance
func NewPostgresStore(dsn string) (*PostgresStore, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open PostgreSQL connection: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}

	store := &PostgresStore{db: db}
	
	// Initialize schema
	if err := store.initializeSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	log.Println("✅ PostgreSQL connection established")
	return store, nil
}

// Close closes the PostgreSQL connection
func (p *PostgresStore) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}

// initializeSchema creates tables if they don't exist
func (p *PostgresStore) initializeSchema() error {
	// Read and execute schema file
	// For now, we'll create the essential tables inline
	schemas := []string{
		`CREATE TABLE IF NOT EXISTS daily_cost_summary (
			id SERIAL PRIMARY KEY,
			usage_date DATE NOT NULL,
			service_name VARCHAR(100) NOT NULL,
			total_cost DECIMAL(12, 4) NOT NULL,
			total_usage_amount DECIMAL(15, 6) NOT NULL,
			record_count INTEGER NOT NULL,
			avg_cost_per_unit DECIMAL(12, 6),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(usage_date, service_name)
		)`,
		`CREATE TABLE IF NOT EXISTS resource_costs (
			id SERIAL PRIMARY KEY,
			usage_date DATE NOT NULL,
			service_name VARCHAR(100) NOT NULL,
			resource_id VARCHAR(200),
			availability_zone VARCHAR(50),
			usage_type VARCHAR(200),
			total_cost DECIMAL(12, 4) NOT NULL,
			usage_amount DECIMAL(15, 6) NOT NULL,
			tags JSONB,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS ingestion_jobs (
			id SERIAL PRIMARY KEY,
			job_id VARCHAR(100) UNIQUE NOT NULL,
			source_file VARCHAR(500),
			status VARCHAR(50) NOT NULL,
			records_processed INTEGER DEFAULT 0,
			records_inserted INTEGER DEFAULT 0,
			processing_time_seconds INTEGER,
			error_message TEXT,
			started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			completed_at TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_daily_cost_summary_date ON daily_cost_summary(usage_date)`,
		`CREATE INDEX IF NOT EXISTS idx_daily_cost_summary_service ON daily_cost_summary(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_resource_costs_date ON resource_costs(usage_date)`,
		`CREATE INDEX IF NOT EXISTS idx_resource_costs_service ON resource_costs(service_name)`,
	}

	for _, schema := range schemas {
		if _, err := p.db.Exec(schema); err != nil {
			return fmt.Errorf("failed to execute schema: %w", err)
		}
	}

	log.Println("📋 Database schema initialized")
	return nil
}

// InsertDailyCostSummary inserts or updates a daily cost summary
func (p *PostgresStore) InsertDailyCostSummary(summary DailyCostSummary) error {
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

	_, err := p.db.Exec(query,
		summary.Date,
		summary.Service,
		summary.TotalCost,
		summary.TotalUsageAmount,
		summary.RecordCount,
		summary.AvgCostPerUnit,
	)

	if err != nil {
		return fmt.Errorf("failed to insert daily cost summary: %w", err)
	}

	return nil
}

// InsertResourceCost inserts a resource cost record
func (p *PostgresStore) InsertResourceCost(resource ResourceCost) error {
	// Convert tags map to JSON
	tagsJSON, err := json.Marshal(resource.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	query := `
		INSERT INTO resource_costs 
		(usage_date, service_name, resource_id, availability_zone, usage_type, total_cost, usage_amount, tags)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err = p.db.Exec(query,
		resource.Date,
		resource.Service,
		resource.ResourceID,
		resource.Zone,
		resource.UsageType,
		resource.Cost,
		resource.UsageAmount,
		tagsJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to insert resource cost: %w", err)
	}

	return nil
}

// StartIngestionJob creates a new ingestion job record
func (p *PostgresStore) StartIngestionJob(sourceFile string) (string, error) {
	jobID := uuid.New().String()

	query := `
		INSERT INTO ingestion_jobs (job_id, source_file, status, started_at)
		VALUES ($1, $2, 'started', CURRENT_TIMESTAMP)
	`

	_, err := p.db.Exec(query, jobID, sourceFile)
	if err != nil {
		return "", fmt.Errorf("failed to start ingestion job: %w", err)
	}

	log.Printf("🚀 Started ingestion job: %s", jobID)
	return jobID, nil
}

// UpdateIngestionJob updates an ingestion job with progress or completion
func (p *PostgresStore) UpdateIngestionJob(jobID, status string, recordsProcessed, recordsInserted int, errorMessage string) error {
	var query string
	var args []interface{}

	if status == "completed" || status == "failed" {
		query = `
			UPDATE ingestion_jobs 
			SET status = $1, records_processed = $2, records_inserted = $3, 
				error_message = $4, completed_at = CURRENT_TIMESTAMP,
				processing_time_seconds = EXTRACT(EPOCH FROM (CURRENT_TIMESTAMP - started_at))
			WHERE job_id = $5
		`
		args = []interface{}{status, recordsProcessed, recordsInserted, errorMessage, jobID}
	} else {
		query = `
			UPDATE ingestion_jobs 
			SET status = $1, records_processed = $2, records_inserted = $3, error_message = $4
			WHERE job_id = $5
		`
		args = []interface{}{status, recordsProcessed, recordsInserted, errorMessage, jobID}
	}

	_, err := p.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update ingestion job: %w", err)
	}

	return nil
}

// GetCostSummary retrieves cost summary data for a date range
func (p *PostgresStore) GetCostSummary(startDate, endDate time.Time) ([]DailyCostSummary, error) {
	query := `
		SELECT usage_date, service_name, total_cost, total_usage_amount, record_count, 
			   COALESCE(avg_cost_per_unit, 0) as avg_cost_per_unit
		FROM daily_cost_summary 
		WHERE usage_date BETWEEN $1 AND $2
		ORDER BY usage_date DESC, total_cost DESC
	`

	rows, err := p.db.Query(query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to query cost summary: %w", err)
	}
	defer rows.Close()

	var summaries []DailyCostSummary
	for rows.Next() {
		var summary DailyCostSummary
		err := rows.Scan(
			&summary.Date,
			&summary.Service,
			&summary.TotalCost,
			&summary.TotalUsageAmount,
			&summary.RecordCount,
			&summary.AvgCostPerUnit,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan cost summary: %w", err)
		}
		summaries = append(summaries, summary)
	}

	return summaries, nil
}

// GetTotalCostByService gets total cost by service for a date range
func (p *PostgresStore) GetTotalCostByService(startDate, endDate time.Time) (map[string]float64, error) {
	query := `
		SELECT service_name, SUM(total_cost) as total_cost
		FROM daily_cost_summary 
		WHERE usage_date BETWEEN $1 AND $2
		GROUP BY service_name
		ORDER BY total_cost DESC
	`

	rows, err := p.db.Query(query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to query service costs: %w", err)
	}
	defer rows.Close()

	serviceCosts := make(map[string]float64)
	for rows.Next() {
		var service string
		var cost float64
		err := rows.Scan(&service, &cost)
		if err != nil {
			return nil, fmt.Errorf("failed to scan service cost: %w", err)
		}
		serviceCosts[service] = cost
	}

	return serviceCosts, nil
}

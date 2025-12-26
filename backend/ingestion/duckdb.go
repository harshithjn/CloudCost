package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/marcboeker/go-duckdb"
)

// CostRecord represents a single cost record from CUR data
type CostRecord struct {
	Date         time.Time
	Service      string
	ResourceID   string
	UsageType    string
	Zone         string
	Cost         float64
	UsageAmount  float64
	RecordCount  int
}

// DailyCostSummary represents aggregated daily cost data
type DailyCostSummary struct {
	Date              time.Time
	Service           string
	TotalCost         float64
	TotalUsageAmount  float64
	RecordCount       int
	AvgCostPerUnit    float64
}

// ResourceCost represents resource-level cost data
type ResourceCost struct {
	Date         time.Time
	Service      string
	ResourceID   string
	Zone         string
	UsageType    string
	Cost         float64
	UsageAmount  float64
	Tags         map[string]string
}

// DuckDBAnalyzer handles DuckDB operations for cost analysis
type DuckDBAnalyzer struct {
	db *sql.DB
}

// NewDuckDBAnalyzer creates a new DuckDB analyzer instance
func NewDuckDBAnalyzer() (*DuckDBAnalyzer, error) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		return nil, fmt.Errorf("failed to open DuckDB: %w", err)
	}

	analyzer := &DuckDBAnalyzer{db: db}
	
	// Initialize DuckDB with required extensions
	if err := analyzer.initializeExtensions(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize DuckDB extensions: %w", err)
	}

	return analyzer, nil
}

// Close closes the DuckDB connection
func (d *DuckDBAnalyzer) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// initializeExtensions loads required DuckDB extensions
func (d *DuckDBAnalyzer) initializeExtensions() error {
	extensions := []string{
		"INSTALL httpfs; LOAD httpfs;",
		"INSTALL parquet; LOAD parquet;",
	}

	for _, ext := range extensions {
		if _, err := d.db.Exec(ext); err != nil {
			return fmt.Errorf("failed to load extension %s: %w", ext, err)
		}
	}

	log.Println("✅ DuckDB extensions loaded successfully")
	return nil
}

// AnalyzeCostDataFromFile analyzes cost data from a local Parquet file
func (d *DuckDBAnalyzer) AnalyzeCostDataFromFile(filePath string) ([]DailyCostSummary, error) {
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

	rows, err := d.db.Query(query, filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to query cost data: %w", err)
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

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	log.Printf("📊 Analyzed %d daily cost summaries from %s", len(summaries), filePath)
	return summaries, nil
}

// AnalyzeResourceCostsFromFile analyzes resource-level costs from a local Parquet file
func (d *DuckDBAnalyzer) AnalyzeResourceCostsFromFile(filePath string) ([]ResourceCost, error) {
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
	HAVING total_cost > 0.01  -- Filter out very small costs
	ORDER BY usage_date DESC, total_cost DESC
	LIMIT 1000;  -- Limit for performance
	`

	rows, err := d.db.Query(query, filePath)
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

		// Initialize empty tags map for now
		resource.Tags = make(map[string]string)

		resources = append(resources, resource)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating resource rows: %w", err)
	}

	log.Printf("🔍 Analyzed %d resource cost records from %s", len(resources), filePath)
	return resources, nil
}

// AnalyzeCostDataFromS3 analyzes cost data directly from S3 (for Phase 3)
func (d *DuckDBAnalyzer) AnalyzeCostDataFromS3(s3Path string, config *Config) ([]DailyCostSummary, error) {
	// Set AWS credentials if provided
	if config.AWSAccessKeyID != "" && config.AWSSecretAccessKey != "" {
		_, err := d.db.Exec("SET s3_access_key_id = ?", config.AWSAccessKeyID)
		if err != nil {
			return nil, fmt.Errorf("failed to set AWS access key: %w", err)
		}

		_, err = d.db.Exec("SET s3_secret_access_key = ?", config.AWSSecretAccessKey)
		if err != nil {
			return nil, fmt.Errorf("failed to set AWS secret key: %w", err)
		}

		_, err = d.db.Exec("SET s3_region = ?", config.AWSRegion)
		if err != nil {
			return nil, fmt.Errorf("failed to set AWS region: %w", err)
		}
	}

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

	rows, err := d.db.Query(query, s3Path)
	if err != nil {
		return nil, fmt.Errorf("failed to query S3 cost data: %w", err)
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
			return nil, fmt.Errorf("failed to scan S3 row: %w", err)
		}

		if avgCostPerUnit.Valid {
			summary.AvgCostPerUnit = avgCostPerUnit.Float64
		}

		summaries = append(summaries, summary)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating S3 rows: %w", err)
	}

	log.Printf("☁️ Analyzed %d daily cost summaries from S3: %s", len(summaries), s3Path)
	return summaries, nil
}

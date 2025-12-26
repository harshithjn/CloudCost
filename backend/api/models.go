package main

import (
	"time"
)

// API Response Models

// APIResponse is the standard API response wrapper
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

// IngestRequest represents an ingestion request
type IngestRequest struct {
	Source     string `json:"source"`      // "s3" or "local"
	FilePath   string `json:"file_path"`   // S3 path or local file path
	ForceRerun bool   `json:"force_rerun"` // Force reprocessing even if already processed
}

// IngestResponse represents an ingestion response
type IngestResponse struct {
	JobID             string    `json:"job_id"`
	Status            string    `json:"status"`
	Message           string    `json:"message"`
	RecordsProcessed  int       `json:"records_processed"`
	RecordsInserted   int       `json:"records_inserted"`
	ProcessingTimeMs  int64     `json:"processing_time_ms"`
	StartedAt         time.Time `json:"started_at"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
}

// CostSummaryRequest represents a cost summary request
type CostSummaryRequest struct {
	StartDate string   `json:"start_date"` // YYYY-MM-DD format
	EndDate   string   `json:"end_date"`   // YYYY-MM-DD format
	Services  []string `json:"services"`   // Filter by specific services
	GroupBy   string   `json:"group_by"`   // "day", "service", "resource"
}

// DailyCostSummary represents daily cost data
type DailyCostSummary struct {
	Date              time.Time `json:"date"`
	Service           string    `json:"service"`
	TotalCost         float64   `json:"total_cost"`
	TotalUsageAmount  float64   `json:"total_usage_amount"`
	RecordCount       int       `json:"record_count"`
	AvgCostPerUnit    float64   `json:"avg_cost_per_unit"`
}

// ServiceCostSummary represents service-level cost aggregation
type ServiceCostSummary struct {
	Service     string  `json:"service"`
	TotalCost   float64 `json:"total_cost"`
	Percentage  float64 `json:"percentage"`
	DaysActive  int     `json:"days_active"`
	AvgDailyCost float64 `json:"avg_daily_cost"`
}

// CostSummaryResponse represents the cost summary API response
type CostSummaryResponse struct {
	Summary struct {
		TotalCost    float64 `json:"total_cost"`
		ServicesUsed int     `json:"services_used"`
		DateRange    struct {
			StartDate time.Time `json:"start_date"`
			EndDate   time.Time `json:"end_date"`
		} `json:"date_range"`
	} `json:"summary"`
	DailyCosts   []DailyCostSummary   `json:"daily_costs"`
	ServiceCosts []ServiceCostSummary `json:"service_costs"`
}

// ResourceCost represents resource-level cost data
type ResourceCost struct {
	Date         time.Time         `json:"date"`
	Service      string            `json:"service"`
	ResourceID   string            `json:"resource_id"`
	Zone         string            `json:"availability_zone"`
	UsageType    string            `json:"usage_type"`
	Cost         float64           `json:"cost"`
	UsageAmount  float64           `json:"usage_amount"`
	Tags         map[string]string `json:"tags"`
}

// DailyCostResponse represents daily cost breakdown
type DailyCostResponse struct {
	Date         time.Time `json:"date"`
	TotalCost    float64   `json:"total_cost"`
	ServiceCount int       `json:"service_count"`
	TopServices  []struct {
		Service string  `json:"service"`
		Cost    float64 `json:"cost"`
	} `json:"top_services"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
	Database  struct {
		Connected bool   `json:"connected"`
		Status    string `json:"status"`
	} `json:"database"`
	Services struct {
		DuckDB     bool `json:"duckdb"`
		PostgreSQL bool `json:"postgresql"`
	} `json:"services"`
}

// JobStatus represents ingestion job status
type JobStatus struct {
	JobID             string     `json:"job_id"`
	Status            string     `json:"status"`
	SourceFile        string     `json:"source_file"`
	RecordsProcessed  int        `json:"records_processed"`
	RecordsInserted   int        `json:"records_inserted"`
	ProcessingTimeMs  int64      `json:"processing_time_ms"`
	ErrorMessage      string     `json:"error_message,omitempty"`
	StartedAt         time.Time  `json:"started_at"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
}
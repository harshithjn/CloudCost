package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// DatabaseService handles all database operations for the API
type DatabaseService struct {
	db *sql.DB
}

// NewDatabaseService creates a new database service instance
func NewDatabaseService(dsn string) (*DatabaseService, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open PostgreSQL connection: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}

	service := &DatabaseService{db: db}
	log.Println("✅ Database service connected")
	return service, nil
}

// Close closes the database connection
func (d *DatabaseService) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// HealthCheck checks database connectivity
func (d *DatabaseService) HealthCheck() (bool, string) {
	if err := d.db.Ping(); err != nil {
		return false, fmt.Sprintf("Database connection failed: %v", err)
	}
	return true, "Connected"
}

// GetCostSummary retrieves cost summary data for a date range
func (d *DatabaseService) GetCostSummary(startDate, endDate time.Time, services []string) (*CostSummaryResponse, error) {
	response := &CostSummaryResponse{}

	// Build service filter
	serviceFilter := ""
	args := []interface{}{startDate, endDate}
	if len(services) > 0 {
		serviceFilter = " AND service_name = ANY($3)"
		// Convert services slice to PostgreSQL array format
		serviceArray := fmt.Sprintf("{%s}", joinStrings(services, ","))
		args = append(args, serviceArray)
	}

	// Get daily costs
	dailyQuery := fmt.Sprintf(`
		SELECT usage_date, service_name, total_cost, total_usage_amount, record_count, 
			   COALESCE(avg_cost_per_unit, 0) as avg_cost_per_unit
		FROM daily_cost_summary 
		WHERE usage_date BETWEEN $1 AND $2 %s
		ORDER BY usage_date DESC, total_cost DESC
	`, serviceFilter)

	rows, err := d.db.Query(dailyQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query daily costs: %w", err)
	}
	defer rows.Close()

	var dailyCosts []DailyCostSummary
	totalCost := 0.0
	servicesUsed := make(map[string]bool)

	for rows.Next() {
		var daily DailyCostSummary
		err := rows.Scan(
			&daily.Date,
			&daily.Service,
			&daily.TotalCost,
			&daily.TotalUsageAmount,
			&daily.RecordCount,
			&daily.AvgCostPerUnit,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan daily cost: %w", err)
		}
		dailyCosts = append(dailyCosts, daily)
		totalCost += daily.TotalCost
		servicesUsed[daily.Service] = true
	}

	// Get service-level aggregations
	serviceQuery := fmt.Sprintf(`
		SELECT service_name, 
			   SUM(total_cost) as total_cost,
			   AVG(total_cost) as avg_daily_cost,
			   COUNT(DISTINCT usage_date) as days_active
		FROM daily_cost_summary 
		WHERE usage_date BETWEEN $1 AND $2 %s
		GROUP BY service_name 
		ORDER BY total_cost DESC
	`, serviceFilter)

	serviceRows, err := d.db.Query(serviceQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query service costs: %w", err)
	}
	defer serviceRows.Close()

	var serviceCosts []ServiceCostSummary
	for serviceRows.Next() {
		var service ServiceCostSummary
		err := serviceRows.Scan(
			&service.Service,
			&service.TotalCost,
			&service.AvgDailyCost,
			&service.DaysActive,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan service cost: %w", err)
		}
		
		// Calculate percentage
		if totalCost > 0 {
			service.Percentage = (service.TotalCost / totalCost) * 100
		}
		
		serviceCosts = append(serviceCosts, service)
	}

	// Build response
	response.Summary.TotalCost = totalCost
	response.Summary.ServicesUsed = len(servicesUsed)
	response.Summary.DateRange.StartDate = startDate
	response.Summary.DateRange.EndDate = endDate
	response.DailyCosts = dailyCosts
	response.ServiceCosts = serviceCosts

	return response, nil
}

// GetDailyCosts retrieves daily cost breakdown
func (d *DatabaseService) GetDailyCosts(startDate, endDate time.Time, limit int) ([]DailyCostResponse, error) {
	query := `
		SELECT usage_date, 
			   SUM(total_cost) as daily_total,
			   COUNT(DISTINCT service_name) as service_count
		FROM daily_cost_summary 
		WHERE usage_date BETWEEN $1 AND $2
		GROUP BY usage_date 
		ORDER BY usage_date DESC
		LIMIT $3
	`

	rows, err := d.db.Query(query, startDate, endDate, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query daily costs: %w", err)
	}
	defer rows.Close()

	var dailyCosts []DailyCostResponse
	for rows.Next() {
		var daily DailyCostResponse
		err := rows.Scan(&daily.Date, &daily.TotalCost, &daily.ServiceCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan daily cost: %w", err)
		}

		// Get top services for this date
		topServicesQuery := `
			SELECT service_name, total_cost
			FROM daily_cost_summary 
			WHERE usage_date = $1
			ORDER BY total_cost DESC
			LIMIT 5
		`
		
		serviceRows, err := d.db.Query(topServicesQuery, daily.Date)
		if err != nil {
			log.Printf("Warning: failed to get top services for %s: %v", daily.Date, err)
		} else {
			for serviceRows.Next() {
				var service, cost string
				if err := serviceRows.Scan(&service, &cost); err == nil {
					if costFloat, err := parseFloat(cost); err == nil {
						daily.TopServices = append(daily.TopServices, struct {
							Service string  `json:"service"`
							Cost    float64 `json:"cost"`
						}{Service: service, Cost: costFloat})
					}
				}
			}
			serviceRows.Close()
		}

		dailyCosts = append(dailyCosts, daily)
	}

	return dailyCosts, nil
}

// GetJobStatus retrieves ingestion job status
func (d *DatabaseService) GetJobStatus(jobID string) (*JobStatus, error) {
	query := `
		SELECT job_id, status, source_file, records_processed, records_inserted,
			   COALESCE(processing_time_seconds * 1000, 0) as processing_time_ms,
			   COALESCE(error_message, '') as error_message,
			   started_at, completed_at
		FROM ingestion_jobs 
		WHERE job_id = $1
	`

	var job JobStatus
	var completedAt sql.NullTime

	err := d.db.QueryRow(query, jobID).Scan(
		&job.JobID,
		&job.Status,
		&job.SourceFile,
		&job.RecordsProcessed,
		&job.RecordsInserted,
		&job.ProcessingTimeMs,
		&job.ErrorMessage,
		&job.StartedAt,
		&completedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("job not found: %s", jobID)
		}
		return nil, fmt.Errorf("failed to query job status: %w", err)
	}

	if completedAt.Valid {
		job.CompletedAt = &completedAt.Time
	}

	return &job, nil
}

// GetRecentJobs retrieves recent ingestion jobs
func (d *DatabaseService) GetRecentJobs(limit int) ([]JobStatus, error) {
	query := `
		SELECT job_id, status, source_file, records_processed, records_inserted,
			   COALESCE(processing_time_seconds * 1000, 0) as processing_time_ms,
			   COALESCE(error_message, '') as error_message,
			   started_at, completed_at
		FROM ingestion_jobs 
		ORDER BY started_at DESC
		LIMIT $1
	`

	rows, err := d.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent jobs: %w", err)
	}
	defer rows.Close()

	var jobs []JobStatus
	for rows.Next() {
		var job JobStatus
		var completedAt sql.NullTime

		err := rows.Scan(
			&job.JobID,
			&job.Status,
			&job.SourceFile,
			&job.RecordsProcessed,
			&job.RecordsInserted,
			&job.ProcessingTimeMs,
			&job.ErrorMessage,
			&job.StartedAt,
			&completedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}

		if completedAt.Valid {
			job.CompletedAt = &completedAt.Time
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}

// Helper functions
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

func parseFloat(s string) (float64, error) {
	// Simple float parsing - in production, use strconv.ParseFloat
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}
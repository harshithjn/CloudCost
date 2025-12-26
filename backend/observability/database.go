package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// DatabaseService handles database operations for observability
type DatabaseService struct {
	db *sql.DB
}

// NewDatabaseService creates a new database service
func NewDatabaseService(dsn string) (*DatabaseService, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	service := &DatabaseService{db: db}
	
	// Initialize database schema
	if err := service.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return service, nil
}

// Close closes the database connection
func (d *DatabaseService) Close() error {
	return d.db.Close()
}

// initSchema creates the necessary tables for observability
func (d *DatabaseService) initSchema() error {
	queries := []string{
		// Service health tracking
		`CREATE TABLE IF NOT EXISTS service_health (
			id SERIAL PRIMARY KEY,
			service_name VARCHAR(100) NOT NULL,
			status VARCHAR(20) NOT NULL,
			response_time_ms INTEGER,
			error_message TEXT,
			version VARCHAR(50),
			uptime_seconds BIGINT,
			dependencies JSONB,
			checked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Metrics storage
		`CREATE TABLE IF NOT EXISTS metrics (
			id SERIAL PRIMARY KEY,
			name VARCHAR(200) NOT NULL,
			value DOUBLE PRECISION NOT NULL,
			labels JSONB,
			service_name VARCHAR(100),
			metric_type VARCHAR(50),
			description TEXT,
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Alerts
		`CREATE TABLE IF NOT EXISTS alerts (
			id SERIAL PRIMARY KEY,
			name VARCHAR(200) NOT NULL,
			description TEXT,
			condition_text TEXT NOT NULL,
			severity VARCHAR(20) NOT NULL,
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			service_name VARCHAR(100),
			value DOUBLE PRECISION,
			threshold DOUBLE PRECISION,
			labels JSONB,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			resolved_at TIMESTAMP
		)`,

		// Log entries
		`CREATE TABLE IF NOT EXISTS log_entries (
			id SERIAL PRIMARY KEY,
			level VARCHAR(20) NOT NULL,
			message TEXT NOT NULL,
			service_name VARCHAR(100),
			component VARCHAR(100),
			labels JSONB,
			trace_id VARCHAR(100),
			error_text TEXT,
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Performance metrics
		`CREATE TABLE IF NOT EXISTS performance_metrics (
			id SERIAL PRIMARY KEY,
			service_name VARCHAR(100) NOT NULL,
			endpoint VARCHAR(200),
			request_count BIGINT DEFAULT 0,
			error_count BIGINT DEFAULT 0,
			avg_response_time_ms INTEGER,
			p95_response_time_ms INTEGER,
			p99_response_time_ms INTEGER,
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// Business metrics
		`CREATE TABLE IF NOT EXISTS business_metrics (
			id SERIAL PRIMARY KEY,
			total_cost_analyzed DOUBLE PRECISION DEFAULT 0,
			recommendations_generated BIGINT DEFAULT 0,
			automation_savings DOUBLE PRECISION DEFAULT 0,
			forecast_accuracy DOUBLE PRECISION DEFAULT 0,
			data_processing_rate DOUBLE PRECISION DEFAULT 0,
			user_satisfaction_score DOUBLE PRECISION DEFAULT 0,
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,

		// System metrics
		`CREATE TABLE IF NOT EXISTS system_metrics (
			id SERIAL PRIMARY KEY,
			cpu_usage_percent DOUBLE PRECISION,
			memory_usage_percent DOUBLE PRECISION,
			disk_usage_percent DOUBLE PRECISION,
			network_bytes_in BIGINT,
			network_bytes_out BIGINT,
			load_average DOUBLE PRECISION,
			uptime_seconds BIGINT,
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	// Create indexes
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_service_health_service_name ON service_health(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_service_health_checked_at ON service_health(checked_at)`,
		`CREATE INDEX IF NOT EXISTS idx_metrics_name ON metrics(name)`,
		`CREATE INDEX IF NOT EXISTS idx_metrics_service_name ON metrics(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_metrics_timestamp ON metrics(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_alerts_status ON alerts(status)`,
		`CREATE INDEX IF NOT EXISTS idx_alerts_service_name ON alerts(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_log_entries_level ON log_entries(level)`,
		`CREATE INDEX IF NOT EXISTS idx_log_entries_service_name ON log_entries(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_log_entries_timestamp ON log_entries(timestamp)`,
		`CREATE INDEX IF NOT EXISTS idx_performance_metrics_service_name ON performance_metrics(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_performance_metrics_timestamp ON performance_metrics(timestamp)`,
	}

	// Execute table creation queries
	for _, query := range queries {
		if _, err := d.db.Exec(query); err != nil {
			return fmt.Errorf("failed to execute query: %w", err)
		}
	}

	// Execute index creation queries
	for _, index := range indexes {
		if _, err := d.db.Exec(index); err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}

// RecordServiceHealth records service health status
func (d *DatabaseService) RecordServiceHealth(health ServiceHealth) error {
	dependenciesJSON, _ := json.Marshal(health.Dependencies)
	
	query := `
		INSERT INTO service_health (
			service_name, status, response_time_ms, error_message, 
			version, uptime_seconds, dependencies, checked_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	
	_, err := d.db.Exec(query,
		health.ServiceName,
		health.Status,
		health.ResponseTime.Milliseconds(),
		health.ErrorMessage,
		health.Version,
		int64(health.Uptime.Seconds()),
		dependenciesJSON,
		health.LastChecked,
	)
	
	return err
}

// GetLatestServiceHealth gets the latest health status for all services
func (d *DatabaseService) GetLatestServiceHealth() (map[string]ServiceHealth, error) {
	query := `
		SELECT DISTINCT ON (service_name) 
			service_name, status, response_time_ms, error_message, 
			version, uptime_seconds, dependencies, checked_at
		FROM service_health 
		ORDER BY service_name, checked_at DESC`
	
	rows, err := d.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	healthMap := make(map[string]ServiceHealth)
	
	for rows.Next() {
		var health ServiceHealth
		var responseTimeMs int
		var uptimeSeconds int64
		var dependenciesJSON []byte
		
		err := rows.Scan(
			&health.ServiceName,
			&health.Status,
			&responseTimeMs,
			&health.ErrorMessage,
			&health.Version,
			&uptimeSeconds,
			&dependenciesJSON,
			&health.LastChecked,
		)
		if err != nil {
			return nil, err
		}
		
		health.ResponseTime = time.Duration(responseTimeMs) * time.Millisecond
		health.Uptime = time.Duration(uptimeSeconds) * time.Second
		
		if len(dependenciesJSON) > 0 {
			json.Unmarshal(dependenciesJSON, &health.Dependencies)
		}
		
		healthMap[health.ServiceName] = health
	}
	
	return healthMap, nil
}

// RecordMetric records a metric value
func (d *DatabaseService) RecordMetric(metric Metric) error {
	labelsJSON, _ := json.Marshal(metric.Labels)
	
	query := `
		INSERT INTO metrics (
			name, value, labels, service_name, metric_type, description, timestamp
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	
	_, err := d.db.Exec(query,
		metric.Name,
		metric.Value,
		labelsJSON,
		metric.ServiceName,
		metric.MetricType,
		metric.Description,
		metric.Timestamp,
	)
	
	return err
}

// GetMetrics retrieves metrics with optional filtering
func (d *DatabaseService) GetMetrics(serviceName string, metricName string, since time.Time, limit int) ([]Metric, error) {
	query := `
		SELECT id, name, value, labels, service_name, metric_type, description, timestamp
		FROM metrics 
		WHERE ($1 = '' OR service_name = $1)
		AND ($2 = '' OR name = $2)
		AND timestamp >= $3
		ORDER BY timestamp DESC
		LIMIT $4`
	
	rows, err := d.db.Query(query, serviceName, metricName, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []Metric
	
	for rows.Next() {
		var metric Metric
		var labelsJSON []byte
		
		err := rows.Scan(
			&metric.ID,
			&metric.Name,
			&metric.Value,
			&labelsJSON,
			&metric.ServiceName,
			&metric.MetricType,
			&metric.Description,
			&metric.Timestamp,
		)
		if err != nil {
			return nil, err
		}
		
		if len(labelsJSON) > 0 {
			json.Unmarshal(labelsJSON, &metric.Labels)
		}
		
		metrics = append(metrics, metric)
	}
	
	return metrics, nil
}

// CreateAlert creates a new alert
func (d *DatabaseService) CreateAlert(alert Alert) (int, error) {
	labelsJSON, _ := json.Marshal(alert.Labels)
	
	query := `
		INSERT INTO alerts (
			name, description, condition_text, severity, status, 
			service_name, value, threshold, labels
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id`
	
	var id int
	err := d.db.QueryRow(query,
		alert.Name,
		alert.Description,
		alert.Condition,
		alert.Severity,
		alert.Status,
		alert.ServiceName,
		alert.Value,
		alert.Threshold,
		labelsJSON,
	).Scan(&id)
	
	return id, err
}

// GetActiveAlerts retrieves all active alerts
func (d *DatabaseService) GetActiveAlerts() ([]Alert, error) {
	query := `
		SELECT id, name, description, condition_text, severity, status,
			service_name, value, threshold, labels, created_at, updated_at, resolved_at
		FROM alerts 
		WHERE status = 'active'
		ORDER BY created_at DESC`
	
	rows, err := d.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []Alert
	
	for rows.Next() {
		var alert Alert
		var labelsJSON []byte
		
		err := rows.Scan(
			&alert.ID,
			&alert.Name,
			&alert.Description,
			&alert.Condition,
			&alert.Severity,
			&alert.Status,
			&alert.ServiceName,
			&alert.Value,
			&alert.Threshold,
			&labelsJSON,
			&alert.CreatedAt,
			&alert.UpdatedAt,
			&alert.ResolvedAt,
		)
		if err != nil {
			return nil, err
		}
		
		if len(labelsJSON) > 0 {
			json.Unmarshal(labelsJSON, &alert.Labels)
		}
		
		alerts = append(alerts, alert)
	}
	
	return alerts, nil
}

// ResolveAlert marks an alert as resolved
func (d *DatabaseService) ResolveAlert(alertID int) error {
	query := `
		UPDATE alerts 
		SET status = 'resolved', resolved_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1`
	
	_, err := d.db.Exec(query, alertID)
	return err
}

// RecordLogEntry records a log entry
func (d *DatabaseService) RecordLogEntry(entry LogEntry) error {
	labelsJSON, _ := json.Marshal(entry.Labels)
	
	query := `
		INSERT INTO log_entries (
			level, message, service_name, component, labels, trace_id, error_text, timestamp
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	
	_, err := d.db.Exec(query,
		entry.Level,
		entry.Message,
		entry.ServiceName,
		entry.Component,
		labelsJSON,
		entry.TraceID,
		entry.Error,
		entry.Timestamp,
	)
	
	return err
}

// GetLogEntries retrieves log entries with filtering
func (d *DatabaseService) GetLogEntries(serviceName, level string, since time.Time, limit int) ([]LogEntry, error) {
	query := `
		SELECT id, level, message, service_name, component, labels, trace_id, error_text, timestamp
		FROM log_entries 
		WHERE ($1 = '' OR service_name = $1)
		AND ($2 = '' OR level = $2)
		AND timestamp >= $3
		ORDER BY timestamp DESC
		LIMIT $4`
	
	rows, err := d.db.Query(query, serviceName, level, since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []LogEntry
	
	for rows.Next() {
		var entry LogEntry
		var labelsJSON []byte
		
		err := rows.Scan(
			&entry.ID,
			&entry.Level,
			&entry.Message,
			&entry.ServiceName,
			&entry.Component,
			&labelsJSON,
			&entry.TraceID,
			&entry.Error,
			&entry.Timestamp,
		)
		if err != nil {
			return nil, err
		}
		
		if len(labelsJSON) > 0 {
			json.Unmarshal(labelsJSON, &entry.Labels)
		}
		
		entries = append(entries, entry)
	}
	
	return entries, nil
}

// RecordPerformanceMetrics records performance metrics
func (d *DatabaseService) RecordPerformanceMetrics(metrics PerformanceMetrics) error {
	query := `
		INSERT INTO performance_metrics (
			service_name, endpoint, request_count, error_count,
			avg_response_time_ms, p95_response_time_ms, p99_response_time_ms, timestamp
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	
	_, err := d.db.Exec(query,
		metrics.ServiceName,
		metrics.Endpoint,
		metrics.RequestCount,
		metrics.ErrorCount,
		metrics.AverageResponseTime.Milliseconds(),
		metrics.P95ResponseTime.Milliseconds(),
		metrics.P99ResponseTime.Milliseconds(),
		metrics.Timestamp,
	)
	
	return err
}

// RecordBusinessMetrics records business KPI metrics
func (d *DatabaseService) RecordBusinessMetrics(metrics BusinessMetrics) error {
	query := `
		INSERT INTO business_metrics (
			total_cost_analyzed, recommendations_generated, automation_savings,
			forecast_accuracy, data_processing_rate, user_satisfaction_score, timestamp
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	
	_, err := d.db.Exec(query,
		metrics.TotalCostAnalyzed,
		metrics.RecommendationsGenerated,
		metrics.AutomationSavings,
		metrics.ForecastAccuracy,
		metrics.DataProcessingRate,
		metrics.UserSatisfactionScore,
		metrics.Timestamp,
	)
	
	return err
}

// GetLatestBusinessMetrics gets the most recent business metrics
func (d *DatabaseService) GetLatestBusinessMetrics() (*BusinessMetrics, error) {
	query := `
		SELECT total_cost_analyzed, recommendations_generated, automation_savings,
			forecast_accuracy, data_processing_rate, user_satisfaction_score, timestamp
		FROM business_metrics 
		ORDER BY timestamp DESC 
		LIMIT 1`
	
	var metrics BusinessMetrics
	err := d.db.QueryRow(query).Scan(
		&metrics.TotalCostAnalyzed,
		&metrics.RecommendationsGenerated,
		&metrics.AutomationSavings,
		&metrics.ForecastAccuracy,
		&metrics.DataProcessingRate,
		&metrics.UserSatisfactionScore,
		&metrics.Timestamp,
	)
	
	if err == sql.ErrNoRows {
		// Return default metrics if none exist
		return &BusinessMetrics{
			Timestamp: time.Now(),
		}, nil
	}
	
	return &metrics, err
}

// RecordSystemMetrics records system-level metrics
func (d *DatabaseService) RecordSystemMetrics(metrics SystemMetrics) error {
	query := `
		INSERT INTO system_metrics (
			cpu_usage_percent, memory_usage_percent, disk_usage_percent,
			network_bytes_in, network_bytes_out, load_average, uptime_seconds, timestamp
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	
	_, err := d.db.Exec(query,
		metrics.CPUUsagePercent,
		metrics.MemoryUsagePercent,
		metrics.DiskUsagePercent,
		metrics.NetworkBytesIn,
		metrics.NetworkBytesOut,
		metrics.LoadAverage,
		metrics.Uptime,
		time.Now(),
	)
	
	return err
}

// GetLatestSystemMetrics gets the most recent system metrics
func (d *DatabaseService) GetLatestSystemMetrics() (*SystemMetrics, error) {
	query := `
		SELECT cpu_usage_percent, memory_usage_percent, disk_usage_percent,
			network_bytes_in, network_bytes_out, load_average, uptime_seconds
		FROM system_metrics 
		ORDER BY timestamp DESC 
		LIMIT 1`
	
	var metrics SystemMetrics
	err := d.db.QueryRow(query).Scan(
		&metrics.CPUUsagePercent,
		&metrics.MemoryUsagePercent,
		&metrics.DiskUsagePercent,
		&metrics.NetworkBytesIn,
		&metrics.NetworkBytesOut,
		&metrics.LoadAverage,
		&metrics.Uptime,
	)
	
	if err == sql.ErrNoRows {
		// Return default metrics if none exist
		return &SystemMetrics{}, nil
	}
	
	return &metrics, err
}

// HealthCheck checks database connectivity
func (d *DatabaseService) HealthCheck() (bool, string) {
	if err := d.db.Ping(); err != nil {
		return false, fmt.Sprintf("Database ping failed: %v", err)
	}
	
	// Test a simple query
	var count int
	err := d.db.QueryRow("SELECT COUNT(*) FROM service_health").Scan(&count)
	if err != nil {
		return false, fmt.Sprintf("Database query failed: %v", err)
	}
	
	return true, "Database is healthy"
}

// CleanupOldData removes old data to prevent database bloat
func (d *DatabaseService) CleanupOldData(retentionDays int) error {
	cutoffDate := time.Now().AddDate(0, 0, -retentionDays)
	
	tables := []string{
		"service_health",
		"metrics",
		"log_entries",
		"performance_metrics",
		"system_metrics",
	}
	
	for _, table := range tables {
		query := fmt.Sprintf("DELETE FROM %s WHERE created_at < $1", table)
		result, err := d.db.Exec(query, cutoffDate)
		if err != nil {
			log.Printf("Failed to cleanup table %s: %v", table, err)
			continue
		}
		
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected > 0 {
			log.Printf("Cleaned up %d old records from %s", rowsAffected, table)
		}
	}
	
	return nil
}
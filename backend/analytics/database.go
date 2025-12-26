package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// DatabaseService handles all database operations for analytics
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
	
	// Initialize analytics schema
	if err := service.initializeAnalyticsSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize analytics schema: %w", err)
	}

	log.Println(" Analytics database service connected")
	return service, nil
}

// Close closes the database connection
func (d *DatabaseService) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// initializeAnalyticsSchema creates analytics tables if they don't exist
func (d *DatabaseService) initializeAnalyticsSchema() error {
	schemas := []string{
		// Cost spikes table
		`CREATE TABLE IF NOT EXISTS cost_spikes (
			id SERIAL PRIMARY KEY,
			detected_date DATE NOT NULL,
			service_name VARCHAR(100) NOT NULL,
			resource_id VARCHAR(200),
			spike_cost DECIMAL(12, 4) NOT NULL,
			baseline_cost DECIMAL(12, 4) NOT NULL,
			spike_multiplier DECIMAL(6, 2) NOT NULL,
			spike_reason VARCHAR(500),
			severity VARCHAR(20) NOT NULL DEFAULT 'medium',
			status VARCHAR(20) NOT NULL DEFAULT 'detected',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Service trends table
		`CREATE TABLE IF NOT EXISTS service_cost_trends (
			id SERIAL PRIMARY KEY,
			service_name VARCHAR(100) NOT NULL,
			week_start_date DATE NOT NULL,
			total_cost DECIMAL(12, 4) NOT NULL,
			avg_daily_cost DECIMAL(12, 4) NOT NULL,
			cost_change_percent DECIMAL(8, 2),
			trend_direction VARCHAR(20),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(service_name, week_start_date)
		)`,
		
		// Cost anomalies table
		`CREATE TABLE IF NOT EXISTS cost_anomalies (
			id SERIAL PRIMARY KEY,
			date DATE NOT NULL,
			service_name VARCHAR(100) NOT NULL,
			resource_id VARCHAR(200),
			anomaly_type VARCHAR(50) NOT NULL,
			cost DECIMAL(12, 4) NOT NULL,
			expected_cost DECIMAL(12, 4) NOT NULL,
			deviation DECIMAL(8, 2) NOT NULL,
			confidence DECIMAL(5, 2) NOT NULL,
			description TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Cost optimization opportunities table
		`CREATE TABLE IF NOT EXISTS cost_optimization_opportunities (
			id SERIAL PRIMARY KEY,
			service_name VARCHAR(100) NOT NULL,
			resource_id VARCHAR(200),
			opportunity_type VARCHAR(50) NOT NULL,
			current_cost DECIMAL(12, 4) NOT NULL,
			potential_savings DECIMAL(12, 4) NOT NULL,
			savings_percent DECIMAL(8, 2) NOT NULL,
			confidence DECIMAL(5, 2) NOT NULL,
			description TEXT,
			recommended_action TEXT,
			implementation_risk VARCHAR(20) DEFAULT 'medium',
			estimated_effort VARCHAR(20) DEFAULT 'medium',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Indexes for better performance
		`CREATE INDEX IF NOT EXISTS idx_cost_spikes_date ON cost_spikes(detected_date)`,
		`CREATE INDEX IF NOT EXISTS idx_cost_spikes_service ON cost_spikes(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_cost_spikes_severity ON cost_spikes(severity)`,
		`CREATE INDEX IF NOT EXISTS idx_service_trends_service ON service_cost_trends(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_service_trends_week ON service_cost_trends(week_start_date)`,
		`CREATE INDEX IF NOT EXISTS idx_anomalies_date ON cost_anomalies(date)`,
		`CREATE INDEX IF NOT EXISTS idx_anomalies_service ON cost_anomalies(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_opportunities_service ON cost_optimization_opportunities(service_name)`,
	}

	for _, schema := range schemas {
		if _, err := d.db.Exec(schema); err != nil {
			return fmt.Errorf("failed to execute analytics schema: %w", err)
		}
	}

	log.Println(" Analytics database schema initialized")
	return nil
}

// GetDailyCostData retrieves daily cost data for analysis
func (d *DatabaseService) GetDailyCostData(startDate, endDate time.Time) ([]DailyCostData, error) {
	query := `
		SELECT usage_date, service_name, total_cost, record_count
		FROM daily_cost_summary 
		WHERE usage_date BETWEEN $1 AND $2
		ORDER BY usage_date DESC, total_cost DESC
	`

	rows, err := d.db.Query(query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to query daily cost data: %w", err)
	}
	defer rows.Close()

	var data []DailyCostData
	for rows.Next() {
		var item DailyCostData
		err := rows.Scan(&item.Date, &item.ServiceName, &item.Cost, &item.RecordCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan daily cost data: %w", err)
		}
		data = append(data, item)
	}

	return data, nil
}

// InsertCostSpike inserts a detected cost spike
func (d *DatabaseService) InsertCostSpike(spike CostSpike) error {
	query := `
		INSERT INTO cost_spikes 
		(detected_date, service_name, resource_id, spike_cost, baseline_cost, 
		 spike_multiplier, spike_reason, severity, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	err := d.db.QueryRow(query,
		spike.DetectedDate,
		spike.ServiceName,
		spike.ResourceID,
		spike.SpikeCost,
		spike.BaselineCost,
		spike.SpikeMultiplier,
		spike.SpikeReason,
		spike.Severity,
		spike.Status,
	).Scan(&spike.ID)

	if err != nil {
		return fmt.Errorf("failed to insert cost spike: %w", err)
	}

	return nil
}

// GetCostSpikes retrieves cost spikes with optional filtering
func (d *DatabaseService) GetCostSpikes(startDate, endDate time.Time, severity string, limit int) ([]CostSpike, error) {
	query := `
		SELECT id, detected_date, service_name, COALESCE(resource_id, ''), 
			   spike_cost, baseline_cost, spike_multiplier, 
			   COALESCE(spike_reason, ''), severity, status, created_at
		FROM cost_spikes 
		WHERE detected_date BETWEEN $1 AND $2
	`
	args := []interface{}{startDate, endDate}

	if severity != "" {
		query += " AND severity = $3"
		args = append(args, severity)
	}

	query += " ORDER BY detected_date DESC, spike_cost DESC"
	
	if limit > 0 {
		if severity != "" {
			query += " LIMIT $4"
		} else {
			query += " LIMIT $3"
		}
		args = append(args, limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query cost spikes: %w", err)
	}
	defer rows.Close()

	var spikes []CostSpike
	for rows.Next() {
		var spike CostSpike
		err := rows.Scan(
			&spike.ID,
			&spike.DetectedDate,
			&spike.ServiceName,
			&spike.ResourceID,
			&spike.SpikeCost,
			&spike.BaselineCost,
			&spike.SpikeMultiplier,
			&spike.SpikeReason,
			&spike.Severity,
			&spike.Status,
			&spike.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan cost spike: %w", err)
		}
		spikes = append(spikes, spike)
	}

	return spikes, nil
}

// InsertServiceTrend inserts or updates a service trend
func (d *DatabaseService) InsertServiceTrend(trend ServiceTrend) error {
	query := `
		INSERT INTO service_cost_trends 
		(service_name, week_start_date, total_cost, avg_daily_cost, 
		 cost_change_percent, trend_direction)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (service_name, week_start_date) 
		DO UPDATE SET 
			total_cost = EXCLUDED.total_cost,
			avg_daily_cost = EXCLUDED.avg_daily_cost,
			cost_change_percent = EXCLUDED.cost_change_percent,
			trend_direction = EXCLUDED.trend_direction
		RETURNING id
	`

	err := d.db.QueryRow(query,
		trend.ServiceName,
		trend.WeekStartDate,
		trend.TotalCost,
		trend.AvgDailyCost,
		trend.CostChangePercent,
		trend.TrendDirection,
	).Scan(&trend.ID)

	if err != nil {
		return fmt.Errorf("failed to insert service trend: %w", err)
	}

	return nil
}

// GetServiceTrends retrieves service trends
func (d *DatabaseService) GetServiceTrends(startDate, endDate time.Time, serviceName string) ([]ServiceTrend, error) {
	query := `
		SELECT id, service_name, week_start_date, total_cost, avg_daily_cost,
			   COALESCE(cost_change_percent, 0), COALESCE(trend_direction, ''), created_at
		FROM service_cost_trends 
		WHERE week_start_date BETWEEN $1 AND $2
	`
	args := []interface{}{startDate, endDate}

	if serviceName != "" {
		query += " AND service_name = $3"
		args = append(args, serviceName)
	}

	query += " ORDER BY week_start_date DESC, total_cost DESC"

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query service trends: %w", err)
	}
	defer rows.Close()

	var trends []ServiceTrend
	for rows.Next() {
		var trend ServiceTrend
		err := rows.Scan(
			&trend.ID,
			&trend.ServiceName,
			&trend.WeekStartDate,
			&trend.TotalCost,
			&trend.AvgDailyCost,
			&trend.CostChangePercent,
			&trend.TrendDirection,
			&trend.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan service trend: %w", err)
		}
		trends = append(trends, trend)
	}

	return trends, nil
}

// InsertOptimizationOpportunity inserts a cost optimization opportunity
func (d *DatabaseService) InsertOptimizationOpportunity(opportunity CostOptimizationOpportunity) error {
	query := `
		INSERT INTO cost_optimization_opportunities 
		(service_name, resource_id, opportunity_type, current_cost, potential_savings,
		 savings_percent, confidence, description, recommended_action, 
		 implementation_risk, estimated_effort)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	err := d.db.QueryRow(query,
		opportunity.ServiceName,
		opportunity.ResourceID,
		opportunity.OpportunityType,
		opportunity.CurrentCost,
		opportunity.PotentialSavings,
		opportunity.SavingsPercent,
		opportunity.Confidence,
		opportunity.Description,
		opportunity.RecommendedAction,
		opportunity.ImplementationRisk,
		opportunity.EstimatedEffort,
	).Scan(&opportunity.ID)

	if err != nil {
		return fmt.Errorf("failed to insert optimization opportunity: %w", err)
	}

	return nil
}

// GetOptimizationOpportunities retrieves cost optimization opportunities
func (d *DatabaseService) GetOptimizationOpportunities(serviceName string, minSavings float64, limit int) ([]CostOptimizationOpportunity, error) {
	query := `
		SELECT id, service_name, COALESCE(resource_id, ''), opportunity_type,
			   current_cost, potential_savings, savings_percent, confidence,
			   COALESCE(description, ''), COALESCE(recommended_action, ''),
			   implementation_risk, estimated_effort, created_at
		FROM cost_optimization_opportunities 
		WHERE potential_savings >= $1
	`
	args := []interface{}{minSavings}

	if serviceName != "" {
		query += " AND service_name = $2"
		args = append(args, serviceName)
	}

	query += " ORDER BY potential_savings DESC"
	
	if limit > 0 {
		if serviceName != "" {
			query += " LIMIT $3"
		} else {
			query += " LIMIT $2"
		}
		args = append(args, limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query optimization opportunities: %w", err)
	}
	defer rows.Close()

	var opportunities []CostOptimizationOpportunity
	for rows.Next() {
		var opp CostOptimizationOpportunity
		err := rows.Scan(
			&opp.ID,
			&opp.ServiceName,
			&opp.ResourceID,
			&opp.OpportunityType,
			&opp.CurrentCost,
			&opp.PotentialSavings,
			&opp.SavingsPercent,
			&opp.Confidence,
			&opp.Description,
			&opp.RecommendedAction,
			&opp.ImplementationRisk,
			&opp.EstimatedEffort,
			&opp.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan optimization opportunity: %w", err)
		}
		opportunities = append(opportunities, opp)
	}

	return opportunities, nil
}

// DailyCostData represents daily cost data for analysis
type DailyCostData struct {
	Date        time.Time
	ServiceName string
	Cost        float64
	RecordCount int
}
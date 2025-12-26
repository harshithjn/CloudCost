package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// DatabaseService handles all database operations for recommendations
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
	
	// Initialize recommendations schema
	if err := service.initializeRecommendationsSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize recommendations schema: %w", err)
	}

	log.Println(" Recommendations database service connected")
	return service, nil
}

// Close closes the database connection
func (d *DatabaseService) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// initializeRecommendationsSchema creates recommendations tables if they don't exist
func (d *DatabaseService) initializeRecommendationsSchema() error {
	schemas := []string{
		// Recommendations table
		`CREATE TABLE IF NOT EXISTS recommendations (
			id SERIAL PRIMARY KEY,
			recommendation_type VARCHAR(100) NOT NULL,
			service_name VARCHAR(100) NOT NULL,
			resource_id VARCHAR(200),
			title VARCHAR(500) NOT NULL,
			description TEXT NOT NULL,
			current_cost DECIMAL(12, 4) NOT NULL,
			potential_savings DECIMAL(12, 4) NOT NULL,
			savings_percent DECIMAL(8, 2) NOT NULL,
			confidence DECIMAL(5, 2) NOT NULL,
			priority VARCHAR(20) NOT NULL DEFAULT 'medium',
			category VARCHAR(50) NOT NULL,
			implementation_steps JSONB,
			prerequisites JSONB,
			risks JSONB,
			estimated_effort VARCHAR(20) NOT NULL DEFAULT 'medium',
			time_to_implement VARCHAR(20) NOT NULL DEFAULT 'hours',
			impact_area VARCHAR(20) NOT NULL DEFAULT 'short_term',
			tags JSONB,
			metadata JSONB,
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP
		)`,
		
		// FinOps recommendations table
		`CREATE TABLE IF NOT EXISTS finops_recommendations (
			id SERIAL PRIMARY KEY,
			recommendation_type VARCHAR(100) NOT NULL,
			service_name VARCHAR(100) NOT NULL,
			resource_id VARCHAR(200),
			title VARCHAR(500) NOT NULL,
			description TEXT NOT NULL,
			business_justification TEXT,
			current_spend DECIMAL(12, 4) NOT NULL,
			projected_savings DECIMAL(12, 4) NOT NULL,
			roi DECIMAL(8, 2),
			payback_period VARCHAR(50),
			finops_category VARCHAR(50) NOT NULL,
			stakeholders JSONB,
			approval_required BOOLEAN DEFAULT false,
			compliance_impact TEXT,
			implementation_plan JSONB,
			metrics JSONB,
			status VARCHAR(20) NOT NULL DEFAULT 'active',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Recommendation rules table
		`CREATE TABLE IF NOT EXISTS recommendation_rules (
			id SERIAL PRIMARY KEY,
			rule_name VARCHAR(200) NOT NULL UNIQUE,
			service_name VARCHAR(100) NOT NULL,
			rule_type VARCHAR(50) NOT NULL,
			conditions JSONB NOT NULL,
			template JSONB NOT NULL,
			is_active BOOLEAN DEFAULT true,
			priority INTEGER DEFAULT 100,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Resource usage patterns table
		`CREATE TABLE IF NOT EXISTS resource_usage_patterns (
			id SERIAL PRIMARY KEY,
			resource_id VARCHAR(200) NOT NULL,
			service_name VARCHAR(100) NOT NULL,
			analysis_period_days INTEGER NOT NULL,
			total_cost DECIMAL(12, 4) NOT NULL,
			average_daily_cost DECIMAL(12, 4) NOT NULL,
			peak_daily_cost DECIMAL(12, 4) NOT NULL,
			min_daily_cost DECIMAL(12, 4) NOT NULL,
			utilization_score DECIMAL(5, 2) NOT NULL,
			consistency_score DECIMAL(5, 2) NOT NULL,
			growth_trend VARCHAR(20),
			growth_rate DECIMAL(8, 2),
			idle_days INTEGER DEFAULT 0,
			peak_usage_days INTEGER DEFAULT 0,
			usage_pattern VARCHAR(20),
			recommendation_score DECIMAL(5, 2) NOT NULL,
			last_analyzed TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(resource_id, service_name)
		)`,
		
		// Indexes for better performance
		`CREATE INDEX IF NOT EXISTS idx_recommendations_service ON recommendations(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_recommendations_type ON recommendations(recommendation_type)`,
		`CREATE INDEX IF NOT EXISTS idx_recommendations_priority ON recommendations(priority)`,
		`CREATE INDEX IF NOT EXISTS idx_recommendations_status ON recommendations(status)`,
		`CREATE INDEX IF NOT EXISTS idx_recommendations_created ON recommendations(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_finops_recommendations_service ON finops_recommendations(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_finops_recommendations_category ON finops_recommendations(finops_category)`,
		`CREATE INDEX IF NOT EXISTS idx_usage_patterns_service ON resource_usage_patterns(service_name)`,
		`CREATE INDEX IF NOT EXISTS idx_usage_patterns_score ON resource_usage_patterns(recommendation_score DESC)`,
	}

	for _, schema := range schemas {
		if _, err := d.db.Exec(schema); err != nil {
			return fmt.Errorf("failed to execute recommendations schema: %w", err)
		}
	}

	log.Println(" Recommendations database schema initialized")
	return nil
}

// InsertRecommendation inserts a new recommendation
func (d *DatabaseService) InsertRecommendation(rec Recommendation) error {
	// Convert slices and maps to JSON
	implementationStepsJSON, _ := json.Marshal(rec.ImplementationSteps)
	prerequisitesJSON, _ := json.Marshal(rec.Prerequisites)
	risksJSON, _ := json.Marshal(rec.Risks)
	tagsJSON, _ := json.Marshal(rec.Tags)
	metadataJSON, _ := json.Marshal(rec.Metadata)

	query := `
		INSERT INTO recommendations 
		(recommendation_type, service_name, resource_id, title, description,
		 current_cost, potential_savings, savings_percent, confidence, priority,
		 category, implementation_steps, prerequisites, risks, estimated_effort,
		 time_to_implement, impact_area, tags, metadata, status, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
		RETURNING id
	`

	err := d.db.QueryRow(query,
		rec.RecommendationType, rec.ServiceName, rec.ResourceID, rec.Title, rec.Description,
		rec.CurrentCost, rec.PotentialSavings, rec.SavingsPercent, rec.Confidence, rec.Priority,
		rec.Category, implementationStepsJSON, prerequisitesJSON, risksJSON, rec.EstimatedEffort,
		rec.TimeToImplement, rec.ImpactArea, tagsJSON, metadataJSON, rec.Status, rec.ExpiresAt,
	).Scan(&rec.ID)

	if err != nil {
		return fmt.Errorf("failed to insert recommendation: %w", err)
	}

	return nil
}

// GetRecommendations retrieves recommendations with optional filtering
func (d *DatabaseService) GetRecommendations(serviceName, priority, status string, limit int) ([]Recommendation, error) {
	query := `
		SELECT id, recommendation_type, service_name, COALESCE(resource_id, ''),
			   title, description, current_cost, potential_savings, savings_percent,
			   confidence, priority, category, 
			   COALESCE(implementation_steps, '[]'::jsonb),
			   COALESCE(prerequisites, '[]'::jsonb),
			   COALESCE(risks, '[]'::jsonb),
			   estimated_effort, time_to_implement, impact_area,
			   COALESCE(tags, '[]'::jsonb),
			   COALESCE(metadata, '{}'::jsonb),
			   status, created_at, updated_at, expires_at
		FROM recommendations 
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if serviceName != "" {
		argCount++
		query += fmt.Sprintf(" AND service_name = $%d", argCount)
		args = append(args, serviceName)
	}

	if priority != "" {
		argCount++
		query += fmt.Sprintf(" AND priority = $%d", argCount)
		args = append(args, priority)
	}

	if status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, status)
	}

	query += " ORDER BY potential_savings DESC, confidence DESC"
	
	if limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query recommendations: %w", err)
	}
	defer rows.Close()

	var recommendations []Recommendation
	for rows.Next() {
		var rec Recommendation
		var implementationStepsJSON, prerequisitesJSON, risksJSON, tagsJSON, metadataJSON []byte

		err := rows.Scan(
			&rec.ID, &rec.RecommendationType, &rec.ServiceName, &rec.ResourceID,
			&rec.Title, &rec.Description, &rec.CurrentCost, &rec.PotentialSavings, &rec.SavingsPercent,
			&rec.Confidence, &rec.Priority, &rec.Category,
			&implementationStepsJSON, &prerequisitesJSON, &risksJSON,
			&rec.EstimatedEffort, &rec.TimeToImplement, &rec.ImpactArea,
			&tagsJSON, &metadataJSON,
			&rec.Status, &rec.CreatedAt, &rec.UpdatedAt, &rec.ExpiresAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan recommendation: %w", err)
		}

		// Unmarshal JSON fields
		json.Unmarshal(implementationStepsJSON, &rec.ImplementationSteps)
		json.Unmarshal(prerequisitesJSON, &rec.Prerequisites)
		json.Unmarshal(risksJSON, &rec.Risks)
		json.Unmarshal(tagsJSON, &rec.Tags)
		json.Unmarshal(metadataJSON, &rec.Metadata)

		recommendations = append(recommendations, rec)
	}

	return recommendations, nil
}

// InsertFinOpsRecommendation inserts a new FinOps recommendation
func (d *DatabaseService) InsertFinOpsRecommendation(rec FinOpsRecommendation) error {
	// Convert complex fields to JSON
	stakeholdersJSON, _ := json.Marshal(rec.Stakeholders)
	implementationPlanJSON, _ := json.Marshal(rec.ImplementationPlan)
	metricsJSON, _ := json.Marshal(rec.Metrics)

	query := `
		INSERT INTO finops_recommendations 
		(recommendation_type, service_name, resource_id, title, description,
		 business_justification, current_spend, projected_savings, roi, payback_period,
		 finops_category, stakeholders, approval_required, compliance_impact,
		 implementation_plan, metrics, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id
	`

	err := d.db.QueryRow(query,
		rec.RecommendationType, rec.ServiceName, rec.ResourceID, rec.Title, rec.Description,
		rec.BusinessJustification, rec.CurrentSpend, rec.ProjectedSavings, rec.ROI, rec.PaybackPeriod,
		rec.FinOpsCategory, stakeholdersJSON, rec.ApprovalRequired, rec.ComplianceImpact,
		implementationPlanJSON, metricsJSON, rec.Status,
	).Scan(&rec.ID)

	if err != nil {
		return fmt.Errorf("failed to insert FinOps recommendation: %w", err)
	}

	return nil
}

// GetFinOpsRecommendations retrieves FinOps recommendations
func (d *DatabaseService) GetFinOpsRecommendations(serviceName, category string, limit int) ([]FinOpsRecommendation, error) {
	query := `
		SELECT id, recommendation_type, service_name, COALESCE(resource_id, ''),
			   title, description, COALESCE(business_justification, ''),
			   current_spend, projected_savings, COALESCE(roi, 0), COALESCE(payback_period, ''),
			   finops_category, COALESCE(stakeholders, '[]'::jsonb), approval_required,
			   COALESCE(compliance_impact, ''), COALESCE(implementation_plan, '{}'::jsonb),
			   COALESCE(metrics, '[]'::jsonb), status, created_at, updated_at
		FROM finops_recommendations 
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if serviceName != "" {
		argCount++
		query += fmt.Sprintf(" AND service_name = $%d", argCount)
		args = append(args, serviceName)
	}

	if category != "" {
		argCount++
		query += fmt.Sprintf(" AND finops_category = $%d", argCount)
		args = append(args, category)
	}

	query += " ORDER BY projected_savings DESC"
	
	if limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query FinOps recommendations: %w", err)
	}
	defer rows.Close()

	var recommendations []FinOpsRecommendation
	for rows.Next() {
		var rec FinOpsRecommendation
		var stakeholdersJSON, implementationPlanJSON, metricsJSON []byte

		err := rows.Scan(
			&rec.ID, &rec.RecommendationType, &rec.ServiceName, &rec.ResourceID,
			&rec.Title, &rec.Description, &rec.BusinessJustification,
			&rec.CurrentSpend, &rec.ProjectedSavings, &rec.ROI, &rec.PaybackPeriod,
			&rec.FinOpsCategory, &stakeholdersJSON, &rec.ApprovalRequired,
			&rec.ComplianceImpact, &implementationPlanJSON, &metricsJSON,
			&rec.Status, &rec.CreatedAt, &rec.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan FinOps recommendation: %w", err)
		}

		// Unmarshal JSON fields
		json.Unmarshal(stakeholdersJSON, &rec.Stakeholders)
		json.Unmarshal(implementationPlanJSON, &rec.ImplementationPlan)
		json.Unmarshal(metricsJSON, &rec.Metrics)

		recommendations = append(recommendations, rec)
	}

	return recommendations, nil
}

// InsertResourceUsagePattern inserts or updates a resource usage pattern
func (d *DatabaseService) InsertResourceUsagePattern(pattern ResourceUsagePattern) error {
	query := `
		INSERT INTO resource_usage_patterns 
		(resource_id, service_name, analysis_period_days, total_cost, average_daily_cost,
		 peak_daily_cost, min_daily_cost, utilization_score, consistency_score,
		 growth_trend, growth_rate, idle_days, peak_usage_days, usage_pattern,
		 recommendation_score, last_analyzed)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		ON CONFLICT (resource_id, service_name) 
		DO UPDATE SET 
			analysis_period_days = EXCLUDED.analysis_period_days,
			total_cost = EXCLUDED.total_cost,
			average_daily_cost = EXCLUDED.average_daily_cost,
			peak_daily_cost = EXCLUDED.peak_daily_cost,
			min_daily_cost = EXCLUDED.min_daily_cost,
			utilization_score = EXCLUDED.utilization_score,
			consistency_score = EXCLUDED.consistency_score,
			growth_trend = EXCLUDED.growth_trend,
			growth_rate = EXCLUDED.growth_rate,
			idle_days = EXCLUDED.idle_days,
			peak_usage_days = EXCLUDED.peak_usage_days,
			usage_pattern = EXCLUDED.usage_pattern,
			recommendation_score = EXCLUDED.recommendation_score,
			last_analyzed = EXCLUDED.last_analyzed
	`

	_, err := d.db.Exec(query,
		pattern.ResourceID, pattern.ServiceName, pattern.AnalysisPeriodDays,
		pattern.TotalCost, pattern.AverageDailyCost, pattern.PeakDailyCost, pattern.MinDailyCost,
		pattern.UtilizationScore, pattern.ConsistencyScore, pattern.GrowthTrend, pattern.GrowthRate,
		pattern.IdleDays, pattern.PeakUsageDays, pattern.UsagePattern,
		pattern.RecommendationScore, pattern.LastAnalyzed,
	)

	if err != nil {
		return fmt.Errorf("failed to insert resource usage pattern: %w", err)
	}

	return nil
}

// GetResourceUsagePatterns retrieves resource usage patterns
func (d *DatabaseService) GetResourceUsagePatterns(serviceName string, minScore float64, limit int) ([]ResourceUsagePattern, error) {
	query := `
		SELECT resource_id, service_name, analysis_period_days, total_cost,
			   average_daily_cost, peak_daily_cost, min_daily_cost,
			   utilization_score, consistency_score, COALESCE(growth_trend, ''),
			   COALESCE(growth_rate, 0), idle_days, peak_usage_days,
			   COALESCE(usage_pattern, ''), recommendation_score, last_analyzed
		FROM resource_usage_patterns 
		WHERE recommendation_score >= $1
	`
	args := []interface{}{minScore}
	argCount := 1

	if serviceName != "" {
		argCount++
		query += fmt.Sprintf(" AND service_name = $%d", argCount)
		args = append(args, serviceName)
	}

	query += " ORDER BY recommendation_score DESC"
	
	if limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query resource usage patterns: %w", err)
	}
	defer rows.Close()

	var patterns []ResourceUsagePattern
	for rows.Next() {
		var pattern ResourceUsagePattern

		err := rows.Scan(
			&pattern.ResourceID, &pattern.ServiceName, &pattern.AnalysisPeriodDays,
			&pattern.TotalCost, &pattern.AverageDailyCost, &pattern.PeakDailyCost, &pattern.MinDailyCost,
			&pattern.UtilizationScore, &pattern.ConsistencyScore, &pattern.GrowthTrend, &pattern.GrowthRate,
			&pattern.IdleDays, &pattern.PeakUsageDays, &pattern.UsagePattern,
			&pattern.RecommendationScore, &pattern.LastAnalyzed,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan resource usage pattern: %w", err)
		}

		patterns = append(patterns, pattern)
	}

	return patterns, nil
}

// GetCostDataForAnalysis retrieves cost data for recommendation analysis
func (d *DatabaseService) GetCostDataForAnalysis(startDate, endDate time.Time) ([]CostDataPoint, error) {
	query := `
		SELECT usage_date, service_name, COALESCE(resource_id, ''), total_cost, usage_amount
		FROM resource_costs 
		WHERE usage_date BETWEEN $1 AND $2
		ORDER BY usage_date DESC, total_cost DESC
	`

	rows, err := d.db.Query(query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to query cost data: %w", err)
	}
	defer rows.Close()

	var data []CostDataPoint
	for rows.Next() {
		var point CostDataPoint
		err := rows.Scan(&point.Date, &point.ServiceName, &point.ResourceID, &point.Cost, &point.UsageAmount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan cost data: %w", err)
		}
		data = append(data, point)
	}

	return data, nil
}

// CostDataPoint represents a single cost data point for analysis
type CostDataPoint struct {
	Date        time.Time
	ServiceName string
	ResourceID  string
	Cost        float64
	UsageAmount float64
}
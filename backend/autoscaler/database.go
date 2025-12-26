package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// DatabaseService handles all database operations for automation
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
	
	// Initialize automation schema
	if err := service.initializeAutomationSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize automation schema: %w", err)
	}

	log.Println(" Automation database service connected")
	return service, nil
}

// Close closes the database connection
func (d *DatabaseService) Close() error {
	if d.db != nil {
		return d.db.Close()
	}
	return nil
}

// initializeAutomationSchema creates automation tables if they don't exist
func (d *DatabaseService) initializeAutomationSchema() error {
	schemas := []string{
		// Automation actions table
		`CREATE TABLE IF NOT EXISTS automation_actions (
			id SERIAL PRIMARY KEY,
			action_type VARCHAR(50) NOT NULL,
			resource_type VARCHAR(50) NOT NULL,
			resource_id VARCHAR(200) NOT NULL,
			resource_name VARCHAR(200),
			previous_state VARCHAR(50),
			new_state VARCHAR(50),
			estimated_savings DECIMAL(10, 4) DEFAULT 0,
			actual_savings DECIMAL(10, 4) DEFAULT 0,
			execution_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			success BOOLEAN DEFAULT false,
			error_message TEXT,
			dry_run BOOLEAN DEFAULT true,
			tags JSONB,
			metadata JSONB,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Automation jobs table
		`CREATE TABLE IF NOT EXISTS automation_jobs (
			id VARCHAR(100) PRIMARY KEY,
			job_type VARCHAR(50) NOT NULL,
			status VARCHAR(20) NOT NULL DEFAULT 'pending',
			environment VARCHAR(50) NOT NULL,
			resources_targeted INTEGER DEFAULT 0,
			resources_processed INTEGER DEFAULT 0,
			successful_actions INTEGER DEFAULT 0,
			failed_actions INTEGER DEFAULT 0,
			total_estimated_savings DECIMAL(10, 4) DEFAULT 0,
			execution_start_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			execution_end_time TIMESTAMP,
			error_message TEXT,
			dry_run BOOLEAN DEFAULT true,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Automation rules table
		`CREATE TABLE IF NOT EXISTS automation_rules (
			id SERIAL PRIMARY KEY,
			rule_name VARCHAR(200) NOT NULL UNIQUE,
			rule_type VARCHAR(50) NOT NULL,
			environment VARCHAR(50) NOT NULL,
			resource_type VARCHAR(50) NOT NULL,
			action_type VARCHAR(50) NOT NULL,
			schedule VARCHAR(100),
			conditions JSONB,
			is_active BOOLEAN DEFAULT true,
			safety_checks JSONB,
			notify_on_action BOOLEAN DEFAULT false,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Automation schedules table
		`CREATE TABLE IF NOT EXISTS automation_schedules (
			id SERIAL PRIMARY KEY,
			schedule_name VARCHAR(200) NOT NULL,
			action_type VARCHAR(50) NOT NULL,
			schedule VARCHAR(100) NOT NULL,
			environment VARCHAR(50) NOT NULL,
			resource_type VARCHAR(50) NOT NULL,
			is_active BOOLEAN DEFAULT true,
			last_run TIMESTAMP,
			next_run TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Savings reports table
		`CREATE TABLE IF NOT EXISTS savings_reports (
			id SERIAL PRIMARY KEY,
			report_date DATE NOT NULL,
			period VARCHAR(20) NOT NULL,
			environment VARCHAR(50) NOT NULL,
			total_actions INTEGER DEFAULT 0,
			shutdown_actions INTEGER DEFAULT 0,
			startup_actions INTEGER DEFAULT 0,
			estimated_savings DECIMAL(10, 4) DEFAULT 0,
			actual_savings DECIMAL(10, 4) DEFAULT 0,
			savings_breakdown JSONB,
			resources_managed INTEGER DEFAULT 0,
			uptime_hours_saved DECIMAL(8, 2) DEFAULT 0,
			cost_per_hour_saved DECIMAL(8, 4) DEFAULT 0,
			efficiency_score DECIMAL(5, 2) DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(report_date, period, environment)
		)`,
		
		// Automation config table
		`CREATE TABLE IF NOT EXISTS automation_config (
			environment VARCHAR(50) PRIMARY KEY,
			auto_shutdown_enabled BOOLEAN DEFAULT false,
			auto_startup_enabled BOOLEAN DEFAULT false,
			shutdown_time VARCHAR(10) DEFAULT '22:00',
			startup_time VARCHAR(10) DEFAULT '08:00',
			timezone VARCHAR(50) DEFAULT 'UTC',
			dry_run_mode BOOLEAN DEFAULT true,
			notifications_enabled BOOLEAN DEFAULT false,
			backup_before_shutdown BOOLEAN DEFAULT true,
			max_resources_per_run INTEGER DEFAULT 10,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		
		// Indexes for better performance
		`CREATE INDEX IF NOT EXISTS idx_automation_actions_resource ON automation_actions(resource_type, resource_id)`,
		`CREATE INDEX IF NOT EXISTS idx_automation_actions_time ON automation_actions(execution_time)`,
		`CREATE INDEX IF NOT EXISTS idx_automation_actions_type ON automation_actions(action_type, success)`,
		`CREATE INDEX IF NOT EXISTS idx_automation_jobs_status ON automation_jobs(status, created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_automation_jobs_environment ON automation_jobs(environment, job_type)`,
		`CREATE INDEX IF NOT EXISTS idx_savings_reports_date ON savings_reports(report_date, environment)`,
	}

	for _, schema := range schemas {
		if _, err := d.db.Exec(schema); err != nil {
			return fmt.Errorf("failed to execute automation schema: %w", err)
		}
	}

	log.Println(" Automation database schema initialized")
	return nil
}

// InsertAutomationAction inserts a new automation action
func (d *DatabaseService) InsertAutomationAction(action AutomationAction) error {
	// Convert slices and maps to JSON
	tagsJSON, _ := json.Marshal(action.Tags)
	metadataJSON, _ := json.Marshal(action.Metadata)

	query := `
		INSERT INTO automation_actions 
		(action_type, resource_type, resource_id, resource_name, previous_state, 
		 new_state, estimated_savings, actual_savings, execution_time, success, 
		 error_message, dry_run, tags, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id
	`

	err := d.db.QueryRow(query,
		action.ActionType, action.ResourceType, action.ResourceID, action.ResourceName,
		action.PreviousState, action.NewState, action.EstimatedSavings, action.ActualSavings,
		action.ExecutionTime, action.Success, action.ErrorMessage, action.DryRun,
		tagsJSON, metadataJSON,
	).Scan(&action.ID)

	if err != nil {
		return fmt.Errorf("failed to insert automation action: %w", err)
	}

	return nil
}

// CreateAutomationJob creates a new automation job
func (d *DatabaseService) CreateAutomationJob(job AutomationJob) error {
	query := `
		INSERT INTO automation_jobs 
		(id, job_type, status, environment, resources_targeted, dry_run)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := d.db.Exec(query,
		job.ID, job.JobType, job.Status, job.Environment, 
		job.ResourcesTargeted, job.DryRun,
	)

	if err != nil {
		return fmt.Errorf("failed to create automation job: %w", err)
	}

	return nil
}

// UpdateAutomationJob updates an automation job
func (d *DatabaseService) UpdateAutomationJob(jobID string, updates map[string]interface{}) error {
	// Build dynamic update query
	setParts := []string{}
	args := []interface{}{}
	argIndex := 1

	for field, value := range updates {
		setParts = append(setParts, fmt.Sprintf("%s = $%d", field, argIndex))
		args = append(args, value)
		argIndex++
	}

	// Always update the updated_at timestamp
	setParts = append(setParts, fmt.Sprintf("updated_at = $%d", argIndex))
	args = append(args, time.Now())
	argIndex++

	// Add job ID as the last parameter
	args = append(args, jobID)

	query := fmt.Sprintf(`
		UPDATE automation_jobs 
		SET %s
		WHERE id = $%d
	`, fmt.Sprintf("%s", setParts), argIndex)

	_, err := d.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update automation job: %w", err)
	}

	return nil
}

// GetAutomationJob retrieves an automation job by ID
func (d *DatabaseService) GetAutomationJob(jobID string) (*AutomationJob, error) {
	query := `
		SELECT id, job_type, status, environment, resources_targeted, 
			   resources_processed, successful_actions, failed_actions,
			   total_estimated_savings, execution_start_time, execution_end_time,
			   error_message, dry_run, created_at, updated_at
		FROM automation_jobs 
		WHERE id = $1
	`

	var job AutomationJob
	var executionEndTime sql.NullTime

	err := d.db.QueryRow(query, jobID).Scan(
		&job.ID, &job.JobType, &job.Status, &job.Environment,
		&job.ResourcesTargeted, &job.ResourcesProcessed, &job.SuccessfulActions,
		&job.FailedActions, &job.TotalEstimatedSavings, &job.ExecutionStartTime,
		&executionEndTime, &job.ErrorMessage, &job.DryRun, &job.CreatedAt, &job.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("job not found: %s", jobID)
		}
		return nil, fmt.Errorf("failed to get automation job: %w", err)
	}

	if executionEndTime.Valid {
		job.ExecutionEndTime = &executionEndTime.Time
	}

	return &job, nil
}

// GetRecentAutomationActions retrieves recent automation actions
func (d *DatabaseService) GetRecentAutomationActions(limit int, environment string) ([]AutomationAction, error) {
	query := `
		SELECT id, action_type, resource_type, resource_id, COALESCE(resource_name, ''),
			   COALESCE(previous_state, ''), COALESCE(new_state, ''),
			   estimated_savings, actual_savings, execution_time, success,
			   COALESCE(error_message, ''), dry_run,
			   COALESCE(tags, '[]'::jsonb), COALESCE(metadata, '{}'::jsonb),
			   created_at
		FROM automation_actions 
		WHERE 1=1
	`
	
	args := []interface{}{}
	argCount := 0

	if environment != "" {
		// Note: We don't have environment in actions table directly,
		// but we can filter by resource tags or metadata if needed
		// For now, we'll skip this filter
	}

	query += " ORDER BY execution_time DESC"
	
	if limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, limit)
	}

	rows, err := d.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query automation actions: %w", err)
	}
	defer rows.Close()

	var actions []AutomationAction
	for rows.Next() {
		var action AutomationAction
		var tagsJSON, metadataJSON []byte

		err := rows.Scan(
			&action.ID, &action.ActionType, &action.ResourceType, &action.ResourceID,
			&action.ResourceName, &action.PreviousState, &action.NewState,
			&action.EstimatedSavings, &action.ActualSavings, &action.ExecutionTime,
			&action.Success, &action.ErrorMessage, &action.DryRun,
			&tagsJSON, &metadataJSON, &action.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan automation action: %w", err)
		}

		// Unmarshal JSON fields
		json.Unmarshal(tagsJSON, &action.Tags)
		json.Unmarshal(metadataJSON, &action.Metadata)

		actions = append(actions, action)
	}

	return actions, nil
}

// GetDailySavingsReport generates a daily savings report
func (d *DatabaseService) GetDailySavingsReport(date time.Time, environment string) (*SavingsReport, error) {
	query := `
		SELECT 
			COUNT(*) as total_actions,
			COUNT(CASE WHEN action_type = 'shutdown' THEN 1 END) as shutdown_actions,
			COUNT(CASE WHEN action_type = 'startup' THEN 1 END) as startup_actions,
			COALESCE(SUM(estimated_savings), 0) as estimated_savings,
			COALESCE(SUM(actual_savings), 0) as actual_savings,
			COUNT(CASE WHEN success = true THEN 1 END) as successful_actions
		FROM automation_actions 
		WHERE DATE(execution_time) = $1
	`
	
	args := []interface{}{date.Format("2006-01-02")}
	
	if environment != "" {
		// For now, we'll get all actions since we don't have environment in the table
		// In a real implementation, you might want to add environment to the actions table
	}

	var totalActions, shutdownActions, startupActions, successfulActions int
	var estimatedSavings, actualSavings float64

	err := d.db.QueryRow(query, args...).Scan(
		&totalActions, &shutdownActions, &startupActions,
		&estimatedSavings, &actualSavings, &successfulActions,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get daily savings report: %w", err)
	}

	// Calculate efficiency score
	efficiencyScore := 0.0
	if totalActions > 0 {
		efficiencyScore = (float64(successfulActions) / float64(totalActions)) * 100
	}

	report := &SavingsReport{
		ReportDate:       date,
		Period:           "daily",
		Environment:      environment,
		TotalActions:     totalActions,
		ShutdownActions:  shutdownActions,
		StartupActions:   startupActions,
		EstimatedSavings: estimatedSavings,
		ActualSavings:    actualSavings,
		SavingsBreakdown: make(map[string]float64),
		ResourcesManaged: totalActions, // Simplified
		UpTimeHoursSaved: estimatedSavings / 0.15, // Assuming $0.15/hour average
		CostPerHourSaved: 0.15,
		EfficiencyScore:  efficiencyScore,
	}

	return report, nil
}

// StoreSavingsReport stores a savings report
func (d *DatabaseService) StoreSavingsReport(report SavingsReport) error {
	savingsBreakdownJSON, _ := json.Marshal(report.SavingsBreakdown)

	query := `
		INSERT INTO savings_reports 
		(report_date, period, environment, total_actions, shutdown_actions, 
		 startup_actions, estimated_savings, actual_savings, savings_breakdown,
		 resources_managed, uptime_hours_saved, cost_per_hour_saved, efficiency_score)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (report_date, period, environment) 
		DO UPDATE SET
			total_actions = EXCLUDED.total_actions,
			shutdown_actions = EXCLUDED.shutdown_actions,
			startup_actions = EXCLUDED.startup_actions,
			estimated_savings = EXCLUDED.estimated_savings,
			actual_savings = EXCLUDED.actual_savings,
			savings_breakdown = EXCLUDED.savings_breakdown,
			resources_managed = EXCLUDED.resources_managed,
			uptime_hours_saved = EXCLUDED.uptime_hours_saved,
			cost_per_hour_saved = EXCLUDED.cost_per_hour_saved,
			efficiency_score = EXCLUDED.efficiency_score
	`

	_, err := d.db.Exec(query,
		report.ReportDate, report.Period, report.Environment,
		report.TotalActions, report.ShutdownActions, report.StartupActions,
		report.EstimatedSavings, report.ActualSavings, savingsBreakdownJSON,
		report.ResourcesManaged, report.UpTimeHoursSaved, report.CostPerHourSaved,
		report.EfficiencyScore,
	)

	if err != nil {
		return fmt.Errorf("failed to store savings report: %w", err)
	}

	return nil
}

// GetAutomationHistory retrieves automation history for a date range
func (d *DatabaseService) GetAutomationHistory(startDate, endDate time.Time, environment string) ([]AutomationHistory, error) {
	query := `
		SELECT 
			DATE(execution_time) as date,
			COUNT(*) as actions_executed,
			COUNT(DISTINCT resource_id) as resources_affected,
			COALESCE(SUM(estimated_savings), 0) as estimated_savings,
			COALESCE(SUM(actual_savings), 0) as actual_savings,
			ROUND(
				(COUNT(CASE WHEN success = true THEN 1 END)::decimal / COUNT(*)::decimal) * 100, 
				2
			) as success_rate
		FROM automation_actions 
		WHERE DATE(execution_time) BETWEEN $1 AND $2
		GROUP BY DATE(execution_time)
		ORDER BY DATE(execution_time) DESC
	`

	rows, err := d.db.Query(query, startDate.Format("2006-01-02"), endDate.Format("2006-01-02"))
	if err != nil {
		return nil, fmt.Errorf("failed to query automation history: %w", err)
	}
	defer rows.Close()

	var history []AutomationHistory
	for rows.Next() {
		var h AutomationHistory
		err := rows.Scan(
			&h.Date, &h.ActionsExecuted, &h.ResourcesAffected,
			&h.EstimatedSavings, &h.ActualSavings, &h.SuccessRate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan automation history: %w", err)
		}
		
		h.Environment = environment
		history = append(history, h)
	}

	return history, nil
}
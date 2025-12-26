package main

import (
	"time"
)

// AutomationAction represents an automation action taken
type AutomationAction struct {
	ID                int       `json:"id"`
	ActionType        string    `json:"action_type"`        // "shutdown", "startup", "snapshot"
	ResourceType      string    `json:"resource_type"`      // "ec2", "rds", "lambda"
	ResourceID        string    `json:"resource_id"`
	ResourceName      string    `json:"resource_name"`
	PreviousState     string    `json:"previous_state"`     // "running", "stopped", etc.
	NewState          string    `json:"new_state"`
	EstimatedSavings  float64   `json:"estimated_savings"`  // USD per day
	ActualSavings     float64   `json:"actual_savings"`     // USD (calculated later)
	ExecutionTime     time.Time `json:"execution_time"`
	Success           bool      `json:"success"`
	ErrorMessage      string    `json:"error_message,omitempty"`
	DryRun            bool      `json:"dry_run"`
	Tags              []string  `json:"tags,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

// AutomationJob represents a batch automation job
type AutomationJob struct {
	ID                string    `json:"id"`
	JobType           string    `json:"job_type"`           // "shutdown", "startup", "cleanup"
	Status            string    `json:"status"`             // "pending", "running", "completed", "failed"
	Environment       string    `json:"environment"`
	ResourcesTargeted int       `json:"resources_targeted"`
	ResourcesProcessed int      `json:"resources_processed"`
	SuccessfulActions int       `json:"successful_actions"`
	FailedActions     int       `json:"failed_actions"`
	TotalEstimatedSavings float64 `json:"total_estimated_savings"`
	ExecutionStartTime time.Time `json:"execution_start_time"`
	ExecutionEndTime   *time.Time `json:"execution_end_time,omitempty"`
	ErrorMessage       string    `json:"error_message,omitempty"`
	DryRun             bool      `json:"dry_run"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// ResourceInfo represents information about a resource
type ResourceInfo struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Type         string            `json:"type"`         // "ec2", "rds"
	State        string            `json:"state"`        // "running", "stopped", etc.
	Region       string            `json:"region"`
	Tags         map[string]string `json:"tags"`
	InstanceType string            `json:"instance_type,omitempty"`
	HourlyCost   float64           `json:"hourly_cost"`
	LastAction   *time.Time        `json:"last_action,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// AutomationRule represents a rule for automation
type AutomationRule struct {
	ID               int       `json:"id"`
	RuleName         string    `json:"rule_name"`
	RuleType         string    `json:"rule_type"`         // "schedule", "cost_threshold", "manual"
	Environment      string    `json:"environment"`
	ResourceType     string    `json:"resource_type"`
	ActionType       string    `json:"action_type"`       // "shutdown", "startup"
	Schedule         string    `json:"schedule"`          // Cron expression
	Conditions       map[string]interface{} `json:"conditions"`
	IsActive         bool      `json:"is_active"`
	SafetyChecks     []string  `json:"safety_checks"`
	NotifyOnAction   bool      `json:"notify_on_action"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// AutomationSchedule represents a scheduled automation
type AutomationSchedule struct {
	ID           int       `json:"id"`
	ScheduleName string    `json:"schedule_name"`
	ActionType   string    `json:"action_type"`
	Schedule     string    `json:"schedule"`     // Cron expression
	Environment  string    `json:"environment"`
	ResourceType string    `json:"resource_type"`
	IsActive     bool      `json:"is_active"`
	LastRun      *time.Time `json:"last_run,omitempty"`
	NextRun      *time.Time `json:"next_run,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SavingsReport represents cost savings from automation
type SavingsReport struct {
	ReportDate        time.Time `json:"report_date"`
	Period            string    `json:"period"`           // "daily", "weekly", "monthly"
	Environment       string    `json:"environment"`
	TotalActions      int       `json:"total_actions"`
	ShutdownActions   int       `json:"shutdown_actions"`
	StartupActions    int       `json:"startup_actions"`
	EstimatedSavings  float64   `json:"estimated_savings"`
	ActualSavings     float64   `json:"actual_savings"`
	SavingsBreakdown  map[string]float64 `json:"savings_breakdown"` // by resource type
	ResourcesManaged  int       `json:"resources_managed"`
	UpTimeHoursSaved  float64   `json:"uptime_hours_saved"`
	CostPerHourSaved  float64   `json:"cost_per_hour_saved"`
	EfficiencyScore   float64   `json:"efficiency_score"`   // 0-100
}

// AutomationHistory represents historical automation data
type AutomationHistory struct {
	Date             time.Time `json:"date"`
	Environment      string    `json:"environment"`
	ActionsExecuted  int       `json:"actions_executed"`
	ResourcesAffected int      `json:"resources_affected"`
	EstimatedSavings float64   `json:"estimated_savings"`
	ActualSavings    float64   `json:"actual_savings"`
	SuccessRate      float64   `json:"success_rate"`
}

// NotificationPayload represents a notification message
type NotificationPayload struct {
	Type        string                 `json:"type"`         // "action", "job_complete", "error"
	Title       string                 `json:"title"`
	Message     string                 `json:"message"`
	Environment string                 `json:"environment"`
	Severity    string                 `json:"severity"`     // "info", "warning", "error"
	Timestamp   time.Time              `json:"timestamp"`
	Data        map[string]interface{} `json:"data,omitempty"`
}

// AutomationConfig represents automation configuration
type AutomationConfig struct {
	Environment          string    `json:"environment"`
	AutoShutdownEnabled  bool      `json:"auto_shutdown_enabled"`
	AutoStartupEnabled   bool      `json:"auto_startup_enabled"`
	ShutdownTime         string    `json:"shutdown_time"`
	StartupTime          string    `json:"startup_time"`
	Timezone             string    `json:"timezone"`
	DryRunMode           bool      `json:"dry_run_mode"`
	NotificationsEnabled bool      `json:"notifications_enabled"`
	BackupBeforeShutdown bool      `json:"backup_before_shutdown"`
	MaxResourcesPerRun   int       `json:"max_resources_per_run"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// ResourceFilter represents filters for resource selection
type ResourceFilter struct {
	Environment   string            `json:"environment"`
	ResourceType  string            `json:"resource_type"`
	State         string            `json:"state"`
	Tags          map[string]string `json:"tags"`
	ExcludeTags   map[string]string `json:"exclude_tags"`
	MinCost       float64           `json:"min_cost"`
	MaxCost       float64           `json:"max_cost"`
	LastActionAge int               `json:"last_action_age"` // Hours since last action
}

// ActionRequest represents a request to perform automation actions
type ActionRequest struct {
	ActionType    string         `json:"action_type"`    // "shutdown", "startup"
	ResourceType  string         `json:"resource_type"`  // "ec2", "rds", "all"
	Environment   string         `json:"environment"`
	ResourceIDs   []string       `json:"resource_ids,omitempty"`
	Filter        ResourceFilter `json:"filter,omitempty"`
	DryRun        bool           `json:"dry_run"`
	Force         bool           `json:"force"`          // Skip safety checks
	Reason        string         `json:"reason"`
}

// ActionResponse represents the response from an automation action
type ActionResponse struct {
	JobID             string           `json:"job_id"`
	Status            string           `json:"status"`
	ResourcesTargeted int              `json:"resources_targeted"`
	Actions           []AutomationAction `json:"actions"`
	EstimatedSavings  float64          `json:"estimated_savings"`
	Message           string           `json:"message"`
	Warnings          []string         `json:"warnings,omitempty"`
	Errors            []string         `json:"errors,omitempty"`
}

// HealthStatus represents the health status of the automation service
type HealthStatus struct {
	Status           string    `json:"status"`
	Version          string    `json:"version"`
	Timestamp        time.Time `json:"timestamp"`
	Environment      string    `json:"environment"`
	DryRunMode       bool      `json:"dry_run_mode"`
	DatabaseConnected bool     `json:"database_connected"`
	AWSConnected     bool      `json:"aws_connected"`
	LastJobRun       *time.Time `json:"last_job_run,omitempty"`
	ActiveJobs       int       `json:"active_jobs"`
	TotalActions     int       `json:"total_actions_today"`
	EstimatedSavings float64   `json:"estimated_savings_today"`
}
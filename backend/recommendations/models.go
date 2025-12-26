package main

import (
	"time"
)

// Recommendation represents a cost optimization recommendation
type Recommendation struct {
	ID                  int                    `json:"id"`
	RecommendationType  string                 `json:"recommendation_type"`
	ServiceName         string                 `json:"service_name"`
	ResourceID          string                 `json:"resource_id,omitempty"`
	Title               string                 `json:"title"`
	Description         string                 `json:"description"`
	CurrentCost         float64                `json:"current_cost"`
	PotentialSavings    float64                `json:"potential_savings"`
	SavingsPercent      float64                `json:"savings_percent"`
	Confidence          float64                `json:"confidence"`
	Priority            string                 `json:"priority"` // "high", "medium", "low"
	Category            string                 `json:"category"` // "cost_optimization", "performance", "security", "governance"
	ImplementationSteps []string               `json:"implementation_steps"`
	Prerequisites       []string               `json:"prerequisites,omitempty"`
	Risks               []string               `json:"risks,omitempty"`
	EstimatedEffort     string                 `json:"estimated_effort"` // "low", "medium", "high"
	TimeToImplement     string                 `json:"time_to_implement"` // "minutes", "hours", "days", "weeks"
	ImpactArea          string                 `json:"impact_area"` // "immediate", "short_term", "long_term"
	Tags                []string               `json:"tags,omitempty"`
	Metadata            map[string]interface{} `json:"metadata,omitempty"`
	Status              string                 `json:"status"` // "active", "implemented", "dismissed", "expired"
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
	ExpiresAt           *time.Time             `json:"expires_at,omitempty"`
}

// RecommendationRule represents a rule for generating recommendations
type RecommendationRule struct {
	ID          int                    `json:"id"`
	RuleName    string                 `json:"rule_name"`
	ServiceName string                 `json:"service_name"`
	RuleType    string                 `json:"rule_type"` // "cost_threshold", "utilization", "pattern", "compliance"
	Conditions  map[string]interface{} `json:"conditions"`
	Template    RecommendationTemplate `json:"template"`
	IsActive    bool                   `json:"is_active"`
	Priority    int                    `json:"priority"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// RecommendationTemplate represents a template for generating recommendations
type RecommendationTemplate struct {
	Title               string   `json:"title"`
	Description         string   `json:"description"`
	Category            string   `json:"category"`
	ImplementationSteps []string `json:"implementation_steps"`
	Prerequisites       []string `json:"prerequisites,omitempty"`
	Risks               []string `json:"risks,omitempty"`
	EstimatedEffort     string   `json:"estimated_effort"`
	TimeToImplement     string   `json:"time_to_implement"`
	ImpactArea          string   `json:"impact_area"`
	Tags                []string `json:"tags,omitempty"`
}

// ResourceUsagePattern represents usage patterns for a resource
type ResourceUsagePattern struct {
	ResourceID          string    `json:"resource_id"`
	ServiceName         string    `json:"service_name"`
	AnalysisPeriodDays  int       `json:"analysis_period_days"`
	TotalCost           float64   `json:"total_cost"`
	AverageDailyCost    float64   `json:"average_daily_cost"`
	PeakDailyCost       float64   `json:"peak_daily_cost"`
	MinDailyCost        float64   `json:"min_daily_cost"`
	UtilizationScore    float64   `json:"utilization_score"`    // 0-1 scale
	ConsistencyScore    float64   `json:"consistency_score"`    // 0-1 scale (low variance = high consistency)
	GrowthTrend         string    `json:"growth_trend"`         // "increasing", "decreasing", "stable"
	GrowthRate          float64   `json:"growth_rate"`          // percentage change
	IdleDays            int       `json:"idle_days"`            // days with minimal usage
	PeakUsageDays       int       `json:"peak_usage_days"`      // days with high usage
	UsagePattern        string    `json:"usage_pattern"`        // "steady", "bursty", "seasonal", "declining"
	RecommendationScore float64   `json:"recommendation_score"` // 0-1 scale for recommendation priority
	LastAnalyzed        time.Time `json:"last_analyzed"`
}

// FinOpsRecommendation represents a FinOps-specific recommendation
type FinOpsRecommendation struct {
	ID                    int                    `json:"id"`
	RecommendationType    string                 `json:"recommendation_type"`
	ServiceName           string                 `json:"service_name"`
	ResourceID            string                 `json:"resource_id,omitempty"`
	Title                 string                 `json:"title"`
	Description           string                 `json:"description"`
	BusinessJustification string                 `json:"business_justification"`
	CurrentSpend          float64                `json:"current_spend"`
	ProjectedSavings      float64                `json:"projected_savings"`
	ROI                   float64                `json:"roi"` // Return on Investment
	PaybackPeriod         string                 `json:"payback_period"` // "immediate", "1-3 months", "3-6 months", etc.
	FinOpsCategory        string                 `json:"finops_category"` // "visibility", "optimization", "governance"
	Stakeholders          []string               `json:"stakeholders"` // "engineering", "finance", "procurement", etc.
	ApprovalRequired      bool                   `json:"approval_required"`
	ComplianceImpact      string                 `json:"compliance_impact,omitempty"`
	ImplementationPlan    ImplementationPlan     `json:"implementation_plan"`
	Metrics               []RecommendationMetric `json:"metrics"`
	Status                string                 `json:"status"`
	CreatedAt             time.Time              `json:"created_at"`
	UpdatedAt             time.Time              `json:"updated_at"`
}

// ImplementationPlan represents the plan for implementing a recommendation
type ImplementationPlan struct {
	Phases              []ImplementationPhase `json:"phases"`
	TotalEstimatedHours int                   `json:"total_estimated_hours"`
	RequiredSkills      []string              `json:"required_skills"`
	Dependencies        []string              `json:"dependencies"`
	RollbackPlan        string                `json:"rollback_plan"`
	TestingStrategy     string                `json:"testing_strategy"`
	MonitoringPlan      string                `json:"monitoring_plan"`
}

// ImplementationPhase represents a phase in the implementation plan
type ImplementationPhase struct {
	PhaseName       string   `json:"phase_name"`
	Description     string   `json:"description"`
	EstimatedHours  int      `json:"estimated_hours"`
	Prerequisites   []string `json:"prerequisites,omitempty"`
	Deliverables    []string `json:"deliverables"`
	SuccessCriteria []string `json:"success_criteria"`
	Order           int      `json:"order"`
}

// RecommendationMetric represents a metric to track recommendation success
type RecommendationMetric struct {
	MetricName    string  `json:"metric_name"`
	CurrentValue  float64 `json:"current_value"`
	TargetValue   float64 `json:"target_value"`
	Unit          string  `json:"unit"`
	MeasurementPeriod string `json:"measurement_period"`
}

// RecommendationReport represents a comprehensive recommendations report
type RecommendationReport struct {
	GeneratedAt          time.Time              `json:"generated_at"`
	AnalysisPeriod       string                 `json:"analysis_period"`
	Summary              RecommendationSummary  `json:"summary"`
	Recommendations      []Recommendation       `json:"recommendations"`
	FinOpsRecommendations []FinOpsRecommendation `json:"finops_recommendations"`
	PriorityMatrix       PriorityMatrix         `json:"priority_matrix"`
	ImplementationRoadmap []RoadmapItem         `json:"implementation_roadmap"`
	CostProjections      CostProjections        `json:"cost_projections"`
}

// RecommendationSummary represents summary statistics for recommendations
type RecommendationSummary struct {
	TotalRecommendations    int     `json:"total_recommendations"`
	HighPriorityCount       int     `json:"high_priority_count"`
	MediumPriorityCount     int     `json:"medium_priority_count"`
	LowPriorityCount        int     `json:"low_priority_count"`
	TotalPotentialSavings   float64 `json:"total_potential_savings"`
	AnnualizedSavings       float64 `json:"annualized_savings"`
	QuickWins               int     `json:"quick_wins"` // recommendations with low effort, high impact
	LongTermInitiatives     int     `json:"long_term_initiatives"`
	AverageConfidence       float64 `json:"average_confidence"`
	ServicesAnalyzed        int     `json:"services_analyzed"`
	ResourcesAnalyzed       int     `json:"resources_analyzed"`
}

// PriorityMatrix represents the priority matrix for recommendations
type PriorityMatrix struct {
	HighImpactLowEffort  []string `json:"high_impact_low_effort"`  // Quick wins
	HighImpactHighEffort []string `json:"high_impact_high_effort"` // Major projects
	LowImpactLowEffort   []string `json:"low_impact_low_effort"`   // Fill-ins
	LowImpactHighEffort  []string `json:"low_impact_high_effort"`  // Avoid
}

// RoadmapItem represents an item in the implementation roadmap
type RoadmapItem struct {
	Quarter             string   `json:"quarter"` // "Q1 2025", "Q2 2025", etc.
	RecommendationIDs   []int    `json:"recommendation_ids"`
	EstimatedSavings    float64  `json:"estimated_savings"`
	EstimatedEffort     int      `json:"estimated_effort"` // hours
	Dependencies        []string `json:"dependencies"`
	Milestones          []string `json:"milestones"`
}

// CostProjections represents cost projections based on recommendations
type CostProjections struct {
	CurrentMonthlyCost    float64            `json:"current_monthly_cost"`
	ProjectedMonthlyCost  float64            `json:"projected_monthly_cost"`
	MonthlySavings        float64            `json:"monthly_savings"`
	AnnualSavings         float64            `json:"annual_savings"`
	SavingsBreakdown      map[string]float64 `json:"savings_breakdown"` // by service
	ImplementationCost    float64            `json:"implementation_cost"`
	PaybackPeriodMonths   int                `json:"payback_period_months"`
	ROI                   float64            `json:"roi"`
	ConfidenceLevel       float64            `json:"confidence_level"`
}
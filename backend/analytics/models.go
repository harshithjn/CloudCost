package main

import (
	"time"
)

// CostSpike represents a detected cost spike
type CostSpike struct {
	ID               int       `json:"id"`
	DetectedDate     time.Time `json:"detected_date"`
	ServiceName      string    `json:"service_name"`
	ResourceID       string    `json:"resource_id,omitempty"`
	SpikeCost        float64   `json:"spike_cost"`
	BaselineCost     float64   `json:"baseline_cost"`
	SpikeMultiplier  float64   `json:"spike_multiplier"`
	SpikeReason      string    `json:"spike_reason"`
	Severity         string    `json:"severity"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

// ServiceTrend represents cost trend analysis for a service
type ServiceTrend struct {
	ID                int       `json:"id"`
	ServiceName       string    `json:"service_name"`
	WeekStartDate     time.Time `json:"week_start_date"`
	TotalCost         float64   `json:"total_cost"`
	AvgDailyCost      float64   `json:"avg_daily_cost"`
	CostChangePercent float64   `json:"cost_change_percent"`
	TrendDirection    string    `json:"trend_direction"`
	CreatedAt         time.Time `json:"created_at"`
}

// CostAnomaly represents an unusual cost pattern
type CostAnomaly struct {
	ID          int       `json:"id"`
	Date        time.Time `json:"date"`
	ServiceName string    `json:"service_name"`
	ResourceID  string    `json:"resource_id,omitempty"`
	AnomalyType string    `json:"anomaly_type"` // "spike", "drop", "unusual_pattern"
	Cost        float64   `json:"cost"`
	ExpectedCost float64  `json:"expected_cost"`
	Deviation   float64   `json:"deviation"`
	Confidence  float64   `json:"confidence"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// ServiceInsight represents insights about service usage patterns
type ServiceInsight struct {
	ServiceName        string    `json:"service_name"`
	TotalCost          float64   `json:"total_cost"`
	AvgDailyCost       float64   `json:"avg_daily_cost"`
	CostTrend          string    `json:"cost_trend"`
	TrendPercentage    float64   `json:"trend_percentage"`
	DaysAnalyzed       int       `json:"days_analyzed"`
	SpikeCount         int       `json:"spike_count"`
	LastSpikeDate      *time.Time `json:"last_spike_date,omitempty"`
	HighestDailyCost   float64   `json:"highest_daily_cost"`
	LowestDailyCost    float64   `json:"lowest_daily_cost"`
	CostVariability    float64   `json:"cost_variability"`
	RecommendedActions []string  `json:"recommended_actions"`
}

// DailyCostAnalysis represents daily cost analysis
type DailyCostAnalysis struct {
	Date                time.Time `json:"date"`
	TotalCost           float64   `json:"total_cost"`
	ExpectedCost        float64   `json:"expected_cost"`
	CostDeviation       float64   `json:"cost_deviation"`
	IsAnomaly           bool      `json:"is_anomaly"`
	TopCostDrivers      []ServiceCostDriver `json:"top_cost_drivers"`
	UnusualServices     []string  `json:"unusual_services"`
	CostEfficiencyScore float64   `json:"cost_efficiency_score"`
}

// ServiceCostDriver represents services driving cost changes
type ServiceCostDriver struct {
	ServiceName     string  `json:"service_name"`
	Cost            float64 `json:"cost"`
	PercentOfTotal  float64 `json:"percent_of_total"`
	ChangeFromPrev  float64 `json:"change_from_prev"`
	ChangePercent   float64 `json:"change_percent"`
}

// CostOptimizationOpportunity represents potential cost savings
type CostOptimizationOpportunity struct {
	ID                  int       `json:"id"`
	ServiceName         string    `json:"service_name"`
	ResourceID          string    `json:"resource_id,omitempty"`
	OpportunityType     string    `json:"opportunity_type"` // "underutilized", "oversized", "idle", "scheduled"
	CurrentCost         float64   `json:"current_cost"`
	PotentialSavings    float64   `json:"potential_savings"`
	SavingsPercent      float64   `json:"savings_percent"`
	Confidence          float64   `json:"confidence"`
	Description         string    `json:"description"`
	RecommendedAction   string    `json:"recommended_action"`
	ImplementationRisk  string    `json:"implementation_risk"` // "low", "medium", "high"
	EstimatedEffort     string    `json:"estimated_effort"`    // "low", "medium", "high"
	CreatedAt           time.Time `json:"created_at"`
}

// AnalyticsReport represents a comprehensive analytics report
type AnalyticsReport struct {
	GeneratedAt              time.Time                     `json:"generated_at"`
	AnalysisPeriod          string                        `json:"analysis_period"`
	Summary                 AnalyticsSummary              `json:"summary"`
	CostSpikes              []CostSpike                   `json:"cost_spikes"`
	ServiceTrends           []ServiceTrend                `json:"service_trends"`
	ServiceInsights         []ServiceInsight              `json:"service_insights"`
	OptimizationOpportunities []CostOptimizationOpportunity `json:"optimization_opportunities"`
	Recommendations         []string                      `json:"recommendations"`
}

// AnalyticsSummary represents summary statistics
type AnalyticsSummary struct {
	TotalCost               float64 `json:"total_cost"`
	CostChange              float64 `json:"cost_change"`
	CostChangePercent       float64 `json:"cost_change_percent"`
	ServicesAnalyzed        int     `json:"services_analyzed"`
	SpikesDetected          int     `json:"spikes_detected"`
	TrendsIdentified        int     `json:"trends_identified"`
	OptimizationOpportunities int     `json:"optimization_opportunities"`
	PotentialSavings        float64 `json:"potential_savings"`
	CostEfficiencyScore     float64 `json:"cost_efficiency_score"`
}
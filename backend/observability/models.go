package main

import (
	"time"
)

// ServiceHealth represents the health status of a service
type ServiceHealth struct {
	ServiceName   string            `json:"service_name"`
	Status        string            `json:"status"` // healthy, unhealthy, unknown
	LastChecked   time.Time         `json:"last_checked"`
	ResponseTime  time.Duration     `json:"response_time"`
	ErrorMessage  string            `json:"error_message,omitempty"`
	Version       string            `json:"version,omitempty"`
	Uptime        time.Duration     `json:"uptime,omitempty"`
	Dependencies  map[string]string `json:"dependencies,omitempty"`
}

// SystemStatus represents overall system health
type SystemStatus struct {
	Status           string                    `json:"status"` // healthy, degraded, unhealthy
	Timestamp        time.Time                 `json:"timestamp"`
	TotalServices    int                       `json:"total_services"`
	HealthyServices  int                       `json:"healthy_services"`
	UnhealthyServices int                      `json:"unhealthy_services"`
	Services         map[string]ServiceHealth  `json:"services"`
	SystemMetrics    SystemMetrics             `json:"system_metrics"`
}

// SystemMetrics represents system-level metrics
type SystemMetrics struct {
	CPUUsagePercent    float64 `json:"cpu_usage_percent"`
	MemoryUsagePercent float64 `json:"memory_usage_percent"`
	DiskUsagePercent   float64 `json:"disk_usage_percent"`
	NetworkBytesIn     int64   `json:"network_bytes_in"`
	NetworkBytesOut    int64   `json:"network_bytes_out"`
	LoadAverage        float64 `json:"load_average"`
	Uptime             int64   `json:"uptime_seconds"`
}

// Metric represents a single metric data point
type Metric struct {
	ID          int               `json:"id"`
	Name        string            `json:"name"`
	Value       float64           `json:"value"`
	Labels      map[string]string `json:"labels"`
	Timestamp   time.Time         `json:"timestamp"`
	ServiceName string            `json:"service_name"`
	MetricType  string            `json:"metric_type"` // counter, gauge, histogram
	Description string            `json:"description"`
}

// Alert represents an alert condition
type Alert struct {
	ID          int               `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Condition   string            `json:"condition"`
	Severity    string            `json:"severity"` // critical, warning, info
	Status      string            `json:"status"`   // active, resolved, suppressed
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	ResolvedAt  *time.Time        `json:"resolved_at,omitempty"`
	Labels      map[string]string `json:"labels"`
	ServiceName string            `json:"service_name"`
	Value       float64           `json:"value"`
	Threshold   float64           `json:"threshold"`
}

// LogEntry represents a log entry
type LogEntry struct {
	ID          int               `json:"id"`
	Timestamp   time.Time         `json:"timestamp"`
	Level       string            `json:"level"` // debug, info, warn, error
	Message     string            `json:"message"`
	ServiceName string            `json:"service_name"`
	Component   string            `json:"component"`
	Labels      map[string]string `json:"labels"`
	TraceID     string            `json:"trace_id,omitempty"`
	Error       string            `json:"error,omitempty"`
}

// PerformanceMetrics represents performance monitoring data
type PerformanceMetrics struct {
	ServiceName        string        `json:"service_name"`
	Endpoint           string        `json:"endpoint"`
	RequestCount       int64         `json:"request_count"`
	ErrorCount         int64         `json:"error_count"`
	AverageResponseTime time.Duration `json:"average_response_time"`
	P95ResponseTime    time.Duration `json:"p95_response_time"`
	P99ResponseTime    time.Duration `json:"p99_response_time"`
	Timestamp          time.Time     `json:"timestamp"`
}

// BusinessMetrics represents business KPI metrics
type BusinessMetrics struct {
	TotalCostAnalyzed        float64   `json:"total_cost_analyzed"`
	RecommendationsGenerated int64     `json:"recommendations_generated"`
	AutomationSavings        float64   `json:"automation_savings"`
	ForecastAccuracy         float64   `json:"forecast_accuracy"`
	DataProcessingRate       float64   `json:"data_processing_rate"`
	UserSatisfactionScore    float64   `json:"user_satisfaction_score"`
	Timestamp                time.Time `json:"timestamp"`
}

// AlertRule represents an alert configuration
type AlertRule struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Condition   string            `json:"condition"`
	Duration    time.Duration     `json:"duration"`
	Severity    string            `json:"severity"`
	Labels      map[string]string `json:"labels"`
	Enabled     bool              `json:"enabled"`
}

// MetricsReport represents a comprehensive metrics report
type MetricsReport struct {
	GeneratedAt       time.Time          `json:"generated_at"`
	ReportPeriod      string             `json:"report_period"`
	SystemStatus      SystemStatus       `json:"system_status"`
	ServiceMetrics    []PerformanceMetrics `json:"service_metrics"`
	BusinessMetrics   BusinessMetrics    `json:"business_metrics"`
	ActiveAlerts      []Alert            `json:"active_alerts"`
	TopErrors         []LogEntry         `json:"top_errors"`
	Recommendations   []string           `json:"recommendations"`
}

// HealthCheckResult represents the result of a health check
type HealthCheckResult struct {
	ServiceName  string        `json:"service_name"`
	Healthy      bool          `json:"healthy"`
	ResponseTime time.Duration `json:"response_time"`
	StatusCode   int           `json:"status_code"`
	Error        string        `json:"error,omitempty"`
	Details      interface{}   `json:"details,omitempty"`
}

// ServiceDiscovery represents discovered services
type ServiceDiscovery struct {
	Services    []DiscoveredService `json:"services"`
	LastUpdated time.Time           `json:"last_updated"`
}

// DiscoveredService represents a discovered service
type DiscoveredService struct {
	Name        string    `json:"name"`
	Host        string    `json:"host"`
	Port        int       `json:"port"`
	Status      string    `json:"status"`
	Version     string    `json:"version"`
	LastSeen    time.Time `json:"last_seen"`
	Endpoints   []string  `json:"endpoints"`
}

// DashboardData represents data for the observability dashboard
type DashboardData struct {
	SystemStatus    SystemStatus         `json:"system_status"`
	ServiceHealth   []ServiceHealth      `json:"service_health"`
	ActiveAlerts    []Alert              `json:"active_alerts"`
	RecentMetrics   []Metric             `json:"recent_metrics"`
	RecentLogs      []LogEntry           `json:"recent_logs"`
	BusinessMetrics BusinessMetrics      `json:"business_metrics"`
	Uptime          map[string]float64   `json:"uptime"` // service -> uptime percentage
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Message   string      `json:"message,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}
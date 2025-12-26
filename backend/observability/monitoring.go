package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"sync"
	"time"
)

// MonitoringEngine handles service monitoring and health checks
type MonitoringEngine struct {
	config   *Config
	db       *DatabaseService
	client   *http.Client
	alerting *AlertingEngine
	
	// Internal state
	serviceHealth map[string]ServiceHealth
	systemMetrics SystemMetrics
	mutex         sync.RWMutex
	
	// Monitoring control
	stopChan chan struct{}
	wg       sync.WaitGroup
}

// NewMonitoringEngine creates a new monitoring engine
func NewMonitoringEngine(config *Config, db *DatabaseService) *MonitoringEngine {
	return &MonitoringEngine{
		config:        config,
		db:            db,
		client:        &http.Client{Timeout: config.HealthCheckTimeout},
		alerting:      NewAlertingEngine(config, db),
		serviceHealth: make(map[string]ServiceHealth),
		stopChan:      make(chan struct{}),
	}
}

// Start starts the monitoring engine
func (m *MonitoringEngine) Start() {
	log.Printf(" Starting monitoring engine with %d services", len(m.config.Services))
	
	// Start health check routine
	m.wg.Add(1)
	go m.healthCheckRoutine()
	
	// Start metrics collection routine
	m.wg.Add(1)
	go m.metricsCollectionRoutine()
	
	// Start system metrics collection
	m.wg.Add(1)
	go m.systemMetricsRoutine()
	
	// Start alerting engine
	m.alerting.Start()
	
	log.Println(" Monitoring engine started")
}

// Stop stops the monitoring engine
func (m *MonitoringEngine) Stop() {
	log.Println(" Stopping monitoring engine...")
	
	close(m.stopChan)
	m.wg.Wait()
	m.alerting.Stop()
	
	log.Println(" Monitoring engine stopped")
}

// healthCheckRoutine performs periodic health checks
func (m *MonitoringEngine) healthCheckRoutine() {
	defer m.wg.Done()
	
	ticker := time.NewTicker(m.config.MetricsInterval)
	defer ticker.Stop()
	
	// Perform initial health check
	m.performHealthChecks()
	
	for {
		select {
		case <-ticker.C:
			m.performHealthChecks()
		case <-m.stopChan:
			return
		}
	}
}

// performHealthChecks checks health of all enabled services
func (m *MonitoringEngine) performHealthChecks() {
	log.Println(" Performing health checks...")
	
	var wg sync.WaitGroup
	healthResults := make(chan ServiceHealth, len(m.config.Services))
	
	for serviceName, serviceConfig := range m.config.Services {
		if !serviceConfig.Enabled {
			continue
		}
		
		wg.Add(1)
		go func(name string, config ServiceConfig) {
			defer wg.Done()
			health := m.checkServiceHealth(name, config)
			healthResults <- health
		}(serviceName, serviceConfig)
	}
	
	// Wait for all health checks to complete
	go func() {
		wg.Wait()
		close(healthResults)
	}()
	
	// Collect results
	healthyCount := 0
	totalCount := 0
	
	for health := range healthResults {
		totalCount++
		if health.Status == "healthy" {
			healthyCount++
		}
		
		// Update internal state
		m.mutex.Lock()
		m.serviceHealth[health.ServiceName] = health
		m.mutex.Unlock()
		
		// Record in database
		if err := m.db.RecordServiceHealth(health); err != nil {
			log.Printf(" Failed to record health for %s: %v", health.ServiceName, err)
		}
		
		// Check for alerts
		m.alerting.CheckServiceHealth(health)
	}
	
	log.Printf(" Health checks completed: %d/%d services healthy", healthyCount, totalCount)
}

// checkServiceHealth performs a health check for a single service
func (m *MonitoringEngine) checkServiceHealth(serviceName string, config ServiceConfig) ServiceHealth {
	startTime := time.Now()
	healthURL := fmt.Sprintf("http://%s:%d%s", config.Host, config.Port, config.HealthPath)
	
	health := ServiceHealth{
		ServiceName: serviceName,
		LastChecked: startTime,
		Status:      "unknown",
	}
	
	// Create request with timeout context
	ctx, cancel := context.WithTimeout(context.Background(), m.config.HealthCheckTimeout)
	defer cancel()
	
	req, err := http.NewRequestWithContext(ctx, "GET", healthURL, nil)
	if err != nil {
		health.Status = "unhealthy"
		health.ErrorMessage = fmt.Sprintf("Failed to create request: %v", err)
		health.ResponseTime = time.Since(startTime)
		return health
	}
	
	// Perform the health check
	resp, err := m.client.Do(req)
	health.ResponseTime = time.Since(startTime)
	
	if err != nil {
		health.Status = "unhealthy"
		health.ErrorMessage = fmt.Sprintf("Request failed: %v", err)
		return health
	}
	defer resp.Body.Close()
	
	// Parse response
	if resp.StatusCode == http.StatusOK {
		health.Status = "healthy"
		
		// Try to parse additional health information
		var healthResponse struct {
			Status       string            `json:"status"`
			Version      string            `json:"version"`
			Uptime       int64             `json:"uptime"`
			Dependencies map[string]string `json:"dependencies"`
		}
		
		if err := json.NewDecoder(resp.Body).Decode(&healthResponse); err == nil {
			health.Version = healthResponse.Version
			if healthResponse.Uptime > 0 {
				health.Uptime = time.Duration(healthResponse.Uptime) * time.Second
			}
			health.Dependencies = healthResponse.Dependencies
		}
	} else {
		health.Status = "unhealthy"
		health.ErrorMessage = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	
	return health
}

// metricsCollectionRoutine collects metrics from services
func (m *MonitoringEngine) metricsCollectionRoutine() {
	defer m.wg.Done()
	
	ticker := time.NewTicker(m.config.MetricsInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			m.collectMetrics()
		case <-m.stopChan:
			return
		}
	}
}

// collectMetrics collects metrics from all services
func (m *MonitoringEngine) collectMetrics() {
	log.Println(" Collecting metrics...")
	
	for serviceName, serviceConfig := range m.config.Services {
		if !serviceConfig.Enabled {
			continue
		}
		
		go m.collectServiceMetrics(serviceName, serviceConfig)
	}
	
	// Collect business metrics
	go m.collectBusinessMetrics()
}

// collectServiceMetrics collects metrics from a single service
func (m *MonitoringEngine) collectServiceMetrics(serviceName string, config ServiceConfig) {
	metricsURL := fmt.Sprintf("http://%s:%d%s", config.Host, config.Port, config.MetricsPath)
	
	ctx, cancel := context.WithTimeout(context.Background(), m.config.HealthCheckTimeout)
	defer cancel()
	
	req, err := http.NewRequestWithContext(ctx, "GET", metricsURL, nil)
	if err != nil {
		log.Printf(" Failed to create metrics request for %s: %v", serviceName, err)
		return
	}
	
	resp, err := m.client.Do(req)
	if err != nil {
		log.Printf(" Failed to collect metrics from %s: %v", serviceName, err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		log.Printf(" Metrics endpoint returned %d for %s", resp.StatusCode, serviceName)
		return
	}
	
	// Parse metrics response (simplified - in production would parse Prometheus format)
	var metricsResponse struct {
		Metrics []struct {
			Name   string            `json:"name"`
			Value  float64           `json:"value"`
			Labels map[string]string `json:"labels"`
			Type   string            `json:"type"`
		} `json:"metrics"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&metricsResponse); err != nil {
		log.Printf(" Failed to parse metrics from %s: %v", serviceName, err)
		return
	}
	
	// Record metrics
	for _, metric := range metricsResponse.Metrics {
		dbMetric := Metric{
			Name:        metric.Name,
			Value:       metric.Value,
			Labels:      metric.Labels,
			ServiceName: serviceName,
			MetricType:  metric.Type,
			Timestamp:   time.Now(),
		}
		
		if err := m.db.RecordMetric(dbMetric); err != nil {
			log.Printf(" Failed to record metric %s for %s: %v", metric.Name, serviceName, err)
		}
	}
}

// systemMetricsRoutine collects system-level metrics
func (m *MonitoringEngine) systemMetricsRoutine() {
	defer m.wg.Done()
	
	ticker := time.NewTicker(m.config.MetricsInterval)
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			m.collectSystemMetrics()
		case <-m.stopChan:
			return
		}
	}
}

// collectSystemMetrics collects system resource metrics
func (m *MonitoringEngine) collectSystemMetrics() {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	
	metrics := SystemMetrics{
		CPUUsagePercent:    getCPUUsage(),
		MemoryUsagePercent: getMemoryUsage(),
		DiskUsagePercent:   getDiskUsage(),
		NetworkBytesIn:     getNetworkBytesIn(),
		NetworkBytesOut:    getNetworkBytesOut(),
		LoadAverage:        getLoadAverage(),
		Uptime:             getSystemUptime(),
	}
	
	// Update internal state
	m.mutex.Lock()
	m.systemMetrics = metrics
	m.mutex.Unlock()
	
	// Record in database
	if err := m.db.RecordSystemMetrics(metrics); err != nil {
		log.Printf(" Failed to record system metrics: %v", err)
	}
	
	// Check for system alerts
	m.alerting.CheckSystemMetrics(metrics)
}

// collectBusinessMetrics collects business KPI metrics
func (m *MonitoringEngine) collectBusinessMetrics() {
	// This would typically query the main database for business metrics
	// For now, we'll use placeholder values
	metrics := BusinessMetrics{
		TotalCostAnalyzed:        calculateTotalCostAnalyzed(),
		RecommendationsGenerated: calculateRecommendationsGenerated(),
		AutomationSavings:        calculateAutomationSavings(),
		ForecastAccuracy:         calculateForecastAccuracy(),
		DataProcessingRate:       calculateDataProcessingRate(),
		UserSatisfactionScore:    calculateUserSatisfactionScore(),
		Timestamp:                time.Now(),
	}
	
	if err := m.db.RecordBusinessMetrics(metrics); err != nil {
		log.Printf(" Failed to record business metrics: %v", err)
	}
	
	// Check for business metric alerts
	m.alerting.CheckBusinessMetrics(metrics)
}

// GetSystemStatus returns the current system status
func (m *MonitoringEngine) GetSystemStatus() SystemStatus {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	totalServices := 0
	healthyServices := 0
	
	for _, config := range m.config.Services {
		if !config.Enabled {
			continue
		}
		totalServices++
		
		if health, exists := m.serviceHealth[config.Name]; exists && health.Status == "healthy" {
			healthyServices++
		}
	}
	
	status := "healthy"
	if healthyServices == 0 {
		status = "unhealthy"
	} else if healthyServices < totalServices {
		status = "degraded"
	}
	
	return SystemStatus{
		Status:            status,
		Timestamp:         time.Now(),
		TotalServices:     totalServices,
		HealthyServices:   healthyServices,
		UnhealthyServices: totalServices - healthyServices,
		Services:          m.serviceHealth,
		SystemMetrics:     m.systemMetrics,
	}
}

// GetServiceHealth returns health status for a specific service
func (m *MonitoringEngine) GetServiceHealth(serviceName string) (ServiceHealth, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	health, exists := m.serviceHealth[serviceName]
	return health, exists
}

// GetDashboardData returns data for the observability dashboard
func (m *MonitoringEngine) GetDashboardData() DashboardData {
	systemStatus := m.GetSystemStatus()
	
	// Get active alerts
	activeAlerts, _ := m.db.GetActiveAlerts()
	
	// Get recent metrics
	recentMetrics, _ := m.db.GetMetrics("", "", time.Now().Add(-1*time.Hour), 100)
	
	// Get recent logs
	recentLogs, _ := m.db.GetLogEntries("", "", time.Now().Add(-1*time.Hour), 50)
	
	// Get business metrics
	businessMetrics, _ := m.db.GetLatestBusinessMetrics()
	if businessMetrics == nil {
		businessMetrics = &BusinessMetrics{}
	}
	
	// Calculate uptime percentages
	uptime := make(map[string]float64)
	for serviceName := range m.config.Services {
		uptime[serviceName] = m.calculateServiceUptime(serviceName)
	}
	
	return DashboardData{
		SystemStatus:    systemStatus,
		ServiceHealth:   m.getServiceHealthSlice(),
		ActiveAlerts:    activeAlerts,
		RecentMetrics:   recentMetrics,
		RecentLogs:      recentLogs,
		BusinessMetrics: *businessMetrics,
		Uptime:          uptime,
	}
}

// getServiceHealthSlice converts service health map to slice
func (m *MonitoringEngine) getServiceHealthSlice() []ServiceHealth {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	var healthSlice []ServiceHealth
	for _, health := range m.serviceHealth {
		healthSlice = append(healthSlice, health)
	}
	
	return healthSlice
}

// calculateServiceUptime calculates uptime percentage for a service
func (m *MonitoringEngine) calculateServiceUptime(serviceName string) float64 {
	// This would typically query historical health data
	// For now, return a placeholder value
	if health, exists := m.serviceHealth[serviceName]; exists && health.Status == "healthy" {
		return 99.9
	}
	return 95.0
}

// Placeholder functions for system metrics (would be implemented with actual system calls)

func getCPUUsage() float64 {
	// Placeholder - would use system calls to get actual CPU usage
	return 25.5
}

func getMemoryUsage() float64 {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	
	// Convert to percentage (simplified)
	return float64(memStats.Alloc) / float64(memStats.Sys) * 100
}

func getDiskUsage() float64 {
	// Placeholder - would use system calls to get actual disk usage
	return 45.2
}

func getNetworkBytesIn() int64 {
	// Placeholder - would use system calls to get actual network stats
	return 1024 * 1024 * 100 // 100MB
}

func getNetworkBytesOut() int64 {
	// Placeholder - would use system calls to get actual network stats
	return 1024 * 1024 * 50 // 50MB
}

func getLoadAverage() float64 {
	// Placeholder - would use system calls to get actual load average
	return 1.5
}

func getSystemUptime() int64 {
	// Placeholder - would use system calls to get actual uptime
	return 86400 * 7 // 7 days in seconds
}

// Placeholder functions for business metrics

func calculateTotalCostAnalyzed() float64 {
	// Would query the main database for actual cost data
	return 156789.45
}

func calculateRecommendationsGenerated() int64 {
	// Would query the recommendations database
	return 247
}

func calculateAutomationSavings() float64 {
	// Would query the automation database
	return 12456.78
}

func calculateForecastAccuracy() float64 {
	// Would query the forecasting database
	return 87.5
}

func calculateDataProcessingRate() float64 {
	// Would calculate based on ingestion metrics
	return 1024.5 // MB/hour
}

func calculateUserSatisfactionScore() float64 {
	// Would be based on user feedback or usage metrics
	return 4.2 // out of 5
}
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// AlertingEngine handles alert generation and notifications
type AlertingEngine struct {
	config *Config
	db     *DatabaseService
	client *http.Client
	
	// Alert rules
	rules map[string]AlertRule
	mutex sync.RWMutex
	
	// Alert state tracking
	activeAlerts map[string]time.Time
	alertCounts  map[string]int
	
	// Control
	stopChan chan struct{}
	wg       sync.WaitGroup
}

// NewAlertingEngine creates a new alerting engine
func NewAlertingEngine(config *Config, db *DatabaseService) *AlertingEngine {
	engine := &AlertingEngine{
		config:       config,
		db:           db,
		client:       &http.Client{Timeout: 10 * time.Second},
		rules:        make(map[string]AlertRule),
		activeAlerts: make(map[string]time.Time),
		alertCounts:  make(map[string]int),
		stopChan:     make(chan struct{}),
	}
	
	// Load default alert rules
	engine.loadDefaultRules()
	
	return engine
}

// Start starts the alerting engine
func (a *AlertingEngine) Start() {
	log.Println("🚨 Starting alerting engine...")
	
	// Start alert processing routine
	a.wg.Add(1)
	go a.alertProcessingRoutine()
	
	log.Println(" Alerting engine started")
}

// Stop stops the alerting engine
func (a *AlertingEngine) Stop() {
	log.Println(" Stopping alerting engine...")
	
	close(a.stopChan)
	a.wg.Wait()
	
	log.Println(" Alerting engine stopped")
}

// loadDefaultRules loads default alert rules
func (a *AlertingEngine) loadDefaultRules() {
	defaultRules := []AlertRule{
		{
			Name:        "service_down",
			Description: "Service is not responding to health checks",
			Condition:   "service_health == 'unhealthy'",
			Duration:    1 * time.Minute,
			Severity:    "critical",
			Enabled:     true,
		},
		{
			Name:        "high_error_rate",
			Description: "Service error rate is above 5%",
			Condition:   "error_rate > 0.05",
			Duration:    5 * time.Minute,
			Severity:    "warning",
			Enabled:     true,
		},
		{
			Name:        "high_response_time",
			Description: "Service response time is above 2 seconds",
			Condition:   "avg_response_time > 2000",
			Duration:    5 * time.Minute,
			Severity:    "warning",
			Enabled:     true,
		},
		{
			Name:        "cost_spike",
			Description: "Significant cost increase detected",
			Condition:   "cost_increase_percent > 50",
			Duration:    1 * time.Minute,
			Severity:    "warning",
			Enabled:     true,
		},
		{
			Name:        "high_cpu_usage",
			Description: "System CPU usage is above 80%",
			Condition:   "cpu_usage > 80",
			Duration:    10 * time.Minute,
			Severity:    "warning",
			Enabled:     true,
		},
		{
			Name:        "high_memory_usage",
			Description: "System memory usage is above 85%",
			Condition:   "memory_usage > 85",
			Duration:    10 * time.Minute,
			Severity:    "warning",
			Enabled:     true,
		},
		{
			Name:        "low_disk_space",
			Description: "System disk usage is above 90%",
			Condition:   "disk_usage > 90",
			Duration:    5 * time.Minute,
			Severity:    "critical",
			Enabled:     true,
		},
		{
			Name:        "database_connection_failed",
			Description: "Database connection is failing",
			Condition:   "database_connected == false",
			Duration:    30 * time.Second,
			Severity:    "critical",
			Enabled:     true,
		},
		{
			Name:        "forecast_accuracy_low",
			Description: "Forecasting accuracy has dropped below 70%",
			Condition:   "forecast_accuracy < 70",
			Duration:    1 * time.Hour,
			Severity:    "info",
			Enabled:     true,
		},
		{
			Name:        "automation_savings_low",
			Description: "Automation savings are below expected threshold",
			Condition:   "automation_savings < 1000",
			Duration:    1 * time.Hour,
			Severity:    "info",
			Enabled:     true,
		},
	}
	
	a.mutex.Lock()
	defer a.mutex.Unlock()
	
	for _, rule := range defaultRules {
		a.rules[rule.Name] = rule
	}
	
	log.Printf(" Loaded %d default alert rules", len(defaultRules))
}

// alertProcessingRoutine processes alerts periodically
func (a *AlertingEngine) alertProcessingRoutine() {
	defer a.wg.Done()
	
	ticker := time.NewTicker(30 * time.Second) // Check alerts every 30 seconds
	defer ticker.Stop()
	
	for {
		select {
		case <-ticker.C:
			a.processAlerts()
		case <-a.stopChan:
			return
		}
	}
}

// processAlerts processes all alert rules
func (a *AlertingEngine) processAlerts() {
	a.mutex.RLock()
	rules := make(map[string]AlertRule)
	for k, v := range a.rules {
		rules[k] = v
	}
	a.mutex.RUnlock()
	
	for ruleName, rule := range rules {
		if !rule.Enabled {
			continue
		}
		
		// Check if alert should be resolved
		a.checkAlertResolution(ruleName, rule)
	}
}

// CheckServiceHealth checks service health against alert rules
func (a *AlertingEngine) CheckServiceHealth(health ServiceHealth) {
	// Check service down alert
	if health.Status == "unhealthy" {
		a.triggerAlert("service_down", Alert{
			Name:        fmt.Sprintf("Service %s is down", health.ServiceName),
			Description: fmt.Sprintf("Service %s is not responding to health checks", health.ServiceName),
			Condition:   "service_health == 'unhealthy'",
			Severity:    "critical",
			ServiceName: health.ServiceName,
			Value:       0, // 0 = unhealthy, 1 = healthy
			Threshold:   1,
			Labels: map[string]string{
				"service":      health.ServiceName,
				"error":        health.ErrorMessage,
				"response_time": health.ResponseTime.String(),
			},
		})
	} else {
		a.resolveAlert("service_down", health.ServiceName)
	}
	
	// Check high response time alert
	if health.ResponseTime > 2*time.Second {
		a.triggerAlert("high_response_time", Alert{
			Name:        fmt.Sprintf("High response time for %s", health.ServiceName),
			Description: fmt.Sprintf("Service %s response time is %v", health.ServiceName, health.ResponseTime),
			Condition:   "response_time > 2000ms",
			Severity:    "warning",
			ServiceName: health.ServiceName,
			Value:       float64(health.ResponseTime.Milliseconds()),
			Threshold:   2000,
			Labels: map[string]string{
				"service":       health.ServiceName,
				"response_time": health.ResponseTime.String(),
			},
		})
	} else {
		a.resolveAlert("high_response_time", health.ServiceName)
	}
}

// CheckSystemMetrics checks system metrics against alert rules
func (a *AlertingEngine) CheckSystemMetrics(metrics SystemMetrics) {
	// Check high CPU usage
	if metrics.CPUUsagePercent > 80 {
		a.triggerAlert("high_cpu_usage", Alert{
			Name:        "High CPU usage detected",
			Description: fmt.Sprintf("System CPU usage is %.1f%%", metrics.CPUUsagePercent),
			Condition:   "cpu_usage > 80",
			Severity:    "warning",
			ServiceName: "system",
			Value:       metrics.CPUUsagePercent,
			Threshold:   80,
			Labels: map[string]string{
				"metric": "cpu_usage",
				"value":  fmt.Sprintf("%.1f%%", metrics.CPUUsagePercent),
			},
		})
	} else {
		a.resolveAlert("high_cpu_usage", "system")
	}
	
	// Check high memory usage
	if metrics.MemoryUsagePercent > 85 {
		a.triggerAlert("high_memory_usage", Alert{
			Name:        "High memory usage detected",
			Description: fmt.Sprintf("System memory usage is %.1f%%", metrics.MemoryUsagePercent),
			Condition:   "memory_usage > 85",
			Severity:    "warning",
			ServiceName: "system",
			Value:       metrics.MemoryUsagePercent,
			Threshold:   85,
			Labels: map[string]string{
				"metric": "memory_usage",
				"value":  fmt.Sprintf("%.1f%%", metrics.MemoryUsagePercent),
			},
		})
	} else {
		a.resolveAlert("high_memory_usage", "system")
	}
	
	// Check low disk space
	if metrics.DiskUsagePercent > 90 {
		a.triggerAlert("low_disk_space", Alert{
			Name:        "Low disk space detected",
			Description: fmt.Sprintf("System disk usage is %.1f%%", metrics.DiskUsagePercent),
			Condition:   "disk_usage > 90",
			Severity:    "critical",
			ServiceName: "system",
			Value:       metrics.DiskUsagePercent,
			Threshold:   90,
			Labels: map[string]string{
				"metric": "disk_usage",
				"value":  fmt.Sprintf("%.1f%%", metrics.DiskUsagePercent),
			},
		})
	} else {
		a.resolveAlert("low_disk_space", "system")
	}
}

// CheckBusinessMetrics checks business metrics against alert rules
func (a *AlertingEngine) CheckBusinessMetrics(metrics BusinessMetrics) {
	// Check forecast accuracy
	if metrics.ForecastAccuracy < 70 && metrics.ForecastAccuracy > 0 {
		a.triggerAlert("forecast_accuracy_low", Alert{
			Name:        "Low forecast accuracy",
			Description: fmt.Sprintf("Forecasting accuracy is %.1f%%", metrics.ForecastAccuracy),
			Condition:   "forecast_accuracy < 70",
			Severity:    "info",
			ServiceName: "forecasting",
			Value:       metrics.ForecastAccuracy,
			Threshold:   70,
			Labels: map[string]string{
				"metric": "forecast_accuracy",
				"value":  fmt.Sprintf("%.1f%%", metrics.ForecastAccuracy),
			},
		})
	} else {
		a.resolveAlert("forecast_accuracy_low", "forecasting")
	}
	
	// Check automation savings
	if metrics.AutomationSavings < 1000 {
		a.triggerAlert("automation_savings_low", Alert{
			Name:        "Low automation savings",
			Description: fmt.Sprintf("Automation savings are $%.2f", metrics.AutomationSavings),
			Condition:   "automation_savings < 1000",
			Severity:    "info",
			ServiceName: "autoscaler",
			Value:       metrics.AutomationSavings,
			Threshold:   1000,
			Labels: map[string]string{
				"metric": "automation_savings",
				"value":  fmt.Sprintf("$%.2f", metrics.AutomationSavings),
			},
		})
	} else {
		a.resolveAlert("automation_savings_low", "autoscaler")
	}
}

// triggerAlert triggers an alert if conditions are met
func (a *AlertingEngine) triggerAlert(ruleName string, alert Alert) {
	alertKey := fmt.Sprintf("%s:%s", ruleName, alert.ServiceName)
	
	a.mutex.Lock()
	defer a.mutex.Unlock()
	
	// Check if alert is already active
	if lastTriggered, exists := a.activeAlerts[alertKey]; exists {
		rule, ruleExists := a.rules[ruleName]
		if !ruleExists {
			return
		}
		
		// Check if enough time has passed to re-trigger
		if time.Since(lastTriggered) < rule.Duration {
			return
		}
	}
	
	// Record the alert trigger time
	a.activeAlerts[alertKey] = time.Now()
	a.alertCounts[alertKey]++
	
	// Set alert timestamps
	alert.CreatedAt = time.Now()
	alert.UpdatedAt = time.Now()
	alert.Status = "active"
	
	// Store alert in database
	alertID, err := a.db.CreateAlert(alert)
	if err != nil {
		log.Printf(" Failed to create alert: %v", err)
		return
	}
	
	alert.ID = alertID
	
	log.Printf("🚨 Alert triggered: %s (ID: %d)", alert.Name, alertID)
	
	// Send notification
	a.sendNotification(alert)
}

// resolveAlert resolves an active alert
func (a *AlertingEngine) resolveAlert(ruleName, serviceName string) {
	alertKey := fmt.Sprintf("%s:%s", ruleName, serviceName)
	
	a.mutex.Lock()
	defer a.mutex.Unlock()
	
	// Check if alert is active
	if _, exists := a.activeAlerts[alertKey]; !exists {
		return
	}
	
	// Remove from active alerts
	delete(a.activeAlerts, alertKey)
	
	// Find and resolve the alert in database
	activeAlerts, err := a.db.GetActiveAlerts()
	if err != nil {
		log.Printf(" Failed to get active alerts: %v", err)
		return
	}
	
	for _, alert := range activeAlerts {
		if alert.ServiceName == serviceName && alert.Condition == a.getConditionForRule(ruleName) {
			if err := a.db.ResolveAlert(alert.ID); err != nil {
				log.Printf(" Failed to resolve alert %d: %v", alert.ID, err)
			} else {
				log.Printf(" Alert resolved: %s for %s", alert.Name, serviceName)
			}
			break
		}
	}
}

// checkAlertResolution checks if alerts should be automatically resolved
func (a *AlertingEngine) checkAlertResolution(ruleName string, rule AlertRule) {
	// This would implement logic to automatically resolve alerts
	// when conditions are no longer met
	// For now, we rely on explicit resolution in the check methods
}

// sendNotification sends alert notifications
func (a *AlertingEngine) sendNotification(alert Alert) {
	if a.config.AlertWebhookURL == "" {
		log.Printf("📧 Alert notification (no webhook configured): %s", alert.Name)
		return
	}
	
	// Prepare notification payload
	notification := map[string]interface{}{
		"alert_id":    alert.ID,
		"name":        alert.Name,
		"description": alert.Description,
		"severity":    alert.Severity,
		"service":     alert.ServiceName,
		"value":       alert.Value,
		"threshold":   alert.Threshold,
		"labels":      alert.Labels,
		"timestamp":   alert.CreatedAt,
		"condition":   alert.Condition,
	}
	
	// Send webhook notification
	go a.sendWebhook(notification)
	
	// Log the notification
	log.Printf("📧 Alert notification sent: %s (Severity: %s)", alert.Name, alert.Severity)
}

// sendWebhook sends a webhook notification
func (a *AlertingEngine) sendWebhook(payload map[string]interface{}) {
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		log.Printf(" Failed to marshal webhook payload: %v", err)
		return
	}
	
	req, err := http.NewRequest("POST", a.config.AlertWebhookURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		log.Printf(" Failed to create webhook request: %v", err)
		return
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "CloudCost-Observability/1.0")
	
	resp, err := a.client.Do(req)
	if err != nil {
		log.Printf(" Failed to send webhook: %v", err)
		return
	}
	defer resp.Body.Close()
	
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf(" Webhook notification sent successfully")
	} else {
		log.Printf(" Webhook returned status %d", resp.StatusCode)
	}
}

// getConditionForRule returns the condition string for a rule
func (a *AlertingEngine) getConditionForRule(ruleName string) string {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	
	if rule, exists := a.rules[ruleName]; exists {
		return rule.Condition
	}
	return ""
}

// GetAlertRules returns all configured alert rules
func (a *AlertingEngine) GetAlertRules() map[string]AlertRule {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	
	rules := make(map[string]AlertRule)
	for k, v := range a.rules {
		rules[k] = v
	}
	
	return rules
}

// AddAlertRule adds a new alert rule
func (a *AlertingEngine) AddAlertRule(name string, rule AlertRule) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	
	a.rules[name] = rule
	log.Printf(" Added alert rule: %s", name)
}

// RemoveAlertRule removes an alert rule
func (a *AlertingEngine) RemoveAlertRule(name string) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	
	delete(a.rules, name)
	log.Printf("🗑 Removed alert rule: %s", name)
}

// TestAlert tests alert configuration by sending a test notification
func (a *AlertingEngine) TestAlert() error {
	testAlert := Alert{
		Name:        "Test Alert",
		Description: "This is a test alert to verify notification configuration",
		Severity:    "info",
		ServiceName: "observability",
		Value:       1,
		Threshold:   0,
		CreatedAt:   time.Now(),
		Labels: map[string]string{
			"test": "true",
			"type": "configuration_test",
		},
	}
	
	a.sendNotification(testAlert)
	return nil
}

// GetAlertStats returns statistics about alerts
func (a *AlertingEngine) GetAlertStats() map[string]interface{} {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	
	activeCount := len(a.activeAlerts)
	totalRules := len(a.rules)
	enabledRules := 0
	
	for _, rule := range a.rules {
		if rule.Enabled {
			enabledRules++
		}
	}
	
	return map[string]interface{}{
		"active_alerts":  activeCount,
		"total_rules":    totalRules,
		"enabled_rules":  enabledRules,
		"alert_counts":   a.alertCounts,
		"webhook_configured": a.config.AlertWebhookURL != "",
	}
}
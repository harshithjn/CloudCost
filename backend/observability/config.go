package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds observability service configuration
type Config struct {
	// Server configuration
	Port int
	Host string

	// Database configuration
	PostgresHost     string
	PostgresPort     int
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string

	// Monitoring configuration
	MetricsInterval    time.Duration
	HealthCheckTimeout time.Duration
	LogLevel           string
	AlertWebhookURL    string

	// Service discovery
	Services map[string]ServiceConfig
}

// ServiceConfig defines configuration for a monitored service
type ServiceConfig struct {
	Name        string
	Host        string
	Port        int
	HealthPath  string
	MetricsPath string
	Enabled     bool
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	config := &Config{
		Port:               getEnvInt("OBSERVABILITY_PORT", 9090),
		Host:               getEnv("OBSERVABILITY_HOST", "localhost"),
		PostgresHost:       getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:       getEnvInt("POSTGRES_PORT", 5433),
		PostgresDB:         getEnv("POSTGRES_DB", "cost_optimizer"),
		PostgresUser:       getEnv("POSTGRES_USER", "cost_admin"),
		PostgresPassword:   getEnv("POSTGRES_PASSWORD", "cost_pass"),
		MetricsInterval:    getEnvDuration("METRICS_INTERVAL", 30*time.Second),
		HealthCheckTimeout: getEnvDuration("HEALTH_CHECK_TIMEOUT", 5*time.Second),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		AlertWebhookURL:    getEnv("ALERT_WEBHOOK_URL", ""),
		Services:           getServiceConfigs(),
	}

	return config
}

// getServiceConfigs returns default service configurations
func getServiceConfigs() map[string]ServiceConfig {
	return map[string]ServiceConfig{
		"api": {
			Name:        "API Service",
			Host:        getEnv("API_HOST", "localhost"),
			Port:        getEnvInt("API_PORT", 8080),
			HealthPath:  "/health",
			MetricsPath: "/metrics",
			Enabled:     getEnvBool("API_MONITORING_ENABLED", true),
		},
		"analytics": {
			Name:        "Analytics Service",
			Host:        getEnv("ANALYTICS_HOST", "localhost"),
			Port:        getEnvInt("ANALYTICS_PORT", 8081),
			HealthPath:  "/health",
			MetricsPath: "/metrics",
			Enabled:     getEnvBool("ANALYTICS_MONITORING_ENABLED", true),
		},
		"recommendations": {
			Name:        "Recommendations Service",
			Host:        getEnv("RECOMMENDATIONS_HOST", "localhost"),
			Port:        getEnvInt("RECOMMENDATIONS_PORT", 8082),
			HealthPath:  "/health",
			MetricsPath: "/metrics",
			Enabled:     getEnvBool("RECOMMENDATIONS_MONITORING_ENABLED", true),
		},
		"forecasting": {
			Name:        "Forecasting Service",
			Host:        getEnv("FORECASTING_HOST", "localhost"),
			Port:        getEnvInt("FORECASTING_PORT", 8000),
			HealthPath:  "/health",
			MetricsPath: "/metrics",
			Enabled:     getEnvBool("FORECASTING_MONITORING_ENABLED", true),
		},
		"autoscaler": {
			Name:        "Autoscaler Service",
			Host:        getEnv("AUTOSCALER_HOST", "localhost"),
			Port:        getEnvInt("AUTOSCALER_PORT", 8083),
			HealthPath:  "/health",
			MetricsPath: "/metrics",
			Enabled:     getEnvBool("AUTOSCALER_MONITORING_ENABLED", true),
		},
	}
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("invalid port: %d", c.Port)
	}

	if c.PostgresPassword == "" {
		return fmt.Errorf("POSTGRES_PASSWORD is required")
	}

	validLogLevels := []string{"debug", "info", "warn", "error"}
	if !contains(validLogLevels, c.LogLevel) {
		return fmt.Errorf("invalid log level: %s (must be one of: %s)", 
			c.LogLevel, strings.Join(validLogLevels, ", "))
	}

	if c.MetricsInterval < time.Second {
		return fmt.Errorf("metrics interval too short: %v (minimum 1s)", c.MetricsInterval)
	}

	return nil
}

// PostgresDSN returns the PostgreSQL connection string
func (c *Config) PostgresDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.PostgresHost, c.PostgresPort, c.PostgresUser, c.PostgresPassword, c.PostgresDB)
}

// ServiceURL returns the full URL for a service
func (c *Config) ServiceURL(serviceName string) string {
	service, exists := c.Services[serviceName]
	if !exists {
		return ""
	}
	return fmt.Sprintf("http://%s:%d", service.Host, service.Port)
}

// ServiceHealthURL returns the health check URL for a service
func (c *Config) ServiceHealthURL(serviceName string) string {
	service, exists := c.Services[serviceName]
	if !exists {
		return ""
	}
	return fmt.Sprintf("http://%s:%d%s", service.Host, service.Port, service.HealthPath)
}

// ServiceMetricsURL returns the metrics URL for a service
func (c *Config) ServiceMetricsURL(serviceName string) string {
	service, exists := c.Services[serviceName]
	if !exists {
		return ""
	}
	return fmt.Sprintf("http://%s:%d%s", service.Host, service.Port, service.MetricsPath)
}

// Helper functions

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
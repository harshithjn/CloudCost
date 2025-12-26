package main

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for the recommendations service
type Config struct {
	// Database configuration
	PostgresHost     string
	PostgresPort     int
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string
	PostgresSSLMode  string

	// Recommendation configuration
	MinCostThreshold           float64 // Minimum cost to consider for recommendations
	ReservedInstanceThreshold  float64 // Minimum monthly cost for RI recommendations
	UnderutilizedThreshold     float64 // Utilization threshold for underutilized resources
	IdleResourceThreshold      float64 // Cost threshold for idle resource detection
	AnalysisPeriodDays         int     // Number of days to analyze for recommendations
	ConfidenceThreshold        float64 // Minimum confidence for recommendations

	// FinOps configuration
	RISavingsPercent           float64 // Expected savings from Reserved Instances
	SpotSavingsPercent         float64 // Expected savings from Spot Instances
	StorageOptimizationPercent float64 // Expected savings from storage optimization
	RightsizingSavingsPercent  float64 // Expected savings from rightsizing

	// Service configuration
	LogLevel string
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	config := &Config{
		// Database defaults
		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnvAsInt("POSTGRES_PORT", 5433),
		PostgresDB:       getEnv("POSTGRES_DB", "cost_optimizer"),
		PostgresUser:     getEnv("POSTGRES_USER", "cost_admin"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "cost_pass"),
		PostgresSSLMode:  getEnv("POSTGRES_SSL_MODE", "disable"),

		// Recommendation defaults
		MinCostThreshold:           getEnvAsFloat("MIN_COST_THRESHOLD", 5.0),
		ReservedInstanceThreshold:  getEnvAsFloat("RESERVED_INSTANCE_THRESHOLD", 50.0),
		UnderutilizedThreshold:     getEnvAsFloat("UNDERUTILIZED_THRESHOLD", 0.3),
		IdleResourceThreshold:      getEnvAsFloat("IDLE_RESOURCE_THRESHOLD", 1.0),
		AnalysisPeriodDays:         getEnvAsInt("ANALYSIS_PERIOD_DAYS", 30),
		ConfidenceThreshold:        getEnvAsFloat("CONFIDENCE_THRESHOLD", 0.7),

		// FinOps defaults
		RISavingsPercent:           getEnvAsFloat("RI_SAVINGS_PERCENT", 30.0),
		SpotSavingsPercent:         getEnvAsFloat("SPOT_SAVINGS_PERCENT", 60.0),
		StorageOptimizationPercent: getEnvAsFloat("STORAGE_OPTIMIZATION_PERCENT", 20.0),
		RightsizingSavingsPercent:  getEnvAsFloat("RIGHTSIZING_SAVINGS_PERCENT", 25.0),

		// Service defaults
		LogLevel: getEnv("LOG_LEVEL", "info"),
	}

	return config
}

// PostgresDSN returns the PostgreSQL connection string
func (c *Config) PostgresDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.PostgresUser, c.PostgresPassword, c.PostgresHost, c.PostgresPort, c.PostgresDB, c.PostgresSSLMode)
}

// Validate checks if all required configuration is present
func (c *Config) Validate() error {
	if c.PostgresPassword == "" {
		return fmt.Errorf("POSTGRES_PASSWORD is required")
	}
	if c.MinCostThreshold < 0 {
		return fmt.Errorf("MIN_COST_THRESHOLD must be non-negative")
	}
	if c.ConfidenceThreshold < 0 || c.ConfidenceThreshold > 1 {
		return fmt.Errorf("CONFIDENCE_THRESHOLD must be between 0 and 1")
	}
	return nil
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}
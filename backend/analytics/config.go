package main

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for the analytics service
type Config struct {
	// Database configuration
	PostgresHost     string
	PostgresPort     int
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string
	PostgresSSLMode  string

	// Analytics configuration
	SpikeThresholdMultiplier float64 // Multiplier for spike detection (e.g., 2.0 = 200% increase)
	MinSpikeAmount           float64 // Minimum cost amount to consider for spike detection
	TrendAnalysisDays        int     // Number of days to analyze for trends
	SpikeDetectionWindow     int     // Number of days to look back for baseline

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

		// Analytics defaults
		SpikeThresholdMultiplier: getEnvAsFloat("SPIKE_THRESHOLD_MULTIPLIER", 2.0),
		MinSpikeAmount:           getEnvAsFloat("MIN_SPIKE_AMOUNT", 1.0),
		TrendAnalysisDays:        getEnvAsInt("TREND_ANALYSIS_DAYS", 14),
		SpikeDetectionWindow:     getEnvAsInt("SPIKE_DETECTION_WINDOW", 7),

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
	if c.SpikeThresholdMultiplier <= 1.0 {
		return fmt.Errorf("SPIKE_THRESHOLD_MULTIPLIER must be greater than 1.0")
	}
	if c.MinSpikeAmount < 0 {
		return fmt.Errorf("MIN_SPIKE_AMOUNT must be non-negative")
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
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all configuration for the autoscaler service
type Config struct {
	// AWS configuration
	AWSRegion    string
	AWSProfile   string
	
	// Database configuration
	PostgresHost     string
	PostgresPort     int
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string
	PostgresSSLMode  string
	
	// Automation configuration
	DryRun                bool     // If true, only log actions without executing
	Environment           string   // Environment to target (dev, staging, prod)
	ShutdownTime          string   // Time to shutdown resources (e.g., "22:00")
	StartupTime           string   // Time to start resources (e.g., "08:00")
	Timezone              string   // Timezone for scheduling
	
	// Resource targeting
	TargetTags            []string // Tags to identify resources for automation
	ExcludeTags           []string // Tags to exclude from automation
	ResourceTypes         []string // Types of resources to automate
	
	// Safety configuration
	MaxResourcesPerRun    int      // Maximum resources to process in one run
	RequireConfirmation   bool     // Require manual confirmation before actions
	BackupBeforeShutdown  bool     // Create snapshots before shutdown
	
	// Cost estimation
	EC2HourlyCost         float64  // Average EC2 cost per hour
	RDSHourlyCost         float64  // Average RDS cost per hour
	
	// Notification configuration
	NotificationEnabled   bool
	NotificationEndpoint  string   // Webhook or email for notifications
	
	// Service configuration
	LogLevel              string
	Port                  int
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	config := &Config{
		// AWS defaults
		AWSRegion:  getEnv("AWS_REGION", "ap-south-1"),
		AWSProfile: getEnv("AWS_PROFILE", ""),
		
		// Database defaults
		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnvAsInt("POSTGRES_PORT", 5433),
		PostgresDB:       getEnv("POSTGRES_DB", "cost_optimizer"),
		PostgresUser:     getEnv("POSTGRES_USER", "cost_admin"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "cost_pass"),
		PostgresSSLMode:  getEnv("POSTGRES_SSL_MODE", "disable"),
		
		// Automation defaults
		DryRun:               getEnvAsBool("DRY_RUN", true), // Default to dry run for safety
		Environment:          getEnv("TARGET_ENVIRONMENT", "dev"),
		ShutdownTime:         getEnv("SHUTDOWN_TIME", "22:00"),
		StartupTime:          getEnv("STARTUP_TIME", "08:00"),
		Timezone:             getEnv("TIMEZONE", "Asia/Kolkata"),
		
		// Resource targeting defaults
		TargetTags:           getEnvAsStringSlice("TARGET_TAGS", []string{"Environment:dev", "AutoShutdown:enabled"}),
		ExcludeTags:          getEnvAsStringSlice("EXCLUDE_TAGS", []string{"AutoShutdown:disabled", "Environment:prod"}),
		ResourceTypes:        getEnvAsStringSlice("RESOURCE_TYPES", []string{"ec2", "rds"}),
		
		// Safety defaults
		MaxResourcesPerRun:   getEnvAsInt("MAX_RESOURCES_PER_RUN", 10),
		RequireConfirmation:  getEnvAsBool("REQUIRE_CONFIRMATION", false),
		BackupBeforeShutdown: getEnvAsBool("BACKUP_BEFORE_SHUTDOWN", true),
		
		// Cost estimation defaults (USD per hour)
		EC2HourlyCost:        getEnvAsFloat("EC2_HOURLY_COST", 0.10),
		RDSHourlyCost:        getEnvAsFloat("RDS_HOURLY_COST", 0.20),
		
		// Notification defaults
		NotificationEnabled:  getEnvAsBool("NOTIFICATION_ENABLED", false),
		NotificationEndpoint: getEnv("NOTIFICATION_ENDPOINT", ""),
		
		// Service defaults
		LogLevel: getEnv("LOG_LEVEL", "info"),
		Port:     getEnvAsInt("PORT", 8070),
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
	
	if c.Environment == "prod" && !c.DryRun {
		return fmt.Errorf("production environment requires DRY_RUN=true for safety")
	}
	
	if c.MaxResourcesPerRun <= 0 || c.MaxResourcesPerRun > 100 {
		return fmt.Errorf("MAX_RESOURCES_PER_RUN must be between 1 and 100")
	}
	
	return nil
}

// IsTargetEnvironment checks if the current environment should be automated
func (c *Config) IsTargetEnvironment() bool {
	return c.Environment == "dev" || c.Environment == "staging"
}

// GetShutdownHours calculates hours saved per day
func (c *Config) GetShutdownHours() float64 {
	// Simple calculation: assume 14 hours shutdown (22:00 to 08:00)
	return 14.0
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

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvAsStringSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}
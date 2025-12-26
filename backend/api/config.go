package main

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all configuration for the API service
type Config struct {
	// Server configuration
	ServerPort int
	ServerHost string

	// Database configuration
	PostgresHost     string
	PostgresPort     int
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string
	PostgresSSLMode  string

	// S3 configuration
	S3Bucket    string
	S3Region    string
	ParquetPath string

	// AWS credentials
	AWSAccessKeyID     string
	AWSSecretAccessKey string
	AWSRegion          string

	// Service configuration
	LogLevel string
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	config := &Config{
		// Server defaults
		ServerPort: getEnvAsInt("SERVER_PORT", 8080),
		ServerHost: getEnv("SERVER_HOST", "0.0.0.0"),

		// Database defaults
		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnvAsInt("POSTGRES_PORT", 5433),
		PostgresDB:       getEnv("POSTGRES_DB", "cost_optimizer"),
		PostgresUser:     getEnv("POSTGRES_USER", "cost_admin"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", "cost_pass"),
		PostgresSSLMode:  getEnv("POSTGRES_SSL_MODE", "disable"),

		// S3 defaults
		S3Bucket:    getEnv("CUR_BUCKET_NAME", "cloud-cost-cur-data-harshith"),
		S3Region:    getEnv("S3_REGION", "ap-south-1"),
		ParquetPath: getEnv("PARQUET_PATH", "cur/2025/01/*.parquet"),

		// AWS credentials
		AWSAccessKeyID:     getEnv("AWS_ACCESS_KEY_ID", ""),
		AWSSecretAccessKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
		AWSRegion:          getEnv("AWS_REGION", "ap-south-1"),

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

// S3Path returns the full S3 path for CUR data
func (c *Config) S3Path() string {
	return fmt.Sprintf("s3://%s/%s", c.S3Bucket, c.ParquetPath)
}

// ServerAddress returns the server address
func (c *Config) ServerAddress() string {
	return fmt.Sprintf("%s:%d", c.ServerHost, c.ServerPort)
}

// Validate checks if all required configuration is present
func (c *Config) Validate() error {
	if c.PostgresPassword == "" {
		return fmt.Errorf("POSTGRES_PASSWORD is required")
	}
	if c.S3Bucket == "" {
		return fmt.Errorf("CUR_BUCKET_NAME is required")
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
import os
from typing import Optional
from pydantic import BaseSettings


class Settings(BaseSettings):
    """Configuration settings for the forecasting service."""
    
    # Database configuration
    postgres_host: str = "localhost"
    postgres_port: int = 5433
    postgres_db: str = "cost_optimizer"
    postgres_user: str = "cost_admin"
    postgres_password: str = "cost_pass"
    postgres_ssl_mode: str = "disable"
    
    # Forecasting configuration
    forecast_horizon_minutes: int = 60  # Default 60-minute forecast
    min_data_points: int = 7  # Minimum data points for forecasting
    confidence_interval: float = 0.95  # 95% confidence interval
    
    # Model configuration
    model_type: str = "linear_trend"  # linear_trend, moving_average, exponential_smoothing
    seasonal_periods: int = 7  # Weekly seasonality
    trend_smoothing: float = 0.3  # Exponential smoothing parameter
    
    # API configuration
    api_host: str = "0.0.0.0"
    api_port: int = 8090
    log_level: str = "info"
    
    # External service URLs
    analytics_service_url: str = "http://localhost:8080"
    
    class Config:
        env_file = ".env"
        case_sensitive = False
    
    @property
    def postgres_dsn(self) -> str:
        """Get PostgreSQL connection string."""
        return (
            f"postgresql://{self.postgres_user}:{self.postgres_password}"
            f"@{self.postgres_host}:{self.postgres_port}/{self.postgres_db}"
            f"?sslmode={self.postgres_ssl_mode}"
        )


# Global settings instance
settings = Settings()
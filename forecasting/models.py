from datetime import datetime, timedelta
from typing import List, Optional, Dict, Any
from pydantic import BaseModel, Field
from enum import Enum


class ForecastType(str, Enum):
    """Types of forecasts available."""
    COST = "cost"
    USAGE = "usage"
    TREND = "trend"


class ForecastMethod(str, Enum):
    """Forecasting methods available."""
    LINEAR_TREND = "linear_trend"
    MOVING_AVERAGE = "moving_average"
    EXPONENTIAL_SMOOTHING = "exponential_smoothing"
    SEASONAL_DECOMPOSITION = "seasonal_decomposition"


class TimeSeriesPoint(BaseModel):
    """A single point in a time series."""
    timestamp: datetime
    value: float
    service_name: Optional[str] = None
    resource_id: Optional[str] = None


class ForecastPoint(BaseModel):
    """A single forecasted point."""
    timestamp: datetime
    predicted_value: float
    confidence_lower: float
    confidence_upper: float
    confidence_level: float = 0.95


class ForecastRequest(BaseModel):
    """Request model for generating forecasts."""
    service_name: Optional[str] = None
    resource_id: Optional[str] = None
    forecast_type: ForecastType = ForecastType.COST
    forecast_method: ForecastMethod = ForecastMethod.LINEAR_TREND
    horizon_minutes: int = Field(default=60, ge=15, le=1440)  # 15 min to 24 hours
    confidence_level: float = Field(default=0.95, ge=0.5, le=0.99)
    include_historical: bool = True


class ForecastResponse(BaseModel):
    """Response model for forecast results."""
    service_name: Optional[str]
    resource_id: Optional[str]
    forecast_type: ForecastType
    forecast_method: ForecastMethod
    generated_at: datetime
    forecast_horizon_minutes: int
    confidence_level: float
    
    # Historical data (if requested)
    historical_data: List[TimeSeriesPoint] = []
    
    # Forecast results
    forecast_points: List[ForecastPoint]
    
    # Model performance metrics
    model_accuracy: Optional[float] = None
    mean_absolute_error: Optional[float] = None
    root_mean_square_error: Optional[float] = None
    
    # Summary statistics
    current_value: Optional[float] = None
    predicted_change: Optional[float] = None
    predicted_change_percent: Optional[float] = None
    trend_direction: Optional[str] = None  # "increasing", "decreasing", "stable"
    
    # Metadata
    data_points_used: int
    model_parameters: Dict[str, Any] = {}


class ServiceForecast(BaseModel):
    """Forecast for a specific service."""
    service_name: str
    current_daily_cost: float
    predicted_daily_cost: float
    cost_change: float
    cost_change_percent: float
    confidence_level: float
    trend_direction: str
    forecast_points: List[ForecastPoint]


class ComprehensiveForecast(BaseModel):
    """Comprehensive forecast report."""
    generated_at: datetime
    forecast_horizon_minutes: int
    total_services: int
    
    # Overall predictions
    current_total_cost: float
    predicted_total_cost: float
    total_cost_change: float
    total_cost_change_percent: float
    
    # Service-level forecasts
    service_forecasts: List[ServiceForecast]
    
    # Top movers
    top_increasing_services: List[str] = []
    top_decreasing_services: List[str] = []
    
    # Alerts and insights
    cost_alerts: List[str] = []
    insights: List[str] = []
    
    # Model metadata
    forecast_method: ForecastMethod
    confidence_level: float
    data_quality_score: float


class ForecastAlert(BaseModel):
    """Alert based on forecast predictions."""
    alert_id: str
    service_name: str
    alert_type: str  # "cost_spike", "unusual_trend", "budget_risk"
    severity: str  # "low", "medium", "high", "critical"
    message: str
    predicted_value: float
    threshold_value: float
    confidence: float
    created_at: datetime
    expires_at: datetime


class ModelPerformance(BaseModel):
    """Model performance metrics."""
    model_name: str
    service_name: Optional[str]
    training_period_days: int
    test_period_days: int
    
    # Accuracy metrics
    mean_absolute_error: float
    root_mean_square_error: float
    mean_absolute_percentage_error: float
    r_squared: float
    
    # Trend accuracy
    trend_accuracy: float  # Percentage of correct trend predictions
    direction_accuracy: float  # Percentage of correct direction predictions
    
    # Model metadata
    last_trained: datetime
    training_data_points: int
    model_parameters: Dict[str, Any]


class ForecastingJob(BaseModel):
    """Background forecasting job."""
    job_id: str
    job_type: str  # "single_forecast", "batch_forecast", "model_training"
    status: str  # "pending", "running", "completed", "failed"
    service_name: Optional[str]
    forecast_method: ForecastMethod
    
    # Job metadata
    created_at: datetime
    started_at: Optional[datetime] = None
    completed_at: Optional[datetime] = None
    error_message: Optional[str] = None
    
    # Results
    forecast_count: int = 0
    alerts_generated: int = 0
    
    # Progress tracking
    progress_percent: float = 0.0
    current_step: str = "initialized"


class HistoricalData(BaseModel):
    """Historical data for model training."""
    service_name: str
    resource_id: Optional[str]
    data_points: List[TimeSeriesPoint]
    period_start: datetime
    period_end: datetime
    data_quality_score: float
    missing_data_points: int
    outliers_detected: int


class ForecastConfig(BaseModel):
    """Configuration for forecasting models."""
    service_name: str
    forecast_method: ForecastMethod
    
    # Model parameters
    seasonal_periods: int = 7
    trend_smoothing: float = 0.3
    seasonal_smoothing: float = 0.3
    
    # Data requirements
    min_data_points: int = 7
    max_data_age_days: int = 90
    
    # Forecast settings
    default_horizon_minutes: int = 60
    confidence_level: float = 0.95
    
    # Alert thresholds
    cost_spike_threshold: float = 2.0  # 2x normal cost
    trend_change_threshold: float = 0.2  # 20% change
    
    # Model retraining
    retrain_frequency_hours: int = 24
    performance_threshold: float = 0.8  # Minimum acceptable accuracy
    
    created_at: datetime
    updated_at: datetime
    is_active: bool = True
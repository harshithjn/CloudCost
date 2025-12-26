import numpy as np
import pandas as pd
from datetime import datetime, timedelta
from typing import List, Tuple, Optional, Dict, Any
from sklearn.linear_model import LinearRegression
from sklearn.metrics import mean_absolute_error, mean_squared_error, r2_score
import logging

from .models import (
    TimeSeriesPoint, ForecastPoint, ForecastMethod, 
    ModelPerformance, ForecastResponse
)
from .config import settings

logger = logging.getLogger(__name__)


class ForecastingEngine:
    """Lightweight forecasting engine for cost predictions."""
    
    def __init__(self):
        self.models = {}
        self.performance_cache = {}
    
    def generate_forecast(
        self,
        historical_data: List[TimeSeriesPoint],
        method: ForecastMethod,
        horizon_minutes: int = 60,
        confidence_level: float = 0.95
    ) -> ForecastResponse:
        """Generate forecast using specified method."""
        
        if len(historical_data) < settings.min_data_points:
            raise ValueError(f"Insufficient data points. Need at least {settings.min_data_points}, got {len(historical_data)}")
        
        # Convert to pandas DataFrame for easier manipulation
        df = self._prepare_data(historical_data)
        
        # Generate forecast based on method
        if method == ForecastMethod.LINEAR_TREND:
            forecast_points, performance = self._linear_trend_forecast(
                df, horizon_minutes, confidence_level
            )
        elif method == ForecastMethod.MOVING_AVERAGE:
            forecast_points, performance = self._moving_average_forecast(
                df, horizon_minutes, confidence_level
            )
        elif method == ForecastMethod.EXPONENTIAL_SMOOTHING:
            forecast_points, performance = self._exponential_smoothing_forecast(
                df, horizon_minutes, confidence_level
            )
        else:
            raise ValueError(f"Unsupported forecasting method: {method}")
        
        # Calculate summary statistics
        current_value = df['value'].iloc[-1] if len(df) > 0 else 0.0
        predicted_value = forecast_points[0].predicted_value if forecast_points else current_value
        predicted_change = predicted_value - current_value
        predicted_change_percent = (predicted_change / current_value * 100) if current_value > 0 else 0.0
        
        # Determine trend direction
        trend_direction = self._determine_trend_direction(predicted_change_percent)
        
        # Get service and resource info from first data point
        service_name = historical_data[0].service_name if historical_data else None
        resource_id = historical_data[0].resource_id if historical_data else None
        
        return ForecastResponse(
            service_name=service_name,
            resource_id=resource_id,
            forecast_type="cost",  # Default to cost for now
            forecast_method=method,
            generated_at=datetime.now(),
            forecast_horizon_minutes=horizon_minutes,
            confidence_level=confidence_level,
            historical_data=historical_data,
            forecast_points=forecast_points,
            model_accuracy=performance.get('r_squared'),
            mean_absolute_error=performance.get('mae'),
            root_mean_square_error=performance.get('rmse'),
            current_value=current_value,
            predicted_change=predicted_change,
            predicted_change_percent=predicted_change_percent,
            trend_direction=trend_direction,
            data_points_used=len(historical_data),
            model_parameters=performance.get('parameters', {})
        )
    
    def _prepare_data(self, historical_data: List[TimeSeriesPoint]) -> pd.DataFrame:
        """Prepare data for forecasting."""
        
        data = []
        for point in historical_data:
            data.append({
                'timestamp': point.timestamp,
                'value': point.value,
                'service_name': point.service_name,
                'resource_id': point.resource_id
            })
        
        df = pd.DataFrame(data)
        df['timestamp'] = pd.to_datetime(df['timestamp'])
        df = df.sort_values('timestamp').reset_index(drop=True)
        
        # Add time-based features
        df['hour'] = df['timestamp'].dt.hour
        df['day_of_week'] = df['timestamp'].dt.dayofweek
        df['day_of_month'] = df['timestamp'].dt.day
        
        # Add lag features
        df['value_lag1'] = df['value'].shift(1)
        df['value_lag2'] = df['value'].shift(2)
        
        # Add rolling statistics
        df['rolling_mean_3'] = df['value'].rolling(window=3, min_periods=1).mean()
        df['rolling_std_3'] = df['value'].rolling(window=3, min_periods=1).std()
        
        return df
    
    def _linear_trend_forecast(
        self, 
        df: pd.DataFrame, 
        horizon_minutes: int, 
        confidence_level: float
    ) -> Tuple[List[ForecastPoint], Dict[str, Any]]:
        """Generate forecast using linear trend method."""
        
        # Prepare features (time-based)
        df['time_index'] = range(len(df))
        X = df[['time_index']].values
        y = df['value'].values
        
        # Fit linear regression model
        model = LinearRegression()
        model.fit(X, y)
        
        # Generate predictions for training data (for performance metrics)
        y_pred_train = model.predict(X)
        
        # Calculate performance metrics
        mae = mean_absolute_error(y, y_pred_train)
        rmse = np.sqrt(mean_squared_error(y, y_pred_train))
        r2 = r2_score(y, y_pred_train)
        
        # Generate future time points
        last_timestamp = df['timestamp'].iloc[-1]
        future_timestamps = []
        for i in range(1, horizon_minutes + 1):
            future_timestamps.append(last_timestamp + timedelta(minutes=i))
        
        # Generate future predictions
        future_time_indices = range(len(df), len(df) + horizon_minutes)
        X_future = np.array(future_time_indices).reshape(-1, 1)
        y_pred_future = model.predict(X_future)
        
        # Calculate confidence intervals (simplified approach)
        residuals = y - y_pred_train
        residual_std = np.std(residuals)
        z_score = 1.96 if confidence_level == 0.95 else 2.576  # 95% or 99%
        
        forecast_points = []
        for i, (timestamp, pred_value) in enumerate(zip(future_timestamps, y_pred_future)):
            # Confidence interval widens with time
            confidence_width = residual_std * z_score * (1 + i * 0.1)
            
            forecast_points.append(ForecastPoint(
                timestamp=timestamp,
                predicted_value=max(0, pred_value),  # Ensure non-negative
                confidence_lower=max(0, pred_value - confidence_width),
                confidence_upper=pred_value + confidence_width,
                confidence_level=confidence_level
            ))
        
        performance = {
            'mae': mae,
            'rmse': rmse,
            'r_squared': r2,
            'parameters': {
                'slope': model.coef_[0],
                'intercept': model.intercept_,
                'residual_std': residual_std
            }
        }
        
        return forecast_points, performance
    
    def _moving_average_forecast(
        self, 
        df: pd.DataFrame, 
        horizon_minutes: int, 
        confidence_level: float
    ) -> Tuple[List[ForecastPoint], Dict[str, Any]]:
        """Generate forecast using moving average method."""
        
        # Use last N points for moving average
        window_size = min(7, len(df))  # Use up to 7 days
        recent_values = df['value'].tail(window_size).values
        
        # Calculate moving average
        moving_avg = np.mean(recent_values)
        moving_std = np.std(recent_values)
        
        # Generate future time points
        last_timestamp = df['timestamp'].iloc[-1]
        future_timestamps = []
        for i in range(1, horizon_minutes + 1):
            future_timestamps.append(last_timestamp + timedelta(minutes=i))
        
        # Calculate confidence intervals
        z_score = 1.96 if confidence_level == 0.95 else 2.576
        confidence_width = moving_std * z_score
        
        forecast_points = []
        for timestamp in future_timestamps:
            forecast_points.append(ForecastPoint(
                timestamp=timestamp,
                predicted_value=max(0, moving_avg),
                confidence_lower=max(0, moving_avg - confidence_width),
                confidence_upper=moving_avg + confidence_width,
                confidence_level=confidence_level
            ))
        
        # Calculate performance metrics (using last few points)
        if len(df) > window_size:
            test_data = df['value'].tail(window_size).values
            predictions = np.full(len(test_data), moving_avg)
            mae = mean_absolute_error(test_data, predictions)
            rmse = np.sqrt(mean_squared_error(test_data, predictions))
            r2 = max(0, r2_score(test_data, predictions))  # Ensure non-negative
        else:
            mae = moving_std
            rmse = moving_std
            r2 = 0.5
        
        performance = {
            'mae': mae,
            'rmse': rmse,
            'r_squared': r2,
            'parameters': {
                'window_size': window_size,
                'moving_average': moving_avg,
                'moving_std': moving_std
            }
        }
        
        return forecast_points, performance
    
    def _exponential_smoothing_forecast(
        self, 
        df: pd.DataFrame, 
        horizon_minutes: int, 
        confidence_level: float
    ) -> Tuple[List[ForecastPoint], Dict[str, Any]]:
        """Generate forecast using exponential smoothing method."""
        
        values = df['value'].values
        alpha = settings.trend_smoothing  # Smoothing parameter
        
        # Simple exponential smoothing
        smoothed_values = np.zeros(len(values))
        smoothed_values[0] = values[0]
        
        for i in range(1, len(values)):
            smoothed_values[i] = alpha * values[i] + (1 - alpha) * smoothed_values[i-1]
        
        # Last smoothed value is our forecast
        forecast_value = smoothed_values[-1]
        
        # Calculate residuals for confidence intervals
        residuals = values - smoothed_values
        residual_std = np.std(residuals)
        
        # Generate future time points
        last_timestamp = df['timestamp'].iloc[-1]
        future_timestamps = []
        for i in range(1, horizon_minutes + 1):
            future_timestamps.append(last_timestamp + timedelta(minutes=i))
        
        # Calculate confidence intervals
        z_score = 1.96 if confidence_level == 0.95 else 2.576
        confidence_width = residual_std * z_score
        
        forecast_points = []
        for timestamp in future_timestamps:
            forecast_points.append(ForecastPoint(
                timestamp=timestamp,
                predicted_value=max(0, forecast_value),
                confidence_lower=max(0, forecast_value - confidence_width),
                confidence_upper=forecast_value + confidence_width,
                confidence_level=confidence_level
            ))
        
        # Calculate performance metrics
        mae = mean_absolute_error(values, smoothed_values)
        rmse = np.sqrt(mean_squared_error(values, smoothed_values))
        r2 = max(0, r2_score(values, smoothed_values))
        
        performance = {
            'mae': mae,
            'rmse': rmse,
            'r_squared': r2,
            'parameters': {
                'alpha': alpha,
                'forecast_value': forecast_value,
                'residual_std': residual_std
            }
        }
        
        return forecast_points, performance
    
    def _determine_trend_direction(self, change_percent: float) -> str:
        """Determine trend direction based on percentage change."""
        
        if change_percent > 5.0:
            return "increasing"
        elif change_percent < -5.0:
            return "decreasing"
        else:
            return "stable"
    
    def evaluate_model_performance(
        self,
        historical_data: List[TimeSeriesPoint],
        method: ForecastMethod,
        test_days: int = 3
    ) -> ModelPerformance:
        """Evaluate model performance using historical data."""
        
        if len(historical_data) < test_days + settings.min_data_points:
            raise ValueError("Insufficient data for model evaluation")
        
        # Split data into train and test
        split_point = len(historical_data) - test_days
        train_data = historical_data[:split_point]
        test_data = historical_data[split_point:]
        
        # Generate forecasts for test period
        predictions = []
        actuals = []
        
        for i in range(len(test_data)):
            # Use data up to current point for prediction
            current_train_data = train_data + test_data[:i] if i > 0 else train_data
            
            try:
                forecast = self.generate_forecast(
                    current_train_data, 
                    method, 
                    horizon_minutes=1,  # 1-minute ahead prediction
                    confidence_level=0.95
                )
                
                if forecast.forecast_points:
                    predictions.append(forecast.forecast_points[0].predicted_value)
                    actuals.append(test_data[i].value)
            
            except Exception as e:
                logger.warning(f"Failed to generate forecast for evaluation: {e}")
                continue
        
        if not predictions:
            raise ValueError("No valid predictions generated for evaluation")
        
        # Calculate metrics
        predictions = np.array(predictions)
        actuals = np.array(actuals)
        
        mae = mean_absolute_error(actuals, predictions)
        rmse = np.sqrt(mean_squared_error(actuals, predictions))
        mape = np.mean(np.abs((actuals - predictions) / np.maximum(actuals, 1e-8))) * 100
        r2 = max(0, r2_score(actuals, predictions))
        
        # Calculate trend accuracy
        actual_trends = np.diff(actuals) > 0
        predicted_trends = np.diff(predictions) > 0
        trend_accuracy = np.mean(actual_trends == predicted_trends) * 100 if len(actual_trends) > 0 else 50.0
        
        # Calculate direction accuracy (up/down/same)
        actual_directions = np.sign(np.diff(actuals))
        predicted_directions = np.sign(np.diff(predictions))
        direction_accuracy = np.mean(actual_directions == predicted_directions) * 100 if len(actual_directions) > 0 else 50.0
        
        service_name = historical_data[0].service_name if historical_data else None
        
        return ModelPerformance(
            model_name=method.value,
            service_name=service_name,
            training_period_days=len(train_data),
            test_period_days=test_days,
            mean_absolute_error=mae,
            root_mean_square_error=rmse,
            mean_absolute_percentage_error=mape,
            r_squared=r2,
            trend_accuracy=trend_accuracy,
            direction_accuracy=direction_accuracy,
            last_trained=datetime.now(),
            training_data_points=len(train_data),
            model_parameters={
                'method': method.value,
                'test_predictions': len(predictions),
                'evaluation_period': test_days
            }
        )
    
    def batch_forecast_services(
        self,
        service_data: Dict[str, List[TimeSeriesPoint]],
        method: ForecastMethod = ForecastMethod.LINEAR_TREND,
        horizon_minutes: int = 60
    ) -> Dict[str, ForecastResponse]:
        """Generate forecasts for multiple services."""
        
        results = {}
        
        for service_name, data in service_data.items():
            try:
                if len(data) >= settings.min_data_points:
                    forecast = self.generate_forecast(
                        data, method, horizon_minutes
                    )
                    results[service_name] = forecast
                else:
                    logger.warning(f"Insufficient data for {service_name}: {len(data)} points")
            
            except Exception as e:
                logger.error(f"Failed to generate forecast for {service_name}: {e}")
                continue
        
        return results
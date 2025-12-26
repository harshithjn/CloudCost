"""
CloudCost Forecasting Service

A lightweight forecasting service for cloud cost predictions using simple
statistical models and machine learning techniques.
"""

__version__ = "1.0.0"
__author__ = "CloudCost Team"

from .config import settings
from .models import (
    ForecastRequest,
    ForecastResponse,
    ComprehensiveForecast,
    ForecastMethod,
    ForecastType,
    TimeSeriesPoint,
    ForecastPoint
)
from .engine import ForecastingEngine
from .database import DatabaseService

__all__ = [
    "settings",
    "ForecastRequest",
    "ForecastResponse", 
    "ComprehensiveForecast",
    "ForecastMethod",
    "ForecastType",
    "TimeSeriesPoint",
    "ForecastPoint",
    "ForecastingEngine",
    "DatabaseService"
]
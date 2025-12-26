#!/usr/bin/env python3

import asyncio
import argparse
import json
import sys
from datetime import datetime, timedelta
from typing import Optional

from .config import settings
from .database import DatabaseService
from .engine import ForecastingEngine
from .models import ForecastMethod, ForecastType


async def main():
    """Main CLI entry point."""
    
    parser = argparse.ArgumentParser(
        description="CloudCost Forecasting CLI",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog="""
Examples:
  python -m forecasting.cli forecast --service AmazonEC2 --horizon 60
  python -m forecasting.cli forecast --service AmazonS3 --method moving_average
  python -m forecasting.cli batch --horizon 120 --method exponential_smoothing
  python -m forecasting.cli services
  python -m forecasting.cli evaluate --service AmazonEC2 --method linear_trend
        """
    )
    
    subparsers = parser.add_subparsers(dest='command', help='Available commands')
    
    # Forecast command
    forecast_parser = subparsers.add_parser('forecast', help='Generate forecast for a service')
    forecast_parser.add_argument('--service', required=True, help='Service name to forecast')
    forecast_parser.add_argument('--resource', help='Specific resource ID (optional)')
    forecast_parser.add_argument('--method', choices=['linear_trend', 'moving_average', 'exponential_smoothing'], 
                                default='linear_trend', help='Forecasting method')
    forecast_parser.add_argument('--horizon', type=int, default=60, help='Forecast horizon in minutes')
    forecast_parser.add_argument('--confidence', type=float, default=0.95, help='Confidence level')
    forecast_parser.add_argument('--format', choices=['json', 'table'], default='table', help='Output format')
    
    # Batch forecast command
    batch_parser = subparsers.add_parser('batch', help='Generate forecasts for all services')
    batch_parser.add_argument('--method', choices=['linear_trend', 'moving_average', 'exponential_smoothing'], 
                             default='linear_trend', help='Forecasting method')
    batch_parser.add_argument('--horizon', type=int, default=60, help='Forecast horizon in minutes')
    batch_parser.add_argument('--confidence', type=float, default=0.95, help='Confidence level')
    batch_parser.add_argument('--format', choices=['json', 'table'], default='table', help='Output format')
    
    # Services command
    services_parser = subparsers.add_parser('services', help='List available services')
    
    # Evaluate command
    evaluate_parser = subparsers.add_parser('evaluate', help='Evaluate model performance')
    evaluate_parser.add_argument('--service', required=True, help='Service name to evaluate')
    evaluate_parser.add_argument('--method', choices=['linear_trend', 'moving_average', 'exponential_smoothing'], 
                                default='linear_trend', help='Forecasting method')
    evaluate_parser.add_argument('--test-days', type=int, default=3, help='Days to use for testing')
    
    # Server command
    server_parser = subparsers.add_parser('server', help='Start forecasting server')
    server_parser.add_argument('--host', default=settings.api_host, help='Server host')
    server_parser.add_argument('--port', type=int, default=settings.api_port, help='Server port')
    
    args = parser.parse_args()
    
    if not args.command:
        parser.print_help()
        return
    
    # Initialize services
    db_service = DatabaseService()
    forecast_engine = ForecastingEngine()
    
    try:
        await db_service.connect()
        
        if args.command == 'forecast':
            await handle_forecast_command(args, db_service, forecast_engine)
        elif args.command == 'batch':
            await handle_batch_command(args, db_service, forecast_engine)
        elif args.command == 'services':
            await handle_services_command(args, db_service)
        elif args.command == 'evaluate':
            await handle_evaluate_command(args, db_service, forecast_engine)
        elif args.command == 'server':
            await handle_server_command(args)
        
    except KeyboardInterrupt:
        print("\n  Operation cancelled by user")
    except Exception as e:
        print(f" Error: {e}")
        sys.exit(1)
    finally:
        await db_service.disconnect()


async def handle_forecast_command(args, db_service: DatabaseService, engine: ForecastingEngine):
    """Handle forecast command."""
    
    print(f" Generating forecast for {args.service}...")
    
    # Get historical data
    historical_data = await db_service.get_historical_data(
        service_name=args.service,
        resource_id=args.resource,
        days_back=30
    )
    
    if len(historical_data) < settings.min_data_points:
        print(f" Insufficient data for {args.service}: {len(historical_data)} points (need {settings.min_data_points})")
        return
    
    # Generate forecast
    method = ForecastMethod(args.method)
    forecast = engine.generate_forecast(
        historical_data=historical_data,
        method=method,
        horizon_minutes=args.horizon,
        confidence_level=args.confidence
    )
    
    # Output results
    if args.format == 'json':
        print(json.dumps(forecast.dict(), indent=2, default=str))
    else:
        print_forecast_table(forecast)


async def handle_batch_command(args, db_service: DatabaseService, engine: ForecastingEngine):
    """Handle batch forecast command."""
    
    print(f" Generating batch forecasts...")
    
    # Get services
    services = await db_service.get_service_list()
    if not services:
        print(" No services found")
        return
    
    # Get data for all services
    service_data = {}
    for service in services:
        data = await db_service.get_historical_data(
            service_name=service,
            days_back=30
        )
        if len(data) >= settings.min_data_points:
            service_data[service] = data
    
    if not service_data:
        print(" No services have sufficient data")
        return
    
    # Generate forecasts
    method = ForecastMethod(args.method)
    forecasts = engine.batch_forecast_services(
        service_data=service_data,
        method=method,
        horizon_minutes=args.horizon
    )
    
    # Output results
    if args.format == 'json':
        forecast_dict = {k: v.dict() for k, v in forecasts.items()}
        print(json.dumps(forecast_dict, indent=2, default=str))
    else:
        print_batch_forecast_table(forecasts)


async def handle_services_command(args, db_service: DatabaseService):
    """Handle services command."""
    
    services = await db_service.get_service_list()
    
    if not services:
        print(" No services found")
        return
    
    print(f" Available Services ({len(services)}):")
    print("=" * 40)
    
    for i, service in enumerate(services, 1):
        # Get data count for each service
        data = await db_service.get_historical_data(service_name=service, days_back=30)
        status = " Ready" if len(data) >= settings.min_data_points else f"  Insufficient data ({len(data)} points)"
        print(f"{i:2d}. {service:<25} {status}")


async def handle_evaluate_command(args, db_service: DatabaseService, engine: ForecastingEngine):
    """Handle evaluate command."""
    
    print(f" Evaluating model performance for {args.service}...")
    
    # Get historical data
    historical_data = await db_service.get_historical_data(
        service_name=args.service,
        days_back=30
    )
    
    if len(historical_data) < args.test_days + settings.min_data_points:
        print(f" Insufficient data for evaluation: {len(historical_data)} points")
        return
    
    # Evaluate model
    method = ForecastMethod(args.method)
    performance = engine.evaluate_model_performance(
        historical_data=historical_data,
        method=method,
        test_days=args.test_days
    )
    
    # Print results
    print_performance_table(performance)


async def handle_server_command(args):
    """Handle server command."""
    
    print(f" Starting forecasting server on {args.host}:{args.port}")
    
    import uvicorn
    uvicorn.run(
        "forecasting.main:app",
        host=args.host,
        port=args.port,
        log_level=settings.log_level,
        reload=False
    )


def print_forecast_table(forecast):
    """Print forecast in table format."""
    
    print(f"\n Forecast Results for {forecast.service_name}")
    print("=" * 60)
    print(f"Method: {forecast.forecast_method.value}")
    print(f"Generated: {forecast.generated_at.strftime('%Y-%m-%d %H:%M:%S')}")
    print(f"Horizon: {forecast.forecast_horizon_minutes} minutes")
    print(f"Confidence: {forecast.confidence_level:.0%}")
    print(f"Data Points: {forecast.data_points_used}")
    
    if forecast.model_accuracy is not None:
        print(f"Model R²: {forecast.model_accuracy:.3f}")
    if forecast.mean_absolute_error is not None:
        print(f"MAE: ${forecast.mean_absolute_error:.2f}")
    
    print(f"\n Current vs Predicted:")
    print(f"Current Value: ${forecast.current_value:.2f}")
    if forecast.predicted_change is not None:
        change_symbol = "" if forecast.predicted_change > 0 else "📉" if forecast.predicted_change < 0 else "➡"
        print(f"Predicted Change: {change_symbol} ${forecast.predicted_change:.2f} ({forecast.predicted_change_percent:.1f}%)")
    print(f"Trend Direction: {forecast.trend_direction}")
    
    if forecast.forecast_points:
        print(f"\n🔮 Forecast Points (first 5):")
        print(f"{'Time':<20} {'Predicted':<12} {'Lower':<12} {'Upper':<12}")
        print("-" * 60)
        
        for point in forecast.forecast_points[:5]:
            print(f"{point.timestamp.strftime('%H:%M:%S'):<20} "
                  f"${point.predicted_value:<11.2f} "
                  f"${point.confidence_lower:<11.2f} "
                  f"${point.confidence_upper:<11.2f}")


def print_batch_forecast_table(forecasts):
    """Print batch forecasts in table format."""
    
    print(f"\n Batch Forecast Results ({len(forecasts)} services)")
    print("=" * 80)
    print(f"{'Service':<20} {'Current':<12} {'Predicted':<12} {'Change':<12} {'Trend':<12}")
    print("-" * 80)
    
    # Sort by absolute change
    sorted_forecasts = sorted(
        forecasts.items(),
        key=lambda x: abs(x[1].predicted_change or 0),
        reverse=True
    )
    
    for service_name, forecast in sorted_forecasts:
        current = forecast.current_value or 0
        predicted = forecast.forecast_points[0].predicted_value if forecast.forecast_points else current
        change = predicted - current
        change_percent = (change / current * 100) if current > 0 else 0
        
        change_str = f"${change:+.2f} ({change_percent:+.1f}%)"
        trend_symbol = "" if change > 0 else "📉" if change < 0 else "➡"
        trend_str = f"{trend_symbol} {forecast.trend_direction}"
        
        print(f"{service_name:<20} ${current:<11.2f} ${predicted:<11.2f} {change_str:<12} {trend_str:<12}")


def print_performance_table(performance):
    """Print model performance in table format."""
    
    print(f"\n Model Performance: {performance.model_name}")
    print("=" * 50)
    print(f"Service: {performance.service_name}")
    print(f"Training Period: {performance.training_period_days} days")
    print(f"Test Period: {performance.test_period_days} days")
    print(f"Training Data Points: {performance.training_data_points}")
    print(f"Last Trained: {performance.last_trained.strftime('%Y-%m-%d %H:%M:%S')}")
    
    print(f"\n Accuracy Metrics:")
    print(f"R-squared: {performance.r_squared:.3f}")
    print(f"Mean Absolute Error: ${performance.mean_absolute_error:.2f}")
    print(f"Root Mean Square Error: ${performance.root_mean_square_error:.2f}")
    print(f"Mean Absolute Percentage Error: {performance.mean_absolute_percentage_error:.1f}%")
    
    print(f"\n Trend Accuracy:")
    print(f"Trend Accuracy: {performance.trend_accuracy:.1f}%")
    print(f"Direction Accuracy: {performance.direction_accuracy:.1f}%")
    
    # Performance assessment
    if performance.r_squared > 0.8:
        assessment = "🟢 Excellent"
    elif performance.r_squared > 0.6:
        assessment = "🟡 Good"
    elif performance.r_squared > 0.4:
        assessment = "🟠 Fair"
    else:
        assessment = "🔴 Poor"
    
    print(f"\n Overall Assessment: {assessment}")


if __name__ == "__main__":
    asyncio.run(main())
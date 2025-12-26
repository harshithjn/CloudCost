import asyncio
import logging
import uuid
from datetime import datetime, timedelta
from typing import List, Optional, Dict, Any

from fastapi import FastAPI, HTTPException, BackgroundTasks, Depends
from fastapi.middleware.cors import CORSMiddleware
from contextlib import asynccontextmanager

from .config import settings
from .database import DatabaseService
from .engine import ForecastingEngine
from .models import (
    ForecastRequest, ForecastResponse, ComprehensiveForecast,
    ServiceForecast, ForecastingJob, ModelPerformance,
    ForecastMethod, TimeSeriesPoint
)

# Configure logging
logging.basicConfig(
    level=getattr(logging, settings.log_level.upper()),
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)

# Global instances
db_service = DatabaseService()
forecast_engine = ForecastingEngine()


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Application lifespan manager."""
    # Startup
    logger.info(" Starting CloudCost Forecasting Service")
    await db_service.connect()
    yield
    # Shutdown
    logger.info(" Shutting down CloudCost Forecasting Service")
    await db_service.disconnect()


# Create FastAPI app
app = FastAPI(
    title="CloudCost Forecasting Service",
    description="Lightweight forecasting service for cloud cost predictions",
    version="1.0.0",
    lifespan=lifespan
)

# Add CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


# Dependency to get database service
async def get_db_service() -> DatabaseService:
    return db_service


# Dependency to get forecasting engine
def get_forecast_engine() -> ForecastingEngine:
    return forecast_engine


@app.get("/health")
async def health_check():
    """Health check endpoint."""
    return {
        "status": "healthy",
        "service": "forecasting",
        "version": "1.0.0",
        "timestamp": datetime.now(),
        "database_connected": db_service.pool is not None
    }


@app.post("/forecast", response_model=ForecastResponse)
async def generate_forecast(
    request: ForecastRequest,
    db: DatabaseService = Depends(get_db_service),
    engine: ForecastingEngine = Depends(get_forecast_engine)
):
    """Generate a forecast for specific service/resource."""
    
    logger.info(f" Forecast request: {request.service_name}, method: {request.forecast_method}")
    
    try:
        # Get historical data
        historical_data = await db.get_historical_data(
            service_name=request.service_name,
            resource_id=request.resource_id,
            days_back=30,  # Use 30 days of data
            data_type=request.forecast_type.value
        )
        
        if len(historical_data) < settings.min_data_points:
            raise HTTPException(
                status_code=400,
                detail=f"Insufficient historical data. Need at least {settings.min_data_points} points, got {len(historical_data)}"
            )
        
        # Generate forecast
        forecast = engine.generate_forecast(
            historical_data=historical_data,
            method=request.forecast_method,
            horizon_minutes=request.horizon_minutes,
            confidence_level=request.confidence_level
        )
        
        # Store results in database
        forecast_points_data = [
            {
                'timestamp': point.timestamp,
                'predicted_value': point.predicted_value,
                'confidence_lower': point.confidence_lower,
                'confidence_upper': point.confidence_upper,
                'confidence_level': point.confidence_level
            }
            for point in forecast.forecast_points
        ]
        
        await db.store_forecast_results(
            service_name=request.service_name or "unknown",
            resource_id=request.resource_id,
            forecast_type=request.forecast_type.value,
            forecast_method=request.forecast_method.value,
            forecast_points=forecast_points_data
        )
        
        # Don't include historical data in response if not requested
        if not request.include_historical:
            forecast.historical_data = []
        
        logger.info(f" Generated forecast for {request.service_name}: {len(forecast.forecast_points)} points")
        return forecast
    
    except ValueError as e:
        logger.error(f" Forecast generation failed: {e}")
        raise HTTPException(status_code=400, detail=str(e))
    
    except Exception as e:
        logger.error(f" Unexpected error in forecast generation: {e}")
        raise HTTPException(status_code=500, detail="Internal server error")


@app.get("/forecast/comprehensive", response_model=ComprehensiveForecast)
async def generate_comprehensive_forecast(
    horizon_minutes: int = 60,
    method: ForecastMethod = ForecastMethod.LINEAR_TREND,
    confidence_level: float = 0.95,
    background_tasks: BackgroundTasks = BackgroundTasks(),
    db: DatabaseService = Depends(get_db_service),
    engine: ForecastingEngine = Depends(get_forecast_engine)
):
    """Generate comprehensive forecast for all services."""
    
    logger.info(f" Comprehensive forecast request: {horizon_minutes}min, method: {method}")
    
    try:
        # Get list of services
        services = await db.get_service_list()
        
        if not services:
            raise HTTPException(status_code=404, detail="No services found with cost data")
        
        # Get historical data for all services
        service_data = {}
        for service in services:
            data = await db.get_historical_data(
                service_name=service,
                days_back=30
            )
            if len(data) >= settings.min_data_points:
                service_data[service] = data
        
        if not service_data:
            raise HTTPException(status_code=400, detail="Insufficient data for any service")
        
        # Generate forecasts for all services
        forecasts = engine.batch_forecast_services(
            service_data=service_data,
            method=method,
            horizon_minutes=horizon_minutes
        )
        
        # Calculate current and predicted totals
        current_total_cost = 0.0
        predicted_total_cost = 0.0
        service_forecasts = []
        
        for service_name, forecast in forecasts.items():
            current_cost = forecast.current_value or 0.0
            predicted_cost = forecast.forecast_points[0].predicted_value if forecast.forecast_points else current_cost
            
            current_total_cost += current_cost
            predicted_total_cost += predicted_cost
            
            cost_change = predicted_cost - current_cost
            cost_change_percent = (cost_change / current_cost * 100) if current_cost > 0 else 0.0
            
            service_forecasts.append(ServiceForecast(
                service_name=service_name,
                current_daily_cost=current_cost,
                predicted_daily_cost=predicted_cost,
                cost_change=cost_change,
                cost_change_percent=cost_change_percent,
                confidence_level=confidence_level,
                trend_direction=forecast.trend_direction or "stable",
                forecast_points=forecast.forecast_points[:5]  # Limit to first 5 points
            ))
        
        # Sort by cost change
        service_forecasts.sort(key=lambda x: abs(x.cost_change), reverse=True)
        
        # Identify top movers
        top_increasing = [sf.service_name for sf in service_forecasts if sf.cost_change_percent > 10][:3]
        top_decreasing = [sf.service_name for sf in service_forecasts if sf.cost_change_percent < -10][:3]
        
        # Generate alerts and insights
        cost_alerts = []
        insights = []
        
        total_change_percent = ((predicted_total_cost - current_total_cost) / current_total_cost * 100) if current_total_cost > 0 else 0.0
        
        if abs(total_change_percent) > 15:
            cost_alerts.append(f"Significant cost change predicted: {total_change_percent:.1f}%")
        
        if top_increasing:
            insights.append(f"Services with increasing costs: {', '.join(top_increasing)}")
        
        if top_decreasing:
            insights.append(f"Services with decreasing costs: {', '.join(top_decreasing)}")
        
        # Calculate data quality score (simplified)
        total_data_points = sum(len(data) for data in service_data.values())
        expected_data_points = len(service_data) * 30  # 30 days per service
        data_quality_score = min(1.0, total_data_points / expected_data_points)
        
        comprehensive_forecast = ComprehensiveForecast(
            generated_at=datetime.now(),
            forecast_horizon_minutes=horizon_minutes,
            total_services=len(service_forecasts),
            current_total_cost=current_total_cost,
            predicted_total_cost=predicted_total_cost,
            total_cost_change=predicted_total_cost - current_total_cost,
            total_cost_change_percent=total_change_percent,
            service_forecasts=service_forecasts,
            top_increasing_services=top_increasing,
            top_decreasing_services=top_decreasing,
            cost_alerts=cost_alerts,
            insights=insights,
            forecast_method=method,
            confidence_level=confidence_level,
            data_quality_score=data_quality_score
        )
        
        logger.info(f" Generated comprehensive forecast for {len(service_forecasts)} services")
        return comprehensive_forecast
    
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f" Comprehensive forecast failed: {e}")
        raise HTTPException(status_code=500, detail="Internal server error")


@app.get("/services")
async def list_services(db: DatabaseService = Depends(get_db_service)):
    """List available services for forecasting."""
    
    try:
        services = await db.get_service_list()
        return {
            "services": services,
            "total_count": len(services),
            "timestamp": datetime.now()
        }
    
    except Exception as e:
        logger.error(f" Failed to list services: {e}")
        raise HTTPException(status_code=500, detail="Internal server error")


@app.post("/jobs/forecast", response_model=Dict[str, str])
async def create_forecast_job(
    request: ForecastRequest,
    background_tasks: BackgroundTasks,
    db: DatabaseService = Depends(get_db_service)
):
    """Create a background forecasting job."""
    
    job_id = str(uuid.uuid4())
    
    job = ForecastingJob(
        job_id=job_id,
        job_type="single_forecast",
        service_name=request.service_name,
        forecast_method=request.forecast_method,
        status="pending",
        created_at=datetime.now(),
        current_step="initialized"
    )
    
    try:
        await db.create_forecasting_job(job)
        
        # Add background task
        background_tasks.add_task(
            run_forecast_job,
            job_id,
            request,
            db,
            forecast_engine
        )
        
        logger.info(f" Created forecast job: {job_id}")
        return {"job_id": job_id, "status": "created"}
    
    except Exception as e:
        logger.error(f" Failed to create forecast job: {e}")
        raise HTTPException(status_code=500, detail="Failed to create job")


@app.get("/jobs/{job_id}")
async def get_job_status(
    job_id: str,
    db: DatabaseService = Depends(get_db_service)
):
    """Get status of a forecasting job."""
    
    try:
        job_status = await db.get_job_status(job_id)
        
        if not job_status:
            raise HTTPException(status_code=404, detail="Job not found")
        
        return job_status
    
    except HTTPException:
        raise
    except Exception as e:
        logger.error(f" Failed to get job status: {e}")
        raise HTTPException(status_code=500, detail="Internal server error")


@app.get("/models/performance")
async def get_model_performance(
    service_name: Optional[str] = None,
    db: DatabaseService = Depends(get_db_service)
):
    """Get model performance metrics."""
    
    # This would typically query the database for stored performance metrics
    # For now, return a placeholder response
    
    return {
        "message": "Model performance endpoint - implementation pending",
        "service_name": service_name,
        "timestamp": datetime.now()
    }


async def run_forecast_job(
    job_id: str,
    request: ForecastRequest,
    db: DatabaseService,
    engine: ForecastingEngine
):
    """Run forecasting job in background."""
    
    try:
        await db.update_job_progress(job_id, 10.0, "starting", "running")
        
        # Get historical data
        await db.update_job_progress(job_id, 30.0, "fetching_data")
        historical_data = await db.get_historical_data(
            service_name=request.service_name,
            resource_id=request.resource_id,
            days_back=30
        )
        
        if len(historical_data) < settings.min_data_points:
            await db.complete_job(
                job_id, "failed", 
                f"Insufficient data: {len(historical_data)} points"
            )
            return
        
        # Generate forecast
        await db.update_job_progress(job_id, 60.0, "generating_forecast")
        forecast = engine.generate_forecast(
            historical_data=historical_data,
            method=request.forecast_method,
            horizon_minutes=request.horizon_minutes,
            confidence_level=request.confidence_level
        )
        
        # Store results
        await db.update_job_progress(job_id, 90.0, "storing_results")
        forecast_points_data = [
            {
                'timestamp': point.timestamp,
                'predicted_value': point.predicted_value,
                'confidence_lower': point.confidence_lower,
                'confidence_upper': point.confidence_upper,
                'confidence_level': point.confidence_level
            }
            for point in forecast.forecast_points
        ]
        
        await db.store_forecast_results(
            service_name=request.service_name or "unknown",
            resource_id=request.resource_id,
            forecast_type=request.forecast_type.value,
            forecast_method=request.forecast_method.value,
            forecast_points=forecast_points_data
        )
        
        # Complete job
        await db.complete_job(
            job_id, "completed", 
            forecast_count=len(forecast.forecast_points)
        )
        
        logger.info(f" Completed forecast job: {job_id}")
    
    except Exception as e:
        logger.error(f" Forecast job failed: {job_id}, error: {e}")
        await db.complete_job(job_id, "failed", str(e))


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(
        "main:app",
        host=settings.api_host,
        port=settings.api_port,
        log_level=settings.log_level,
        reload=True
    )
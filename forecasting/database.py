import asyncio
import asyncpg
import logging
from datetime import datetime, timedelta
from typing import List, Optional, Dict, Any
from .config import settings
from .models import TimeSeriesPoint, HistoricalData, ForecastingJob, ModelPerformance

logger = logging.getLogger(__name__)


class DatabaseService:
    """Database service for forecasting data operations."""
    
    def __init__(self):
        self.pool: Optional[asyncpg.Pool] = None
    
    async def connect(self):
        """Establish database connection pool."""
        try:
            self.pool = await asyncpg.create_pool(
                settings.postgres_dsn,
                min_size=2,
                max_size=10,
                command_timeout=30
            )
            logger.info(" Database connection pool established")
            
            # Initialize forecasting schema
            await self._initialize_schema()
            
        except Exception as e:
            logger.error(f" Failed to connect to database: {e}")
            raise
    
    async def disconnect(self):
        """Close database connection pool."""
        if self.pool:
            await self.pool.close()
            logger.info("Database connection pool closed")
    
    async def _initialize_schema(self):
        """Initialize forecasting database schema."""
        schema_queries = [
            # Forecasting jobs table
            """
            CREATE TABLE IF NOT EXISTS forecasting_jobs (
                job_id VARCHAR(100) PRIMARY KEY,
                job_type VARCHAR(50) NOT NULL,
                status VARCHAR(20) NOT NULL DEFAULT 'pending',
                service_name VARCHAR(100),
                forecast_method VARCHAR(50) NOT NULL,
                created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                started_at TIMESTAMP,
                completed_at TIMESTAMP,
                error_message TEXT,
                forecast_count INTEGER DEFAULT 0,
                alerts_generated INTEGER DEFAULT 0,
                progress_percent DECIMAL(5,2) DEFAULT 0.0,
                current_step VARCHAR(100) DEFAULT 'initialized'
            )
            """,
            
            # Model performance table
            """
            CREATE TABLE IF NOT EXISTS model_performance (
                id SERIAL PRIMARY KEY,
                model_name VARCHAR(100) NOT NULL,
                service_name VARCHAR(100),
                training_period_days INTEGER NOT NULL,
                test_period_days INTEGER NOT NULL,
                mean_absolute_error DECIMAL(12,4) NOT NULL,
                root_mean_square_error DECIMAL(12,4) NOT NULL,
                mean_absolute_percentage_error DECIMAL(8,4) NOT NULL,
                r_squared DECIMAL(8,4) NOT NULL,
                trend_accuracy DECIMAL(8,4) NOT NULL,
                direction_accuracy DECIMAL(8,4) NOT NULL,
                last_trained TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                training_data_points INTEGER NOT NULL,
                model_parameters JSONB,
                UNIQUE(model_name, service_name)
            )
            """,
            
            # Forecast results table
            """
            CREATE TABLE IF NOT EXISTS forecast_results (
                id SERIAL PRIMARY KEY,
                service_name VARCHAR(100) NOT NULL,
                resource_id VARCHAR(200),
                forecast_type VARCHAR(20) NOT NULL,
                forecast_method VARCHAR(50) NOT NULL,
                generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                forecast_timestamp TIMESTAMP NOT NULL,
                predicted_value DECIMAL(12,4) NOT NULL,
                confidence_lower DECIMAL(12,4) NOT NULL,
                confidence_upper DECIMAL(12,4) NOT NULL,
                confidence_level DECIMAL(5,2) NOT NULL,
                actual_value DECIMAL(12,4),
                prediction_error DECIMAL(12,4),
                INDEX(service_name, forecast_timestamp),
                INDEX(generated_at)
            )
            """,
            
            # Forecast alerts table
            """
            CREATE TABLE IF NOT EXISTS forecast_alerts (
                alert_id VARCHAR(100) PRIMARY KEY,
                service_name VARCHAR(100) NOT NULL,
                alert_type VARCHAR(50) NOT NULL,
                severity VARCHAR(20) NOT NULL,
                message TEXT NOT NULL,
                predicted_value DECIMAL(12,4) NOT NULL,
                threshold_value DECIMAL(12,4) NOT NULL,
                confidence DECIMAL(5,2) NOT NULL,
                created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                expires_at TIMESTAMP NOT NULL,
                acknowledged BOOLEAN DEFAULT FALSE,
                INDEX(service_name, created_at),
                INDEX(severity, created_at)
            )
            """,
            
            # Indexes for better performance
            "CREATE INDEX IF NOT EXISTS idx_forecasting_jobs_status ON forecasting_jobs(status, created_at)",
            "CREATE INDEX IF NOT EXISTS idx_model_performance_service ON model_performance(service_name, last_trained)",
            "CREATE INDEX IF NOT EXISTS idx_forecast_results_service_time ON forecast_results(service_name, forecast_timestamp)",
            "CREATE INDEX IF NOT EXISTS idx_forecast_alerts_active ON forecast_alerts(expires_at, acknowledged)",
        ]
        
        async with self.pool.acquire() as conn:
            for query in schema_queries:
                try:
                    await conn.execute(query)
                except Exception as e:
                    logger.error(f"Failed to execute schema query: {e}")
                    # Continue with other queries
        
        logger.info(" Forecasting database schema initialized")
    
    async def get_historical_data(
        self, 
        service_name: Optional[str] = None,
        resource_id: Optional[str] = None,
        days_back: int = 30,
        data_type: str = "cost"
    ) -> List[TimeSeriesPoint]:
        """Get historical data for forecasting."""
        
        # Determine which table to query based on data type
        if data_type == "cost":
            table = "daily_cost_summary"
            value_column = "total_cost"
            date_column = "usage_date"
        else:
            table = "resource_costs"
            value_column = "total_cost"
            date_column = "usage_date"
        
        # Build query
        query = f"""
            SELECT {date_column} as timestamp, 
                   {value_column} as value,
                   service_name,
                   COALESCE(resource_id, '') as resource_id
            FROM {table}
            WHERE {date_column} >= $1
        """
        
        params = [datetime.now() - timedelta(days=days_back)]
        param_count = 1
        
        if service_name:
            param_count += 1
            query += f" AND service_name = ${param_count}"
            params.append(service_name)
        
        if resource_id:
            param_count += 1
            query += f" AND resource_id = ${param_count}"
            params.append(resource_id)
        
        query += f" ORDER BY {date_column} ASC"
        
        try:
            async with self.pool.acquire() as conn:
                rows = await conn.fetch(query, *params)
                
                return [
                    TimeSeriesPoint(
                        timestamp=row['timestamp'],
                        value=float(row['value']),
                        service_name=row['service_name'],
                        resource_id=row['resource_id'] if row['resource_id'] else None
                    )
                    for row in rows
                ]
        
        except Exception as e:
            logger.error(f"Failed to get historical data: {e}")
            return []
    
    async def get_service_list(self) -> List[str]:
        """Get list of services with cost data."""
        query = """
            SELECT DISTINCT service_name 
            FROM daily_cost_summary 
            WHERE usage_date >= $1
            ORDER BY service_name
        """
        
        try:
            async with self.pool.acquire() as conn:
                rows = await conn.fetch(query, datetime.now() - timedelta(days=7))
                return [row['service_name'] for row in rows]
        
        except Exception as e:
            logger.error(f"Failed to get service list: {e}")
            return []
    
    async def store_forecast_results(
        self,
        service_name: str,
        resource_id: Optional[str],
        forecast_type: str,
        forecast_method: str,
        forecast_points: List[Dict[str, Any]]
    ):
        """Store forecast results in database."""
        
        query = """
            INSERT INTO forecast_results 
            (service_name, resource_id, forecast_type, forecast_method, 
             forecast_timestamp, predicted_value, confidence_lower, 
             confidence_upper, confidence_level)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        """
        
        try:
            async with self.pool.acquire() as conn:
                for point in forecast_points:
                    await conn.execute(
                        query,
                        service_name,
                        resource_id,
                        forecast_type,
                        forecast_method,
                        point['timestamp'],
                        point['predicted_value'],
                        point['confidence_lower'],
                        point['confidence_upper'],
                        point['confidence_level']
                    )
            
            logger.info(f"Stored {len(forecast_points)} forecast points for {service_name}")
        
        except Exception as e:
            logger.error(f"Failed to store forecast results: {e}")
            raise
    
    async def create_forecasting_job(self, job: ForecastingJob) -> str:
        """Create a new forecasting job."""
        
        query = """
            INSERT INTO forecasting_jobs 
            (job_id, job_type, service_name, forecast_method, status, current_step)
            VALUES ($1, $2, $3, $4, $5, $6)
            RETURNING job_id
        """
        
        try:
            async with self.pool.acquire() as conn:
                result = await conn.fetchval(
                    query,
                    job.job_id,
                    job.job_type,
                    job.service_name,
                    job.forecast_method.value,
                    job.status,
                    job.current_step
                )
                return result
        
        except Exception as e:
            logger.error(f"Failed to create forecasting job: {e}")
            raise
    
    async def update_job_progress(
        self, 
        job_id: str, 
        progress_percent: float, 
        current_step: str,
        status: Optional[str] = None
    ):
        """Update job progress."""
        
        if status:
            query = """
                UPDATE forecasting_jobs 
                SET progress_percent = $2, current_step = $3, status = $4,
                    started_at = CASE WHEN started_at IS NULL THEN CURRENT_TIMESTAMP ELSE started_at END
                WHERE job_id = $1
            """
            params = [job_id, progress_percent, current_step, status]
        else:
            query = """
                UPDATE forecasting_jobs 
                SET progress_percent = $2, current_step = $3
                WHERE job_id = $1
            """
            params = [job_id, progress_percent, current_step]
        
        try:
            async with self.pool.acquire() as conn:
                await conn.execute(query, *params)
        
        except Exception as e:
            logger.error(f"Failed to update job progress: {e}")
    
    async def complete_job(
        self, 
        job_id: str, 
        status: str = "completed",
        error_message: Optional[str] = None,
        forecast_count: int = 0,
        alerts_generated: int = 0
    ):
        """Mark job as completed."""
        
        query = """
            UPDATE forecasting_jobs 
            SET status = $2, completed_at = CURRENT_TIMESTAMP, 
                error_message = $3, forecast_count = $4, alerts_generated = $5,
                progress_percent = 100.0
            WHERE job_id = $1
        """
        
        try:
            async with self.pool.acquire() as conn:
                await conn.execute(
                    query, job_id, status, error_message, 
                    forecast_count, alerts_generated
                )
        
        except Exception as e:
            logger.error(f"Failed to complete job: {e}")
    
    async def get_job_status(self, job_id: str) -> Optional[Dict[str, Any]]:
        """Get job status."""
        
        query = """
            SELECT job_id, job_type, status, service_name, forecast_method,
                   created_at, started_at, completed_at, error_message,
                   forecast_count, alerts_generated, progress_percent, current_step
            FROM forecasting_jobs 
            WHERE job_id = $1
        """
        
        try:
            async with self.pool.acquire() as conn:
                row = await conn.fetchrow(query, job_id)
                if row:
                    return dict(row)
                return None
        
        except Exception as e:
            logger.error(f"Failed to get job status: {e}")
            return None
    
    async def store_model_performance(self, performance: ModelPerformance):
        """Store model performance metrics."""
        
        query = """
            INSERT INTO model_performance 
            (model_name, service_name, training_period_days, test_period_days,
             mean_absolute_error, root_mean_square_error, mean_absolute_percentage_error,
             r_squared, trend_accuracy, direction_accuracy, training_data_points,
             model_parameters)
            VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
            ON CONFLICT (model_name, service_name) 
            DO UPDATE SET
                training_period_days = EXCLUDED.training_period_days,
                test_period_days = EXCLUDED.test_period_days,
                mean_absolute_error = EXCLUDED.mean_absolute_error,
                root_mean_square_error = EXCLUDED.root_mean_square_error,
                mean_absolute_percentage_error = EXCLUDED.mean_absolute_percentage_error,
                r_squared = EXCLUDED.r_squared,
                trend_accuracy = EXCLUDED.trend_accuracy,
                direction_accuracy = EXCLUDED.direction_accuracy,
                last_trained = CURRENT_TIMESTAMP,
                training_data_points = EXCLUDED.training_data_points,
                model_parameters = EXCLUDED.model_parameters
        """
        
        try:
            async with self.pool.acquire() as conn:
                await conn.execute(
                    query,
                    performance.model_name,
                    performance.service_name,
                    performance.training_period_days,
                    performance.test_period_days,
                    performance.mean_absolute_error,
                    performance.root_mean_square_error,
                    performance.mean_absolute_percentage_error,
                    performance.r_squared,
                    performance.trend_accuracy,
                    performance.direction_accuracy,
                    performance.training_data_points,
                    performance.model_parameters
                )
        
        except Exception as e:
            logger.error(f"Failed to store model performance: {e}")
            raise
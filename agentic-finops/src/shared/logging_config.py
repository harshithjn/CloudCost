"""
Structured logging configuration for the Agentic FinOps Platform.
"""

import json
import logging
import sys
from datetime import datetime
from typing import Any, Dict

from pythonjsonlogger import jsonlogger

from .config import Config


class FinOpsFormatter(jsonlogger.JsonFormatter):
    """Custom JSON formatter for FinOps platform logging."""
    
    def add_fields(self, log_record: Dict[str, Any], record: logging.LogRecord, message_dict: Dict[str, Any]) -> None:
        super().add_fields(log_record, record, message_dict)
        
        # Add standard fields
        log_record['timestamp'] = datetime.utcnow().isoformat()
        log_record['level'] = record.levelname
        log_record['logger'] = record.name
        
        # Add context fields if available
        if hasattr(record, 'agent_id'):
            log_record['agent_id'] = record.agent_id
        if hasattr(record, 'correlation_id'):
            log_record['correlation_id'] = record.correlation_id
        if hasattr(record, 'finding_id'):
            log_record['finding_id'] = record.finding_id
        if hasattr(record, 'recommendation_id'):
            log_record['recommendation_id'] = record.recommendation_id


def setup_logging(agent_name: str) -> logging.Logger:
    """Setup structured logging for an agent."""
    
    # Create logger
    logger = logging.getLogger(agent_name)
    logger.setLevel(getattr(logging, Config.LOG_LEVEL.upper()))
    
    # Remove existing handlers
    for handler in logger.handlers[:]:
        logger.removeHandler(handler)
    
    # Create console handler with JSON formatter
    handler = logging.StreamHandler(sys.stdout)
    formatter = FinOpsFormatter(
        fmt='%(timestamp)s %(level)s %(logger)s %(message)s'
    )
    handler.setFormatter(formatter)
    
    logger.addHandler(handler)
    logger.propagate = False
    
    return logger


class LogContext:
    """Context manager for adding structured logging context."""
    
    def __init__(self, logger: logging.Logger, **context: Any):
        self.logger = logger
        self.context = context
        self.old_context = {}
    
    def __enter__(self):
        # Store old context and set new context
        for key, value in self.context.items():
            if hasattr(self.logger, key):
                self.old_context[key] = getattr(self.logger, key)
            setattr(self.logger, key, value)
        return self
    
    def __exit__(self, exc_type, exc_val, exc_tb):
        # Restore old context
        for key in self.context.keys():
            if key in self.old_context:
                setattr(self.logger, key, self.old_context[key])
            else:
                delattr(self.logger, key)


def log_agent_execution(logger: logging.Logger):
    """Decorator for logging agent execution."""
    
    def decorator(func):
        def wrapper(*args, **kwargs):
            start_time = datetime.utcnow()
            
            logger.info(
                f"Starting {func.__name__}",
                extra={
                    'function': func.__name__,
                    'start_time': start_time.isoformat()
                }
            )
            
            try:
                result = func(*args, **kwargs)
                
                end_time = datetime.utcnow()
                duration = (end_time - start_time).total_seconds()
                
                logger.info(
                    f"Completed {func.__name__}",
                    extra={
                        'function': func.__name__,
                        'duration_seconds': duration,
                        'status': 'success'
                    }
                )
                
                return result
                
            except Exception as e:
                end_time = datetime.utcnow()
                duration = (end_time - start_time).total_seconds()
                
                logger.error(
                    f"Failed {func.__name__}: {str(e)}",
                    extra={
                        'function': func.__name__,
                        'duration_seconds': duration,
                        'status': 'error',
                        'error': str(e),
                        'error_type': type(e).__name__
                    },
                    exc_info=True
                )
                
                raise
        
        return wrapper
    return decorator
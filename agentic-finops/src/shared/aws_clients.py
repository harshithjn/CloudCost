"""
AWS client management for the Agentic FinOps Platform.
"""

import boto3
from botocore.config import Config as BotoConfig
from typing import Dict, Any

try:
    from .config import Config
except ImportError:
    # For local testing
    from config import Config


class AWSClientManager:
    """Centralized AWS client management with proper configuration."""
    
    def __init__(self):
        self._clients: Dict[str, Any] = {}
        self._boto_config = BotoConfig(
            region_name=Config.AWS_REGION,
            retries={
                'max_attempts': Config.MAX_RETRY_ATTEMPTS,
                'mode': 'adaptive'
            }
        )
    
    def get_dynamodb_client(self):
        """Get DynamoDB client."""
        if 'dynamodb' not in self._clients:
            self._clients['dynamodb'] = boto3.client('dynamodb', config=self._boto_config)
        return self._clients['dynamodb']
    
    def get_dynamodb_resource(self):
        """Get DynamoDB resource."""
        if 'dynamodb_resource' not in self._clients:
            self._clients['dynamodb_resource'] = boto3.resource('dynamodb', config=self._boto_config)
        return self._clients['dynamodb_resource']
    
    def get_s3_client(self):
        """Get S3 client."""
        if 's3' not in self._clients:
            self._clients['s3'] = boto3.client('s3', config=self._boto_config)
        return self._clients['s3']
    
    def get_stepfunctions_client(self):
        """Get Step Functions client."""
        if 'stepfunctions' not in self._clients:
            self._clients['stepfunctions'] = boto3.client('stepfunctions', config=self._boto_config)
        return self._clients['stepfunctions']
    
    def get_eventbridge_client(self):
        """Get EventBridge client."""
        if 'events' not in self._clients:
            self._clients['events'] = boto3.client('events', config=self._boto_config)
        return self._clients['events']
    
    def get_ec2_client(self):
        """Get EC2 client."""
        if 'ec2' not in self._clients:
            self._clients['ec2'] = boto3.client('ec2', config=self._boto_config)
        return self._clients['ec2']
    
    def get_rds_client(self):
        """Get RDS client."""
        if 'rds' not in self._clients:
            self._clients['rds'] = boto3.client('rds', config=self._boto_config)
        return self._clients['rds']
    
    def get_lambda_client(self):
        """Get Lambda client."""
        if 'lambda' not in self._clients:
            self._clients['lambda'] = boto3.client('lambda', config=self._boto_config)
        return self._clients['lambda']


# Global client manager instance
aws_clients = AWSClientManager()
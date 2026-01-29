"""
DynamoDB utilities for the Agentic FinOps Platform.
"""

import json
from datetime import datetime
from decimal import Decimal
from typing import Any, Dict, List, Optional, Type, TypeVar
from boto3.dynamodb.conditions import Key, Attr
from botocore.exceptions import ClientError

try:
    from .aws_clients import aws_clients
    from .config import Config
    from .models import CostFinding, Recommendation, OptimizationAction
except ImportError:
    # For local testing
    from aws_clients import aws_clients
    from config import Config
    from models import CostFinding, Recommendation, OptimizationAction

T = TypeVar('T')


class DecimalEncoder(json.JSONEncoder):
    """JSON encoder for Decimal types."""
    
    def default(self, obj):
        if isinstance(obj, Decimal):
            return float(obj)
        if isinstance(obj, datetime):
            return obj.isoformat()
        return super().default(obj)


class DynamoDBRepository:
    """Base repository class for DynamoDB operations."""
    
    def __init__(self, table_name: str):
        self.table_name = table_name
        self.dynamodb = aws_clients.get_dynamodb_resource()
        self.table = self.dynamodb.Table(table_name)
    
    def put_item(self, item: Dict[str, Any]) -> bool:
        """Put an item into the table."""
        try:
            # Convert datetime objects to ISO strings
            processed_item = self._process_item_for_storage(item)
            
            self.table.put_item(Item=processed_item)
            return True
        except ClientError as e:
            raise Exception(f"Failed to put item: {e}")
    
    def get_item(self, key: Dict[str, Any]) -> Optional[Dict[str, Any]]:
        """Get an item from the table."""
        try:
            response = self.table.get_item(Key=key)
            return response.get('Item')
        except ClientError as e:
            raise Exception(f"Failed to get item: {e}")
    
    def query_items(self, key_condition: Any, filter_expression: Any = None, 
                   limit: Optional[int] = None) -> List[Dict[str, Any]]:
        """Query items from the table."""
        try:
            kwargs = {'KeyConditionExpression': key_condition}
            
            if filter_expression:
                kwargs['FilterExpression'] = filter_expression
            if limit:
                kwargs['Limit'] = limit
            
            response = self.table.query(**kwargs)
            return response.get('Items', [])
        except ClientError as e:
            raise Exception(f"Failed to query items: {e}")
    
    def scan_items(self, filter_expression: Any = None, 
                  limit: Optional[int] = None) -> List[Dict[str, Any]]:
        """Scan items from the table."""
        try:
            kwargs = {}
            
            if filter_expression:
                kwargs['FilterExpression'] = filter_expression
            if limit:
                kwargs['Limit'] = limit
            
            response = self.table.scan(**kwargs)
            return response.get('Items', [])
        except ClientError as e:
            raise Exception(f"Failed to scan items: {e}")
    
    def update_item(self, key: Dict[str, Any], update_expression: str, 
                   expression_attribute_values: Dict[str, Any]) -> bool:
        """Update an item in the table."""
        try:
            processed_values = self._process_item_for_storage(expression_attribute_values)
            
            self.table.update_item(
                Key=key,
                UpdateExpression=update_expression,
                ExpressionAttributeValues=processed_values
            )
            return True
        except ClientError as e:
            raise Exception(f"Failed to update item: {e}")
    
    def delete_item(self, key: Dict[str, Any]) -> bool:
        """Delete an item from the table."""
        try:
            self.table.delete_item(Key=key)
            return True
        except ClientError as e:
            raise Exception(f"Failed to delete item: {e}")
    
    def _process_item_for_storage(self, item: Dict[str, Any]) -> Dict[str, Any]:
        """Process item for DynamoDB storage (handle datetime, Decimal, etc.)."""
        processed = {}
        
        for key, value in item.items():
            if isinstance(value, datetime):
                processed[key] = value.isoformat()
            elif isinstance(value, dict):
                processed[key] = self._process_item_for_storage(value)
            elif isinstance(value, list):
                processed[key] = [
                    self._process_item_for_storage(v) if isinstance(v, dict) else v
                    for v in value
                ]
            else:
                processed[key] = value
        
        return processed


class CostFindingRepository(DynamoDBRepository):
    """Repository for CostFinding entities."""
    
    def __init__(self):
        super().__init__(Config.get_table_name("findings"))
    
    def create_finding(self, finding: CostFinding) -> bool:
        """Create a new cost finding."""
        item = finding.dict()
        return self.put_item(item)
    
    def get_finding(self, finding_id: str) -> Optional[CostFinding]:
        """Get a cost finding by ID."""
        item = self.get_item({'finding_id': finding_id})
        if item:
            return CostFinding(**item)
        return None
    
    def get_findings_by_service(self, service_name: str, 
                               limit: Optional[int] = None) -> List[CostFinding]:
        """Get findings for a specific service."""
        items = self.scan_items(
            filter_expression=Attr('service_name').eq(service_name),
            limit=limit
        )
        return [CostFinding(**item) for item in items]
    
    def get_active_findings(self, limit: Optional[int] = None) -> List[CostFinding]:
        """Get all active findings."""
        items = self.scan_items(
            filter_expression=Attr('status').eq('active'),
            limit=limit
        )
        return [CostFinding(**item) for item in items]
    
    def update_finding_status(self, finding_id: str, status: str) -> bool:
        """Update finding status."""
        return self.update_item(
            key={'finding_id': finding_id},
            update_expression='SET #status = :status, updated_at = :updated_at',
            expression_attribute_values={
                ':status': status,
                ':updated_at': datetime.utcnow().isoformat()
            }
        )


class RecommendationRepository(DynamoDBRepository):
    """Repository for Recommendation entities."""
    
    def __init__(self):
        super().__init__(Config.get_table_name("recommendations"))
    
    def create_recommendation(self, recommendation: Recommendation) -> bool:
        """Create a new recommendation."""
        item = recommendation.dict()
        return self.put_item(item)
    
    def get_recommendation(self, recommendation_id: str) -> Optional[Recommendation]:
        """Get a recommendation by ID."""
        item = self.get_item({'recommendation_id': recommendation_id})
        if item:
            return Recommendation(**item)
        return None
    
    def get_recommendations_by_finding(self, finding_id: str) -> List[Recommendation]:
        """Get recommendations for a specific finding."""
        items = self.scan_items(
            filter_expression=Attr('finding_id').eq(finding_id)
        )
        return [Recommendation(**item) for item in items]
    
    def get_pending_recommendations(self, limit: Optional[int] = None) -> List[Recommendation]:
        """Get all pending recommendations."""
        items = self.scan_items(
            filter_expression=Attr('status').eq('pending'),
            limit=limit
        )
        return [Recommendation(**item) for item in items]
    
    def approve_recommendation(self, recommendation_id: str, approved_by: str) -> bool:
        """Approve a recommendation."""
        return self.update_item(
            key={'recommendation_id': recommendation_id},
            update_expression='SET #status = :status, approved_by = :approved_by, approval_timestamp = :timestamp, updated_at = :updated_at',
            expression_attribute_values={
                ':status': 'approved',
                ':approved_by': approved_by,
                ':timestamp': datetime.utcnow().isoformat(),
                ':updated_at': datetime.utcnow().isoformat()
            }
        )


class OptimizationActionRepository(DynamoDBRepository):
    """Repository for OptimizationAction entities."""
    
    def __init__(self):
        super().__init__(Config.get_table_name("actions"))
    
    def create_action(self, action: OptimizationAction) -> bool:
        """Create a new optimization action."""
        item = action.dict()
        return self.put_item(item)
    
    def get_action(self, action_id: str) -> Optional[OptimizationAction]:
        """Get an optimization action by ID."""
        item = self.get_item({'action_id': action_id})
        if item:
            return OptimizationAction(**item)
        return None
    
    def get_actions_by_recommendation(self, recommendation_id: str) -> List[OptimizationAction]:
        """Get actions for a specific recommendation."""
        items = self.scan_items(
            filter_expression=Attr('recommendation_id').eq(recommendation_id)
        )
        return [OptimizationAction(**item) for item in items]
    
    def get_approved_actions(self, limit: Optional[int] = None) -> List[OptimizationAction]:
        """Get all approved actions ready for execution."""
        items = self.scan_items(
            filter_expression=Attr('status').eq('approved'),
            limit=limit
        )
        return [OptimizationAction(**item) for item in items]
    
    def update_action_status(self, action_id: str, status: str, 
                           execution_results: Optional[Dict[str, Any]] = None) -> bool:
        """Update action status and execution results."""
        update_expression = 'SET #status = :status, updated_at = :updated_at'
        expression_values = {
            ':status': status,
            ':updated_at': datetime.utcnow().isoformat()
        }
        
        if execution_results:
            update_expression += ', execution_results = :results'
            expression_values[':results'] = execution_results
        
        if status == 'implemented':
            update_expression += ', completion_timestamp = :completion'
            expression_values[':completion'] = datetime.utcnow().isoformat()
        
        return self.update_item(
            key={'action_id': action_id},
            update_expression=update_expression,
            expression_attribute_values=expression_values
        )
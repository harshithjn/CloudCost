#!/usr/bin/env python3
"""
Local test runner for Agentic FinOps Platform agents.
Tests agents in isolation without requiring AWS infrastructure.
"""

import json
import os
import sys
from datetime import datetime
from unittest.mock import Mock, patch
from typing import Dict, Any

# Add src to path
sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'src'))

# Mock AWS clients for local testing
def mock_aws_clients():
    """Mock AWS clients to avoid requiring real AWS credentials."""
    
    # Mock DynamoDB
    mock_dynamodb = Mock()
    mock_table = Mock()
    
    # Mock data for testing
    mock_finding_data = {
        'Item': {
            'finding_id': 'finding-spike-20250122-001',
            'finding_type': 'cost_spike',
            'service_name': 'EC2-Instance',
            'resource_id': 'i-0123456789abcdef0',
            'title': 'Cost spike detected: 2.2x increase',
            'description': 'Daily cost increased from $85.50 to $185.75',
            'current_cost': 185.75,
            'potential_savings': 100.25,
            'confidence_score': 0.85,
            'severity': 'high',
            'priority': 'high',
            'agent_id': 'cost_monitor_agent',
            'agent_reasoning': 'Detected cost spike above threshold',
            'status': 'active',
            'created_at': '2025-01-22T10:30:15Z'
        }
    }
    
    mock_action_data = {
        'Item': {
            'action_id': 'action-resize-20250122-001',
            'recommendation_id': 'rec-20250122-001',
            'action_type': 'resize_instance',
            'service_name': 'EC2-Instance',
            'resource_id': 'i-0123456789abcdef0',
            'region': 'us-east-1',
            'action_parameters': {
                'old_instance_type': 'm5.xlarge',
                'new_instance_type': 'm5.large'
            },
            'estimated_savings': 45.60,
            'risk_assessment': 'Low risk - similar instance family',
            'approved_by': 'john.smith@company.com',
            'approval_timestamp': datetime.utcnow(),  # Use datetime object instead of string
            'status': 'approved'
        }
    }
    
    def mock_get_item(Key=None, **kwargs):
        if Key and 'finding_id' in Key:
            return mock_finding_data
        elif Key and 'action_id' in Key:
            return mock_action_data
        return {'Item': None}
    
    mock_table.put_item.return_value = None
    mock_table.get_item.side_effect = mock_get_item
    mock_table.query.return_value = {'Items': []}
    mock_table.scan.return_value = {'Items': []}
    mock_table.update_item.return_value = None
    mock_dynamodb.Table.return_value = mock_table
    
    # Mock S3
    mock_s3 = Mock()
    mock_s3.get_object.return_value = {'Body': Mock()}
    mock_s3.put_object.return_value = None
    
    # Mock EventBridge
    mock_eventbridge = Mock()
    mock_eventbridge.put_events.return_value = {'Entries': []}
    
    # Mock EC2
    mock_ec2 = Mock()
    mock_ec2.describe_instances.return_value = {
        'Reservations': [{
            'Instances': [{
                'InstanceId': 'i-0123456789abcdef0',
                'State': {'Name': 'running'},
                'InstanceType': 'm5.large'
            }]
        }]
    }
    mock_ec2.stop_instances.return_value = {'StoppingInstances': []}
    mock_ec2.start_instances.return_value = {'StartingInstances': []}
    mock_ec2.modify_instance_attribute.return_value = {}
    mock_ec2.create_tags.return_value = {}
    
    return {
        'dynamodb': mock_dynamodb,
        's3': mock_s3,
        'eventbridge': mock_eventbridge,
        'ec2': mock_ec2
    }

def setup_test_environment():
    """Set up test environment variables."""
    os.environ.update({
        'AWS_REGION': 'us-east-1',
        'COST_FINDINGS_TABLE': 'test-cost-findings',
        'RECOMMENDATIONS_TABLE': 'test-recommendations',
        'OPTIMIZATION_ACTIONS_TABLE': 'test-optimization-actions',
        'KNOWLEDGE_BASE_TABLE': 'test-knowledge-base',
        'AGENT_STATE_TABLE': 'test-agent-state',
        'VECTOR_STORE_BUCKET': 'test-vector-store',
        'VECTOR_STORE_PREFIX': 'embeddings/',
        'EVENT_BUS_NAME': 'test-event-bus',
        'LOG_LEVEL': 'INFO',
        'DRY_RUN_MODE': 'true',
        'REQUIRE_APPROVAL': 'true',
        'COST_SPIKE_THRESHOLD': '1.5',
        'SIGNIFICANT_COST_THRESHOLD': '100.0'
    })

def load_test_event(event_file: str) -> Dict[str, Any]:
    """Load test event from JSON file."""
    with open(f'test-events/{event_file}', 'r') as f:
        return json.load(f)

def test_cost_monitor_agent():
    """Test Cost Monitor Agent."""
    print("\n🔍 Testing Cost Monitor Agent...")
    
    try:
        # Import after setting up environment
        from agents.cost_monitor_agent import lambda_handler
        
        # Load test event
        event = load_test_event('cost-monitor-event.json')
        
        # Mock context
        context = Mock()
        context.aws_request_id = 'test-request-id'
        
        # Run the agent
        result = lambda_handler(event, context)
        
        print(f"✅ Cost Monitor Agent completed successfully")
        print(f"   Status Code: {result['statusCode']}")
        
        if result['statusCode'] == 200:
            body = json.loads(result['body'])
            print(f"   Findings Generated: {body.get('findings_generated', 0)}")
            print(f"   Agent ID: {body.get('agent_id')}")
        else:
            print(f"   Error: {result.get('body')}")
            
        return result['statusCode'] == 200
        
    except Exception as e:
        print(f"❌ Cost Monitor Agent failed: {e}")
        return False

def test_cost_diagnosis_agent():
    """Test Cost Diagnosis Agent."""
    print("\n🔬 Testing Cost Diagnosis Agent...")
    
    try:
        from agents.cost_diagnosis_agent import lambda_handler
        
        # Create test event for diagnosis
        event = {
            'detail': {
                'finding_id': 'finding-spike-20250122-001'
            }
        }
        
        context = Mock()
        context.aws_request_id = 'test-request-id'
        
        result = lambda_handler(event, context)
        
        print(f"✅ Cost Diagnosis Agent completed successfully")
        print(f"   Status Code: {result['statusCode']}")
        
        if result['statusCode'] == 200:
            body = json.loads(result['body'])
            print(f"   Diagnosis ID: {body.get('diagnosis_id')}")
            print(f"   Confidence Score: {body.get('confidence_score')}")
        
        return result['statusCode'] == 200
        
    except Exception as e:
        print(f"❌ Cost Diagnosis Agent failed: {e}")
        return False

def test_knowledge_retrieval_agent():
    """Test Knowledge Retrieval Agent."""
    print("\n📚 Testing Knowledge Retrieval Agent...")
    
    try:
        # Create a simple mock that returns expected results
        class MockRAGPipeline:
            def __init__(self, *args, **kwargs):
                pass
            
            def retrieve_context(self, query, k=5, score_threshold=0.3):
                return [
                    {
                        'text': 'EC2 cost optimization involves rightsizing instances',
                        'score': 0.92,
                        'document_id': 'doc-001',
                        'document_title': 'EC2 Optimization Guide',
                        'chunk_index': 0,
                        'metadata': {'category': 'cost_optimization'}
                    }
                ]
            
            def get_pipeline_stats(self):
                return {
                    'vector_store_stats': {'total_documents': 10},
                    'embedding_model': 'test-model'
                }
        
        # Patch the RAG pipeline import
        import sys
        import types
        
        # Create mock module
        mock_rag_module = types.ModuleType('rag_pipeline')
        mock_rag_module.RAGPipeline = MockRAGPipeline
        sys.modules['shared.rag_pipeline'] = mock_rag_module
        
        from agents.knowledge_retrieval_agent import lambda_handler
        
        event = load_test_event('knowledge-retrieval-event.json')
        context = Mock()
        context.aws_request_id = 'test-request-id'
        
        result = lambda_handler(event, context)
        
        print(f"✅ Knowledge Retrieval Agent completed successfully")
        print(f"   Status Code: {result['statusCode']}")
        
        if result['statusCode'] == 200:
            body = json.loads(result['body'])
            print(f"   Results Count: {body.get('total_results', 0)}")
            print(f"   Query: {body.get('query', 'N/A')}")
        
        return result['statusCode'] == 200
        
    except Exception as e:
        print(f"❌ Knowledge Retrieval Agent failed: {e}")
        return False

def test_optimization_planner_agent():
    """Test Optimization Planner Agent."""
    print("\n📋 Testing Optimization Planner Agent...")
    
    try:
        from agents.optimization_planner_agent import lambda_handler
        
        event = {
            'detail': {
                'finding_id': 'finding-spike-20250122-001'
            }
        }
        
        context = Mock()
        context.aws_request_id = 'test-request-id'
        
        result = lambda_handler(event, context)
        
        print(f"✅ Optimization Planner Agent completed successfully")
        print(f"   Status Code: {result['statusCode']}")
        
        if result['statusCode'] == 200:
            body = json.loads(result['body'])
            print(f"   Plan ID: {body.get('plan_id')}")
            print(f"   Recommendations Count: {body.get('recommendations_count', 0)}")
            print(f"   Total Potential Savings: ${body.get('total_potential_savings', 0):.2f}")
        
        return result['statusCode'] == 200
        
    except Exception as e:
        print(f"❌ Optimization Planner Agent failed: {e}")
        return False

def test_approval_executor_agent():
    """Test Approval Executor Agent."""
    print("\n⚡ Testing Approval Executor Agent...")
    
    try:
        from agents.approval_executor_agent import lambda_handler
        
        event = {
            'detail': {
                'action_id': 'action-resize-20250122-001'
            }
        }
        
        context = Mock()
        context.aws_request_id = 'test-request-id'
        
        result = lambda_handler(event, context)
        
        print(f"✅ Approval Executor Agent completed successfully")
        print(f"   Status Code: {result['statusCode']}")
        
        if result['statusCode'] == 200:
            body = json.loads(result['body'])
            print(f"   Execution ID: {body.get('execution_id')}")
            print(f"   Status: {body.get('status')}")
        
        return result['statusCode'] == 200
        
    except Exception as e:
        print(f"❌ Approval Executor Agent failed: {e}")
        return False

def test_shared_utilities():
    """Test shared utilities."""
    print("\n🔧 Testing Shared Utilities...")
    
    try:
        # Test configuration
        from shared.config import Config
        Config.validate()
        print("✅ Configuration validation passed")
        
        # Test logging setup
        from shared.logging_config import setup_logging
        logger = setup_logging("test_agent")
        logger.info("Test log message")
        print("✅ Logging configuration works")
        
        # Test models
        from shared.models import CostFinding, FindingType, Severity, Priority
        from decimal import Decimal
        
        finding = CostFinding(
            finding_id="test-finding-001",
            finding_type=FindingType.COST_SPIKE,
            service_name="EC2-Instance",
            title="Test cost spike",
            description="Test description",
            current_cost=Decimal("100.50"),
            potential_savings=Decimal("25.00"),
            confidence_score=0.85,
            severity=Severity.HIGH,
            priority=Priority.HIGH,
            agent_id="test_agent",
            agent_reasoning="Test reasoning"
        )
        
        print("✅ Data models work correctly")
        print(f"   Finding ID: {finding.finding_id}")
        print(f"   Finding Type: {finding.finding_type}")
        
        return True
        
    except Exception as e:
        print(f"❌ Shared utilities test failed: {e}")
        return False

def main():
    """Run all tests."""
    print("🚀 Starting Agentic FinOps Platform Tests")
    print("=" * 50)
    
    # Setup test environment
    setup_test_environment()
    
    # Mock AWS clients
    mock_clients = mock_aws_clients()
    
    with patch('shared.aws_clients.aws_clients.get_dynamodb_resource', return_value=mock_clients['dynamodb']), \
         patch('shared.aws_clients.aws_clients.get_s3_client', return_value=mock_clients['s3']), \
         patch('shared.aws_clients.aws_clients.get_eventbridge_client', return_value=mock_clients['eventbridge']), \
         patch('shared.aws_clients.aws_clients.get_ec2_client', return_value=mock_clients['ec2']), \
         patch('shared.aws_clients.aws_clients.get_rds_client', return_value=Mock()), \
         patch('shared.aws_clients.aws_clients.get_lambda_client', return_value=Mock()):
        
        # Run tests
        test_results = []
        
        test_results.append(("Shared Utilities", test_shared_utilities()))
        test_results.append(("Cost Monitor Agent", test_cost_monitor_agent()))
        test_results.append(("Cost Diagnosis Agent", test_cost_diagnosis_agent()))
        test_results.append(("Knowledge Retrieval Agent", test_knowledge_retrieval_agent()))
        test_results.append(("Optimization Planner Agent", test_optimization_planner_agent()))
        test_results.append(("Approval Executor Agent", test_approval_executor_agent()))
        
        # Print summary
        print("\n" + "=" * 50)
        print("📊 Test Results Summary")
        print("=" * 50)
        
        passed = 0
        total = len(test_results)
        
        for test_name, result in test_results:
            status = "✅ PASSED" if result else "❌ FAILED"
            print(f"{test_name:<30} {status}")
            if result:
                passed += 1
        
        print(f"\nOverall: {passed}/{total} tests passed")
        
        if passed == total:
            print("🎉 All tests passed! The Agentic FinOps Platform is working correctly.")
        else:
            print("⚠️  Some tests failed. Check the output above for details.")
        
        return passed == total

if __name__ == "__main__":
    success = main()
    sys.exit(0 if success else 1)
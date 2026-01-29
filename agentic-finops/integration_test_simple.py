#!/usr/bin/env python3
"""
Simple integration test demonstrating the Agentic FinOps workflow.
"""

import json
import os
import sys
from datetime import datetime
from unittest.mock import Mock, patch
from decimal import Decimal

# Add src to path
sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'src'))

def setup_test_environment():
    """Set up test environment variables."""
    os.environ.update({
        'AWS_REGION': 'us-east-1',
        'COST_FINDINGS_TABLE': 'test-cost-findings',
        'RECOMMENDATIONS_TABLE': 'test-recommendations',
        'OPTIMIZATION_ACTIONS_TABLE': 'test-optimization-actions',
        'VECTOR_STORE_BUCKET': 'test-vector-store',
        'EVENT_BUS_NAME': 'test-event-bus',
        'LOG_LEVEL': 'INFO',
        'DRY_RUN_MODE': 'true',
        'COST_SPIKE_THRESHOLD': '1.5',
        'SIGNIFICANT_COST_THRESHOLD': '100.0'
    })

def create_mock_aws_clients():
    """Create mock AWS clients."""
    
    findings_store = {}
    
    def mock_put_item(Item=None, **kwargs):
        if 'finding_id' in Item:
            findings_store[Item['finding_id']] = Item
        return None
    
    def mock_get_item(Key=None, **kwargs):
        if Key and 'finding_id' in Key:
            item = findings_store.get(Key['finding_id'])
            return {'Item': item} if item else {'Item': None}
        return {'Item': None}
    
    mock_dynamodb = Mock()
    mock_table = Mock()
    mock_table.put_item.side_effect = mock_put_item
    mock_table.get_item.side_effect = mock_get_item
    mock_table.update_item.return_value = None
    mock_dynamodb.Table.return_value = mock_table
    
    return {
        'dynamodb': mock_dynamodb,
        's3': Mock(),
        'eventbridge': Mock(),
        'ec2': Mock(),
        'findings_store': findings_store
    }

def test_workflow():
    """Test the workflow."""
    
    print("🚀 Testing Agentic FinOps Workflow")
    print("=" * 50)
    
    setup_test_environment()
    mock_clients = create_mock_aws_clients()
    
    # Mock RAG pipeline
    class MockRAGPipeline:
        def __init__(self, *args, **kwargs): pass
        def retrieve_context(self, query, k=5, score_threshold=0.3):
            return [{'text': 'EC2 optimization guidance', 'score': 0.95}]
        def get_pipeline_stats(self):
            return {'vector_store_stats': {'total_documents': 10}}
    
    import types
    mock_rag_module = types.ModuleType('rag_pipeline')
    mock_rag_module.RAGPipeline = MockRAGPipeline
    sys.modules['shared.rag_pipeline'] = mock_rag_module
    
    with patch('shared.aws_clients.aws_clients.get_dynamodb_resource', return_value=mock_clients['dynamodb']), \
         patch('shared.aws_clients.aws_clients.get_s3_client', return_value=mock_clients['s3']), \
         patch('shared.aws_clients.aws_clients.get_eventbridge_client', return_value=mock_clients['eventbridge']), \
         patch('shared.aws_clients.aws_clients.get_ec2_client', return_value=mock_clients['ec2']), \
         patch('shared.aws_clients.aws_clients.get_rds_client', return_value=Mock()), \
         patch('shared.aws_clients.aws_clients.get_lambda_client', return_value=Mock()):
        
        # Test Cost Monitor Agent
        print("\n📊 Testing Cost Monitor Agent")
        from agents.cost_monitor_agent import lambda_handler as cost_monitor_handler
        
        cost_event = {
            'detail': {
                'cost_data': {
                    'daily_costs': [
                        {'date': '2025-01-20', 'total_cost': 150.0},
                        {'date': '2025-01-21', 'total_cost': 160.0},
                        {'date': '2025-01-22', 'total_cost': 170.0},
                        {'date': '2025-01-23', 'total_cost': 180.0},
                        {'date': '2025-01-24', 'total_cost': 190.0},
                        {'date': '2025-01-25', 'total_cost': 200.0},
                        {'date': '2025-01-26', 'total_cost': 210.0},
                        {'date': '2025-01-27', 'total_cost': 400.0}  # Big spike!
                    ],
                    'service_costs': [
                        {'service': 'EC2-Instance', 'total_cost': 800.0}
                    ],
                    'resource_costs': []
                }
            }
        }
        
        result = cost_monitor_handler(cost_event, Mock())
        body = json.loads(result['body'])
        print(f"✅ Findings detected: {body['findings_generated']}")
        
        if body['findings_generated'] > 0:
            finding_id = list(mock_clients['findings_store'].keys())[0]
            finding = mock_clients['findings_store'][finding_id]
            print(f"🔍 Cost spike found: {finding['title']}")
            
            # Test Cost Diagnosis Agent
            print("\n🔬 Testing Cost Diagnosis Agent")
            from agents.cost_diagnosis_agent import lambda_handler as diagnosis_handler
            
            diagnosis_event = {'detail': {'finding_id': finding_id}}
            result = diagnosis_handler(diagnosis_event, Mock())
            body = json.loads(result['body'])
            print(f"✅ Diagnosis completed with confidence: {body['confidence_score']:.1%}")
            
            # Test Knowledge Retrieval Agent
            print("\n📚 Testing Knowledge Retrieval Agent")
            from agents.knowledge_retrieval_agent import lambda_handler as knowledge_handler
            
            knowledge_event = {
                'operation': 'retrieve',
                'query': 'EC2 cost optimization',
                'context_type': 'cost_optimization'
            }
            result = knowledge_handler(knowledge_event, Mock())
            body = json.loads(result['body'])
            print(f"✅ Knowledge retrieved: {body['total_results']} items")
            
            print(f"\n🎉 Workflow Test COMPLETED!")
            print(f"   ✅ Cost monitoring works")
            print(f"   ✅ Diagnosis works") 
            print(f"   ✅ Knowledge retrieval works")
            print(f"   🛡️  All running in safe DRY_RUN mode")
            
            return True
        else:
            print("❌ No cost spikes detected")
            return False

if __name__ == "__main__":
    success = test_workflow()
    sys.exit(0 if success else 1)
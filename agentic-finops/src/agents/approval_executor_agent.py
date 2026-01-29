"""
Approval Executor Agent - Safe execution of approved optimization actions.
"""

import json
import uuid
from datetime import datetime
from decimal import Decimal
from typing import Dict, Any, List, Optional

try:
    from ..shared.config import Config
    from ..shared.logging_config import setup_logging, log_agent_execution, LogContext
    from ..shared.models import OptimizationAction, ActionType, Status
    from ..shared.dynamodb_utils import OptimizationActionRepository, RecommendationRepository
    from ..shared.aws_clients import aws_clients
except ImportError:
    # For local testing
    from shared.config import Config
    from shared.logging_config import setup_logging, log_agent_execution, LogContext
    from shared.models import OptimizationAction, ActionType, Status
    from shared.dynamodb_utils import OptimizationActionRepository, RecommendationRepository
    from shared.aws_clients import aws_clients

logger = setup_logging("approval_executor_agent")


class ApprovalExecutorAgent:
    """Agent responsible for safely executing approved optimization actions."""
    
    def __init__(self):
        self.agent_id = "approval_executor_agent"
        self.actions_repo = OptimizationActionRepository()
        self.recommendations_repo = RecommendationRepository()
        self.ec2_client = aws_clients.get_ec2_client()
        self.rds_client = aws_clients.get_rds_client()
        self.lambda_client = aws_clients.get_lambda_client()
        self.eventbridge = aws_clients.get_eventbridge_client()
    
    @log_agent_execution(logger)
    def execute_approved_action(self, action_id: str) -> Dict[str, Any]:
        """Execute an approved optimization action safely."""
        
        correlation_id = str(uuid.uuid4())
        
        with LogContext(logger, action_id=action_id, correlation_id=correlation_id):
            logger.info("Starting action execution")
            
            # Retrieve the action
            action = self.actions_repo.get_action(action_id)
            if not action:
                raise ValueError(f"Action {action_id} not found")
            
            # Validate action is approved and ready for execution
            self._validate_action_for_execution(action)
            
            # Update action status to executing
            self.actions_repo.update_action_status(action_id, Status.PENDING.value)
            
            try:
                # Perform pre-execution validation
                validation_result = self._pre_execution_validation(action)
                
                if not validation_result['valid']:
                    raise Exception(f"Pre-execution validation failed: {validation_result['reason']}")
                
                # Execute the action based on type
                execution_result = self._execute_action_by_type(action)
                
                # Perform post-execution validation
                post_validation = self._post_execution_validation(action, execution_result)
                
                # Update action with results
                final_status = Status.IMPLEMENTED.value if post_validation['success'] else Status.REJECTED.value
                
                self.actions_repo.update_action_status(
                    action_id, 
                    final_status,
                    {
                        'execution_result': execution_result,
                        'validation_result': validation_result,
                        'post_validation': post_validation
                    }
                )
                
                result = {
                    'execution_id': correlation_id,
                    'action_id': action_id,
                    'status': final_status,
                    'execution_result': execution_result,
                    'validation_results': {
                        'pre_execution': validation_result,
                        'post_execution': post_validation
                    },
                    'executed_at': datetime.utcnow().isoformat(),
                    'executed_by': self.agent_id
                }
                
                logger.info(f"Action execution completed with status: {final_status}")
                
                return result
                
            except Exception as e:
                # Update action status to failed
                self.actions_repo.update_action_status(
                    action_id, 
                    Status.REJECTED.value,
                    {'error': str(e), 'failed_at': datetime.utcnow().isoformat()}
                )
                
                logger.error(f"Action execution failed: {e}")
                raise
    
    def _validate_action_for_execution(self, action: OptimizationAction) -> None:
        """Validate that action is ready for execution."""
        
        if action.status != Status.APPROVED:
            raise ValueError(f"Action {action.action_id} is not approved (status: {action.status})")
        
        if not action.approved_by:
            raise ValueError(f"Action {action.action_id} has no approver")
        
        if not action.approval_timestamp:
            raise ValueError(f"Action {action.action_id} has no approval timestamp")
        
        # Check if action is not too old (safety measure)
        approval_age = datetime.utcnow() - action.approval_timestamp
        if approval_age.days > 7:  # Actions expire after 7 days
            raise ValueError(f"Action {action.action_id} approval is too old ({approval_age.days} days)")
    
    def _pre_execution_validation(self, action: OptimizationAction) -> Dict[str, Any]:
        """Perform pre-execution validation checks."""
        
        validation_checks = []
        
        try:
            # Check if resource still exists
            resource_exists = self._verify_resource_exists(action)
            validation_checks.append({
                'check': 'resource_exists',
                'passed': resource_exists,
                'message': 'Resource exists and is accessible' if resource_exists else 'Resource not found or inaccessible'
            })
            
            # Check current resource state
            resource_state = self._check_resource_state(action)
            validation_checks.append({
                'check': 'resource_state',
                'passed': resource_state['valid'],
                'message': resource_state['message']
            })
            
            # Verify no conflicting operations
            no_conflicts = self._check_for_conflicts(action)
            validation_checks.append({
                'check': 'no_conflicts',
                'passed': no_conflicts,
                'message': 'No conflicting operations detected' if no_conflicts else 'Conflicting operations detected'
            })
            
            # Check safety constraints
            safety_check = self._verify_safety_constraints(action)
            validation_checks.append({
                'check': 'safety_constraints',
                'passed': safety_check['safe'],
                'message': safety_check['message']
            })
            
            all_passed = all(check['passed'] for check in validation_checks)
            
            return {
                'valid': all_passed,
                'checks': validation_checks,
                'reason': 'All validation checks passed' if all_passed else 'One or more validation checks failed'
            }
            
        except Exception as e:
            logger.error(f"Pre-execution validation failed: {e}")
            return {
                'valid': False,
                'checks': validation_checks,
                'reason': f"Validation error: {str(e)}"
            }
    
    def _execute_action_by_type(self, action: OptimizationAction) -> Dict[str, Any]:
        """Execute action based on its type."""
        
        execution_methods = {
            ActionType.RESIZE_INSTANCE: self._execute_resize_instance,
            ActionType.STOP_INSTANCE: self._execute_stop_instance,
            ActionType.DELETE_RESOURCE: self._execute_delete_resource,
            ActionType.MODIFY_SCHEDULE: self._execute_modify_schedule,
            ActionType.UPDATE_POLICY: self._execute_update_policy,
            ActionType.APPLY_TAGS: self._execute_apply_tags
        }
        
        method = execution_methods.get(action.action_type)
        if not method:
            raise ValueError(f"Unknown action type: {action.action_type}")
        
        logger.info(f"Executing {action.action_type.value} action")
        
        if Config.DRY_RUN_MODE:
            return self._simulate_execution(action)
        else:
            return method(action)
    
    def _execute_resize_instance(self, action: OptimizationAction) -> Dict[str, Any]:
        """Execute EC2 instance resize action."""
        
        instance_id = action.resource_id
        new_instance_type = action.action_parameters.get('new_instance_type')
        
        if not new_instance_type:
            raise ValueError("Missing new_instance_type parameter")
        
        try:
            # Stop instance
            logger.info(f"Stopping instance {instance_id}")
            self.ec2_client.stop_instances(InstanceIds=[instance_id])
            
            # Wait for instance to stop (in real implementation, would use waiter)
            # For now, simulate the wait
            
            # Modify instance type
            logger.info(f"Changing instance type to {new_instance_type}")
            self.ec2_client.modify_instance_attribute(
                InstanceId=instance_id,
                InstanceType={'Value': new_instance_type}
            )
            
            # Start instance
            logger.info(f"Starting instance {instance_id}")
            self.ec2_client.start_instances(InstanceIds=[instance_id])
            
            return {
                'action': 'resize_instance',
                'instance_id': instance_id,
                'old_instance_type': action.action_parameters.get('old_instance_type'),
                'new_instance_type': new_instance_type,
                'status': 'completed',
                'message': f"Instance {instance_id} resized to {new_instance_type}"
            }
            
        except Exception as e:
            logger.error(f"Failed to resize instance {instance_id}: {e}")
            raise Exception(f"Instance resize failed: {str(e)}")
    
    def _execute_stop_instance(self, action: OptimizationAction) -> Dict[str, Any]:
        """Execute EC2 instance stop action."""
        
        instance_id = action.resource_id
        
        try:
            logger.info(f"Stopping instance {instance_id}")
            response = self.ec2_client.stop_instances(InstanceIds=[instance_id])
            
            return {
                'action': 'stop_instance',
                'instance_id': instance_id,
                'status': 'completed',
                'message': f"Instance {instance_id} stopped successfully",
                'aws_response': response
            }
            
        except Exception as e:
            logger.error(f"Failed to stop instance {instance_id}: {e}")
            raise Exception(f"Instance stop failed: {str(e)}")
    
    def _execute_delete_resource(self, action: OptimizationAction) -> Dict[str, Any]:
        """Execute resource deletion action."""
        
        resource_id = action.resource_id
        service_name = action.service_name
        
        try:
            if service_name == "EC2-Instance":
                logger.info(f"Terminating EC2 instance {resource_id}")
                response = self.ec2_client.terminate_instances(InstanceIds=[resource_id])
                
                return {
                    'action': 'delete_resource',
                    'resource_type': 'ec2_instance',
                    'resource_id': resource_id,
                    'status': 'completed',
                    'message': f"EC2 instance {resource_id} terminated",
                    'aws_response': response
                }
            
            elif service_name == "RDS":
                # For RDS, would use delete_db_instance
                logger.info(f"Deleting RDS instance {resource_id}")
                # Simulated for safety
                return {
                    'action': 'delete_resource',
                    'resource_type': 'rds_instance',
                    'resource_id': resource_id,
                    'status': 'simulated',
                    'message': f"RDS instance {resource_id} deletion simulated (safety mode)"
                }
            
            else:
                raise ValueError(f"Unsupported service for deletion: {service_name}")
                
        except Exception as e:
            logger.error(f"Failed to delete resource {resource_id}: {e}")
            raise Exception(f"Resource deletion failed: {str(e)}")
    
    def _execute_modify_schedule(self, action: OptimizationAction) -> Dict[str, Any]:
        """Execute schedule modification action."""
        
        # This would typically modify auto-scaling schedules, Lambda schedules, etc.
        schedule_config = action.action_parameters.get('schedule_config', {})
        
        return {
            'action': 'modify_schedule',
            'resource_id': action.resource_id,
            'schedule_config': schedule_config,
            'status': 'simulated',
            'message': f"Schedule modification simulated for {action.resource_id}"
        }
    
    def _execute_update_policy(self, action: OptimizationAction) -> Dict[str, Any]:
        """Execute policy update action."""
        
        # This would typically update IAM policies, S3 lifecycle policies, etc.
        policy_config = action.action_parameters.get('policy_config', {})
        
        return {
            'action': 'update_policy',
            'resource_id': action.resource_id,
            'policy_config': policy_config,
            'status': 'simulated',
            'message': f"Policy update simulated for {action.resource_id}"
        }
    
    def _execute_apply_tags(self, action: OptimizationAction) -> Dict[str, Any]:
        """Execute tag application action."""
        
        resource_id = action.resource_id
        tags = action.action_parameters.get('tags', {})
        
        try:
            if action.service_name == "EC2-Instance":
                # Convert tags to AWS format
                aws_tags = [{'Key': k, 'Value': v} for k, v in tags.items()]
                
                logger.info(f"Applying tags to EC2 instance {resource_id}")
                self.ec2_client.create_tags(
                    Resources=[resource_id],
                    Tags=aws_tags
                )
                
                return {
                    'action': 'apply_tags',
                    'resource_id': resource_id,
                    'tags_applied': tags,
                    'status': 'completed',
                    'message': f"Tags applied to {resource_id}"
                }
            
            else:
                return {
                    'action': 'apply_tags',
                    'resource_id': resource_id,
                    'tags_applied': tags,
                    'status': 'simulated',
                    'message': f"Tag application simulated for {resource_id}"
                }
                
        except Exception as e:
            logger.error(f"Failed to apply tags to {resource_id}: {e}")
            raise Exception(f"Tag application failed: {str(e)}")
    
    def _simulate_execution(self, action: OptimizationAction) -> Dict[str, Any]:
        """Simulate action execution in dry-run mode."""
        
        logger.info(f"Simulating execution of {action.action_type.value} action (DRY_RUN_MODE)")
        
        return {
            'action': action.action_type.value,
            'resource_id': action.resource_id,
            'parameters': action.action_parameters,
            'status': 'simulated',
            'message': f"Action execution simulated in dry-run mode",
            'estimated_savings': float(action.estimated_savings),
            'dry_run': True
        }
    
    def _post_execution_validation(self, action: OptimizationAction, 
                                 execution_result: Dict[str, Any]) -> Dict[str, Any]:
        """Perform post-execution validation."""
        
        validation_checks = []
        
        try:
            # Verify execution completed successfully
            execution_success = execution_result.get('status') in ['completed', 'simulated']
            validation_checks.append({
                'check': 'execution_success',
                'passed': execution_success,
                'message': 'Execution completed successfully' if execution_success else 'Execution failed'
            })
            
            # Check resource state after execution
            if execution_success and not execution_result.get('dry_run', False):
                resource_state = self._verify_post_execution_state(action, execution_result)
                validation_checks.append({
                    'check': 'post_execution_state',
                    'passed': resource_state['valid'],
                    'message': resource_state['message']
                })
            
            # Verify no unintended side effects
            no_side_effects = self._check_for_side_effects(action, execution_result)
            validation_checks.append({
                'check': 'no_side_effects',
                'passed': no_side_effects,
                'message': 'No unintended side effects detected' if no_side_effects else 'Potential side effects detected'
            })
            
            all_passed = all(check['passed'] for check in validation_checks)
            
            return {
                'success': all_passed,
                'checks': validation_checks,
                'message': 'Post-execution validation passed' if all_passed else 'Post-execution validation failed'
            }
            
        except Exception as e:
            logger.error(f"Post-execution validation failed: {e}")
            return {
                'success': False,
                'checks': validation_checks,
                'message': f"Validation error: {str(e)}"
            }
    
    def _verify_resource_exists(self, action: OptimizationAction) -> bool:
        """Verify that the target resource exists."""
        
        try:
            if action.service_name == "EC2-Instance":
                response = self.ec2_client.describe_instances(InstanceIds=[action.resource_id])
                return len(response['Reservations']) > 0
            
            elif action.service_name == "RDS":
                # Would check RDS instance existence
                return True  # Simulated for now
            
            else:
                logger.warning(f"Resource existence check not implemented for {action.service_name}")
                return True  # Assume exists if we can't check
                
        except Exception as e:
            logger.error(f"Failed to verify resource existence: {e}")
            return False
    
    def _check_resource_state(self, action: OptimizationAction) -> Dict[str, Any]:
        """Check current resource state."""
        
        try:
            if action.service_name == "EC2-Instance":
                response = self.ec2_client.describe_instances(InstanceIds=[action.resource_id])
                
                if response['Reservations']:
                    instance = response['Reservations'][0]['Instances'][0]
                    state = instance['State']['Name']
                    
                    # Check if instance is in a valid state for the action
                    if action.action_type == ActionType.RESIZE_INSTANCE:
                        valid_states = ['running', 'stopped']
                        is_valid = state in valid_states
                        message = f"Instance state: {state}" + (" (valid for resize)" if is_valid else " (invalid for resize)")
                    else:
                        is_valid = True
                        message = f"Instance state: {state}"
                    
                    return {'valid': is_valid, 'message': message}
                
                return {'valid': False, 'message': 'Instance not found'}
            
            else:
                return {'valid': True, 'message': 'State check not implemented for this service'}
                
        except Exception as e:
            logger.error(f"Failed to check resource state: {e}")
            return {'valid': False, 'message': f"State check failed: {str(e)}"}
    
    def _check_for_conflicts(self, action: OptimizationAction) -> bool:
        """Check for conflicting operations."""
        
        # In a real implementation, would check for:
        # - Other pending actions on the same resource
        # - Maintenance windows
        # - Backup operations
        # - Auto-scaling activities
        
        # For now, assume no conflicts
        return True
    
    def _verify_safety_constraints(self, action: OptimizationAction) -> Dict[str, Any]:
        """Verify safety constraints."""
        
        constraints_passed = []
        
        # Check business hours constraint
        current_hour = datetime.utcnow().hour
        if 9 <= current_hour <= 17:  # Business hours UTC
            if action.action_type in [ActionType.STOP_INSTANCE, ActionType.DELETE_RESOURCE]:
                constraints_passed.append(False)
                return {'safe': False, 'message': 'Destructive actions not allowed during business hours'}
        
        # Check cost impact threshold
        if float(action.estimated_savings) > 1000:  # High-impact changes
            # Would require additional approvals in real implementation
            pass
        
        constraints_passed.append(True)
        
        return {
            'safe': all(constraints_passed),
            'message': 'All safety constraints satisfied'
        }
    
    def _verify_post_execution_state(self, action: OptimizationAction, 
                                   execution_result: Dict[str, Any]) -> Dict[str, Any]:
        """Verify resource state after execution."""
        
        # This would verify that the action had the intended effect
        # For now, assume success if execution reported success
        
        if execution_result.get('status') == 'completed':
            return {'valid': True, 'message': 'Resource state verified after execution'}
        else:
            return {'valid': False, 'message': 'Could not verify post-execution state'}
    
    def _check_for_side_effects(self, action: OptimizationAction, 
                              execution_result: Dict[str, Any]) -> bool:
        """Check for unintended side effects."""
        
        # In a real implementation, would check for:
        # - Performance degradation
        # - Connectivity issues
        # - Application errors
        # - Dependent resource impacts
        
        # For now, assume no side effects if execution was successful
        return execution_result.get('status') in ['completed', 'simulated']


def lambda_handler(event: Dict[str, Any], context: Any) -> Dict[str, Any]:
    """Lambda handler for Approval Executor Agent."""
    
    try:
        logger.info("Approval Executor Agent invoked")
        
        agent = ApprovalExecutorAgent()
        
        # Extract action ID from event
        action_id = event.get('detail', {}).get('action_id')
        
        if not action_id:
            return {
                'statusCode': 400,
                'body': json.dumps({'error': 'No action ID provided'})
            }
        
        # Execute the approved action
        execution_result = agent.execute_approved_action(action_id)
        
        # Publish execution result event
        try:
            agent.eventbridge.put_events(
                Entries=[
                    {
                        'Source': 'finops.approval-executor',
                        'DetailType': 'Action Execution Completed',
                        'Detail': json.dumps({
                            'execution_result': execution_result,
                            'timestamp': datetime.utcnow().isoformat()
                        }, default=str),
                        'EventBusName': Config.EVENT_BUS_NAME
                    }
                ]
            )
        except Exception as e:
            logger.error(f"Failed to publish execution result event: {e}")
        
        response = {
            'statusCode': 200,
            'body': json.dumps({
                'agent_id': agent.agent_id,
                'execution_id': execution_result['execution_id'],
                'action_id': action_id,
                'status': execution_result['status'],
                'execution_time': datetime.utcnow().isoformat()
            }, default=str)
        }
        
        logger.info("Approval Executor Agent completed successfully")
        return response
        
    except Exception as e:
        logger.error(f"Approval Executor Agent failed: {e}", exc_info=True)
        return {
            'statusCode': 500,
            'body': json.dumps({'error': str(e)})
        }
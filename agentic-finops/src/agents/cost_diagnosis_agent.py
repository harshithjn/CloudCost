"""
Cost Diagnosis Agent - Root cause analysis of cost incidents and anomalies.
"""

import json
import uuid
from datetime import datetime, timedelta
from decimal import Decimal
from typing import Dict, Any, List, Optional, Tuple

try:
    from ..shared.config import Config
    from ..shared.logging_config import setup_logging, log_agent_execution, LogContext
    from ..shared.models import CostFinding, FindingType, Severity, Priority
    from ..shared.dynamodb_utils import CostFindingRepository
    from ..shared.aws_clients import aws_clients
except ImportError:
    # For local testing
    from shared.config import Config
    from shared.logging_config import setup_logging, log_agent_execution, LogContext
    from shared.models import CostFinding, FindingType, Severity, Priority
    from shared.dynamodb_utils import CostFindingRepository
    from shared.aws_clients import aws_clients

logger = setup_logging("cost_diagnosis_agent")


class CostDiagnosisAgent:
    """Agent responsible for diagnosing root causes of cost incidents."""
    
    def __init__(self):
        self.agent_id = "cost_diagnosis_agent"
        self.findings_repo = CostFindingRepository()
        self.ec2_client = aws_clients.get_ec2_client()
        self.rds_client = aws_clients.get_rds_client()
        self.eventbridge = aws_clients.get_eventbridge_client()
    
    @log_agent_execution(logger)
    def diagnose_cost_finding(self, finding_id: str) -> Dict[str, Any]:
        """Perform root cause analysis on a cost finding."""
        
        with LogContext(logger, finding_id=finding_id):
            logger.info("Starting cost diagnosis")
            
            # Retrieve the finding
            finding = self.findings_repo.get_finding(finding_id)
            if not finding:
                raise ValueError(f"Finding {finding_id} not found")
            
            # Perform diagnosis based on finding type
            diagnosis_result = self._perform_diagnosis(finding)
            
            # Update finding with diagnosis results
            self._update_finding_with_diagnosis(finding, diagnosis_result)
            
            logger.info("Cost diagnosis completed", extra={'root_causes': len(diagnosis_result.get('root_causes', []))})
            
            return diagnosis_result
    
    def _perform_diagnosis(self, finding: CostFinding) -> Dict[str, Any]:
        """Perform diagnosis based on finding type."""
        
        diagnosis_methods = {
            FindingType.COST_SPIKE: self._diagnose_cost_spike,
            FindingType.UNDERUTILIZED: self._diagnose_underutilization,
            FindingType.OVERSIZED: self._diagnose_oversizing,
            FindingType.IDLE_RESOURCE: self._diagnose_idle_resource,
            FindingType.OPTIMIZATION: self._diagnose_optimization_opportunity
        }
        
        method = diagnosis_methods.get(finding.finding_type, self._diagnose_generic)
        return method(finding)
    
    def _diagnose_cost_spike(self, finding: CostFinding) -> Dict[str, Any]:
        """Diagnose cost spike incidents."""
        
        root_causes = []
        recommendations = []
        evidence = []
        
        service_name = finding.service_name
        
        # Analyze potential causes based on service type
        if service_name == "EC2-Instance":
            causes, recs, evid = self._analyze_ec2_spike(finding)
            root_causes.extend(causes)
            recommendations.extend(recs)
            evidence.extend(evid)
        
        elif service_name == "RDS":
            causes, recs, evid = self._analyze_rds_spike(finding)
            root_causes.extend(causes)
            recommendations.extend(recs)
            evidence.extend(evid)
        
        elif service_name == "Lambda":
            causes, recs, evid = self._analyze_lambda_spike(finding)
            root_causes.extend(causes)
            recommendations.extend(recs)
            evidence.extend(evid)
        
        else:
            # Generic analysis
            root_causes.append("Increased usage or new resource deployment")
            recommendations.append("Review recent infrastructure changes")
            evidence.append(f"Service: {service_name} showed cost increase")
        
        # Add timeline analysis
        timeline = self._analyze_cost_timeline(finding)
        
        return {
            'diagnosis_id': str(uuid.uuid4()),
            'finding_id': finding.finding_id,
            'diagnosis_type': 'cost_spike_analysis',
            'root_causes': root_causes,
            'recommendations': recommendations,
            'evidence': evidence,
            'timeline': timeline,
            'confidence_score': self._calculate_diagnosis_confidence(root_causes, evidence),
            'next_actions': self._generate_next_actions(finding, root_causes),
            'diagnosed_at': datetime.utcnow().isoformat(),
            'diagnosed_by': self.agent_id
        }
    
    def _analyze_ec2_spike(self, finding: CostFinding) -> Tuple[List[str], List[str], List[str]]:
        """Analyze EC2-specific cost spikes."""
        
        root_causes = []
        recommendations = []
        evidence = []
        
        # Simulate EC2 analysis (in real implementation, would query CloudWatch, EC2 APIs)
        if finding.resource_id:
            # Analyze specific instance
            root_causes.extend([
                "Instance type change or scaling event",
                "Increased data transfer or storage usage",
                "New instances launched without termination of old ones"
            ])
            
            recommendations.extend([
                "Review instance rightsizing opportunities",
                "Implement auto-scaling policies",
                "Review data transfer patterns",
                "Audit instance lifecycle management"
            ])
            
            evidence.extend([
                f"EC2 instance {finding.resource_id} cost increased",
                "Instance metrics analysis required",
                "Review CloudWatch metrics for utilization patterns"
            ])
        else:
            # Service-level analysis
            root_causes.extend([
                "New EC2 instances launched",
                "Instance type upgrades",
                "Increased data transfer costs"
            ])
            
            recommendations.extend([
                "Implement cost allocation tags",
                "Review EC2 instance inventory",
                "Set up billing alerts for EC2 service"
            ])
        
        return root_causes, recommendations, evidence
    
    def _analyze_rds_spike(self, finding: CostFinding) -> Tuple[List[str], List[str], List[str]]:
        """Analyze RDS-specific cost spikes."""
        
        root_causes = [
            "Database instance scaling or type change",
            "Increased storage usage or IOPS",
            "Multi-AZ deployment activation",
            "Backup retention policy changes"
        ]
        
        recommendations = [
            "Review RDS instance rightsizing",
            "Optimize database queries and indexing",
            "Review backup and snapshot policies",
            "Consider Reserved Instance pricing"
        ]
        
        evidence = [
            f"RDS service cost increased by ${finding.potential_savings}",
            "Database performance metrics analysis needed",
            "Review RDS configuration changes"
        ]
        
        return root_causes, recommendations, evidence
    
    def _analyze_lambda_spike(self, finding: CostFinding) -> Tuple[List[str], List[str], List[str]]:
        """Analyze Lambda-specific cost spikes."""
        
        root_causes = [
            "Increased function invocations",
            "Memory allocation increases",
            "Longer execution duration",
            "New Lambda functions deployed"
        ]
        
        recommendations = [
            "Optimize function memory allocation",
            "Review function execution patterns",
            "Implement function-level cost monitoring",
            "Consider provisioned concurrency optimization"
        ]
        
        evidence = [
            f"Lambda service cost increased",
            "Function invocation metrics analysis required",
            "Review CloudWatch Logs for execution patterns"
        ]
        
        return root_causes, recommendations, evidence
    
    def _diagnose_underutilization(self, finding: CostFinding) -> Dict[str, Any]:
        """Diagnose underutilization issues."""
        
        root_causes = [
            "Resource provisioned larger than needed",
            "Workload patterns changed",
            "Development/testing resources left running",
            "Seasonal usage patterns"
        ]
        
        recommendations = [
            "Rightsize resource to match actual usage",
            "Implement auto-scaling policies",
            "Set up automated shutdown for dev/test resources",
            "Review resource utilization metrics"
        ]
        
        evidence = [
            f"Resource {finding.resource_id or 'unknown'} showing low utilization",
            f"Current cost: ${finding.current_cost}",
            "CloudWatch metrics indicate underutilization"
        ]
        
        return {
            'diagnosis_id': str(uuid.uuid4()),
            'finding_id': finding.finding_id,
            'diagnosis_type': 'underutilization_analysis',
            'root_causes': root_causes,
            'recommendations': recommendations,
            'evidence': evidence,
            'confidence_score': 0.8,
            'next_actions': [
                "Collect detailed utilization metrics",
                "Analyze usage patterns over time",
                "Calculate rightsizing recommendations"
            ],
            'diagnosed_at': datetime.utcnow().isoformat(),
            'diagnosed_by': self.agent_id
        }
    
    def _diagnose_oversizing(self, finding: CostFinding) -> Dict[str, Any]:
        """Diagnose oversizing issues."""
        
        return {
            'diagnosis_id': str(uuid.uuid4()),
            'finding_id': finding.finding_id,
            'diagnosis_type': 'oversizing_analysis',
            'root_causes': [
                "Resource provisioned with excess capacity",
                "Initial sizing estimates were too high",
                "Workload requirements decreased over time"
            ],
            'recommendations': [
                "Downsize resource to optimal capacity",
                "Implement gradual scaling approach",
                "Review capacity planning processes"
            ],
            'evidence': [
                f"Resource consistently over-provisioned",
                f"Potential savings: ${finding.potential_savings}"
            ],
            'confidence_score': 0.75,
            'diagnosed_at': datetime.utcnow().isoformat(),
            'diagnosed_by': self.agent_id
        }
    
    def _diagnose_idle_resource(self, finding: CostFinding) -> Dict[str, Any]:
        """Diagnose idle resource issues."""
        
        return {
            'diagnosis_id': str(uuid.uuid4()),
            'finding_id': finding.finding_id,
            'diagnosis_type': 'idle_resource_analysis',
            'root_causes': [
                "Resource no longer needed for current workloads",
                "Forgotten development or testing resource",
                "Process or application decommissioned"
            ],
            'recommendations': [
                "Terminate or delete unused resource",
                "Implement resource tagging for lifecycle management",
                "Set up automated cleanup policies"
            ],
            'evidence': [
                f"Resource {finding.resource_id or 'unknown'} shows no activity",
                "Zero or minimal usage metrics"
            ],
            'confidence_score': 0.9,
            'diagnosed_at': datetime.utcnow().isoformat(),
            'diagnosed_by': self.agent_id
        }
    
    def _diagnose_optimization_opportunity(self, finding: CostFinding) -> Dict[str, Any]:
        """Diagnose general optimization opportunities."""
        
        return {
            'diagnosis_id': str(uuid.uuid4()),
            'finding_id': finding.finding_id,
            'diagnosis_type': 'optimization_analysis',
            'root_causes': [
                "Suboptimal resource configuration",
                "Pricing model not optimized",
                "Lack of cost optimization policies"
            ],
            'recommendations': [
                "Review and optimize resource configurations",
                "Consider Reserved Instance or Savings Plans",
                "Implement cost optimization best practices"
            ],
            'evidence': [
                f"Service {finding.service_name} has optimization potential",
                f"Estimated savings: ${finding.potential_savings}"
            ],
            'confidence_score': 0.7,
            'diagnosed_at': datetime.utcnow().isoformat(),
            'diagnosed_by': self.agent_id
        }
    
    def _diagnose_generic(self, finding: CostFinding) -> Dict[str, Any]:
        """Generic diagnosis for unknown finding types."""
        
        return {
            'diagnosis_id': str(uuid.uuid4()),
            'finding_id': finding.finding_id,
            'diagnosis_type': 'generic_analysis',
            'root_causes': ["Requires manual investigation"],
            'recommendations': ["Conduct detailed cost analysis"],
            'evidence': [f"Finding type {finding.finding_type} requires specialized analysis"],
            'confidence_score': 0.5,
            'diagnosed_at': datetime.utcnow().isoformat(),
            'diagnosed_by': self.agent_id
        }
    
    def _analyze_cost_timeline(self, finding: CostFinding) -> List[Dict[str, Any]]:
        """Analyze cost timeline around the finding."""
        
        # Simulate timeline analysis (in real implementation, would query historical data)
        timeline = [
            {
                'timestamp': (datetime.utcnow() - timedelta(days=7)).isoformat(),
                'event': 'Baseline period',
                'cost_impact': 0,
                'description': 'Normal cost levels observed'
            },
            {
                'timestamp': (datetime.utcnow() - timedelta(days=1)).isoformat(),
                'event': 'Cost increase detected',
                'cost_impact': float(finding.potential_savings),
                'description': f'Cost spike detected in {finding.service_name}'
            },
            {
                'timestamp': datetime.utcnow().isoformat(),
                'event': 'Diagnosis initiated',
                'cost_impact': 0,
                'description': 'Root cause analysis started'
            }
        ]
        
        return timeline
    
    def _calculate_diagnosis_confidence(self, root_causes: List[str], evidence: List[str]) -> float:
        """Calculate confidence score for diagnosis."""
        
        # Simple heuristic based on amount of evidence and specificity
        base_confidence = 0.5
        
        # More evidence increases confidence
        evidence_bonus = min(0.3, len(evidence) * 0.1)
        
        # More specific root causes increase confidence
        specificity_bonus = min(0.2, len(root_causes) * 0.05)
        
        return min(1.0, base_confidence + evidence_bonus + specificity_bonus)
    
    def _generate_next_actions(self, finding: CostFinding, root_causes: List[str]) -> List[str]:
        """Generate next actions based on diagnosis."""
        
        actions = [
            "Review diagnosis findings with stakeholders",
            "Validate root cause hypotheses with additional data",
            "Develop remediation plan"
        ]
        
        # Add specific actions based on finding type
        if finding.finding_type == FindingType.COST_SPIKE:
            actions.append("Implement immediate cost controls if spike continues")
        
        if finding.severity in [Severity.CRITICAL, Severity.HIGH]:
            actions.insert(0, "Escalate to cost management team immediately")
        
        return actions
    
    def _update_finding_with_diagnosis(self, finding: CostFinding, diagnosis: Dict[str, Any]) -> None:
        """Update the finding with diagnosis results."""
        
        try:
            # In a real implementation, would update the finding record with diagnosis
            # For now, just log the diagnosis
            logger.info(
                "Diagnosis completed for finding",
                extra={
                    'finding_id': finding.finding_id,
                    'diagnosis_confidence': diagnosis.get('confidence_score'),
                    'root_causes_count': len(diagnosis.get('root_causes', []))
                }
            )
            
        except Exception as e:
            logger.error(f"Failed to update finding with diagnosis: {e}")


def lambda_handler(event: Dict[str, Any], context: Any) -> Dict[str, Any]:
    """Lambda handler for Cost Diagnosis Agent."""
    
    try:
        logger.info("Cost Diagnosis Agent invoked")
        
        agent = CostDiagnosisAgent()
        
        # Extract finding ID from event
        finding_id = event.get('detail', {}).get('finding_id')
        
        if not finding_id:
            logger.warning("No finding ID provided in event")
            return {
                'statusCode': 400,
                'body': json.dumps({'error': 'No finding ID provided'})
            }
        
        # Perform diagnosis
        diagnosis_result = agent.diagnose_cost_finding(finding_id)
        
        # Publish diagnosis event
        try:
            agent.eventbridge.put_events(
                Entries=[
                    {
                        'Source': 'finops.cost-diagnosis',
                        'DetailType': 'Cost Diagnosis Completed',
                        'Detail': json.dumps({
                            'diagnosis_result': diagnosis_result,
                            'timestamp': datetime.utcnow().isoformat()
                        }, default=str),
                        'EventBusName': Config.EVENT_BUS_NAME
                    }
                ]
            )
        except Exception as e:
            logger.error(f"Failed to publish diagnosis event: {e}")
        
        response = {
            'statusCode': 200,
            'body': json.dumps({
                'agent_id': agent.agent_id,
                'diagnosis_id': diagnosis_result.get('diagnosis_id'),
                'finding_id': finding_id,
                'confidence_score': diagnosis_result.get('confidence_score'),
                'execution_time': datetime.utcnow().isoformat()
            })
        }
        
        logger.info("Cost Diagnosis Agent completed successfully")
        return response
        
    except Exception as e:
        logger.error(f"Cost Diagnosis Agent failed: {e}", exc_info=True)
        return {
            'statusCode': 500,
            'body': json.dumps({'error': str(e)})
        }
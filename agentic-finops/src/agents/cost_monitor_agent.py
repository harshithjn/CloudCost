"""
Cost Monitor Agent - Real-time cost anomaly detection and monitoring.
"""

import json
import uuid
from datetime import datetime, timedelta
from decimal import Decimal
from typing import Dict, Any, List, Optional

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

logger = setup_logging("cost_monitor_agent")


class CostMonitorAgent:
    """Agent responsible for monitoring cost patterns and detecting anomalies."""
    
    def __init__(self):
        self.agent_id = "cost_monitor_agent"
        self.findings_repo = CostFindingRepository()
        self.eventbridge = aws_clients.get_eventbridge_client()
    
    @log_agent_execution(logger)
    def analyze_cost_data(self, cost_data: Dict[str, Any]) -> List[CostFinding]:
        """Analyze cost data for anomalies and patterns."""
        findings = []
        
        with LogContext(logger, correlation_id=str(uuid.uuid4())):
            logger.info("Starting cost data analysis", extra={'data_points': len(cost_data.get('daily_costs', []))})
            
            # Analyze daily cost spikes
            spike_findings = self._detect_cost_spikes(cost_data.get('daily_costs', []))
            findings.extend(spike_findings)
            
            # Analyze service cost patterns
            service_findings = self._analyze_service_patterns(cost_data.get('service_costs', []))
            findings.extend(service_findings)
            
            # Analyze resource utilization
            resource_findings = self._analyze_resource_utilization(cost_data.get('resource_costs', []))
            findings.extend(resource_findings)
            
            logger.info(f"Analysis complete. Generated {len(findings)} findings")
            
        return findings
    
    def _detect_cost_spikes(self, daily_costs: List[Dict[str, Any]]) -> List[CostFinding]:
        """Detect cost spikes in daily cost data."""
        findings = []
        
        if len(daily_costs) < 7:  # Need at least a week of data
            return findings
        
        # Sort by date
        sorted_costs = sorted(daily_costs, key=lambda x: x['date'])
        
        for i in range(7, len(sorted_costs)):  # Start from day 7
            current_cost = float(sorted_costs[i]['total_cost'])
            
            # Calculate baseline from previous 7 days
            baseline_costs = [float(sorted_costs[j]['total_cost']) for j in range(i-7, i)]
            baseline_avg = sum(baseline_costs) / len(baseline_costs)
            
            if baseline_avg > 0:
                spike_ratio = current_cost / baseline_avg
                
                if spike_ratio >= Config.COST_SPIKE_THRESHOLD and current_cost >= Config.SIGNIFICANT_COST_THRESHOLD:
                    severity = self._calculate_spike_severity(spike_ratio, current_cost)
                    
                    finding = CostFinding(
                        finding_id=str(uuid.uuid4()),
                        finding_type=FindingType.COST_SPIKE,
                        service_name="aggregate",
                        title=f"Cost spike detected: {spike_ratio:.1f}x increase",
                        description=f"Daily cost increased from ${baseline_avg:.2f} to ${current_cost:.2f} ({spike_ratio:.1f}x increase)",
                        current_cost=Decimal(str(current_cost)),
                        potential_savings=Decimal(str(current_cost - baseline_avg)),
                        confidence_score=min(0.9, spike_ratio / 3.0),  # Higher confidence for bigger spikes
                        severity=severity,
                        priority=Priority.HIGH if severity in [Severity.CRITICAL, Severity.HIGH] else Priority.MEDIUM,
                        evidence=[
                            f"Current cost: ${current_cost:.2f}",
                            f"7-day baseline: ${baseline_avg:.2f}",
                            f"Spike ratio: {spike_ratio:.2f}x",
                            f"Date: {sorted_costs[i]['date']}"
                        ],
                        agent_id=self.agent_id,
                        agent_reasoning=f"Detected {spike_ratio:.1f}x cost increase above baseline threshold of {Config.COST_SPIKE_THRESHOLD}x"
                    )
                    
                    findings.append(finding)
        
        return findings
    
    def _analyze_service_patterns(self, service_costs: List[Dict[str, Any]]) -> List[CostFinding]:
        """Analyze service-level cost patterns."""
        findings = []
        
        for service_data in service_costs:
            service_name = service_data.get('service')
            total_cost = float(service_data.get('total_cost', 0))
            
            # Check for high-cost services that might need optimization
            if total_cost >= Config.SIGNIFICANT_COST_THRESHOLD * 5:  # $500+ threshold
                
                # Simulate pattern analysis (in real implementation, this would analyze historical data)
                optimization_potential = self._estimate_optimization_potential(service_name, total_cost)
                
                if optimization_potential > 0:
                    finding = CostFinding(
                        finding_id=str(uuid.uuid4()),
                        finding_type=FindingType.OPTIMIZATION,
                        service_name=service_name,
                        title=f"High-cost service optimization opportunity",
                        description=f"Service {service_name} has high costs (${total_cost:.2f}) with potential optimization opportunities",
                        current_cost=Decimal(str(total_cost)),
                        potential_savings=Decimal(str(optimization_potential)),
                        confidence_score=0.7,
                        severity=Severity.MEDIUM,
                        priority=Priority.MEDIUM,
                        evidence=[
                            f"Service cost: ${total_cost:.2f}",
                            f"Estimated optimization potential: ${optimization_potential:.2f}",
                            f"Service type: {service_name}"
                        ],
                        agent_id=self.agent_id,
                        agent_reasoning=f"High-cost service {service_name} identified for optimization review"
                    )
                    
                    findings.append(finding)
        
        return findings
    
    def _analyze_resource_utilization(self, resource_costs: List[Dict[str, Any]]) -> List[CostFinding]:
        """Analyze individual resource utilization patterns."""
        findings = []
        
        # Group resources by service
        service_resources = {}
        for resource in resource_costs:
            service = resource.get('service')
            if service not in service_resources:
                service_resources[service] = []
            service_resources[service].append(resource)
        
        # Analyze each service's resources
        for service_name, resources in service_resources.items():
            # Look for potentially idle or underutilized resources
            for resource in resources:
                resource_cost = float(resource.get('cost', 0))
                resource_id = resource.get('resource_id', 'unknown')
                
                # Simple heuristic: consistent low usage might indicate underutilization
                if resource_cost > 10 and self._is_potentially_underutilized(resource):
                    finding = CostFinding(
                        finding_id=str(uuid.uuid4()),
                        finding_type=FindingType.UNDERUTILIZED,
                        service_name=service_name,
                        resource_id=resource_id,
                        title=f"Potentially underutilized resource",
                        description=f"Resource {resource_id} in {service_name} may be underutilized",
                        current_cost=Decimal(str(resource_cost)),
                        potential_savings=Decimal(str(resource_cost * 0.3)),  # Estimate 30% savings
                        confidence_score=0.6,
                        severity=Severity.LOW,
                        priority=Priority.LOW,
                        evidence=[
                            f"Resource ID: {resource_id}",
                            f"Current cost: ${resource_cost:.2f}",
                            f"Usage pattern indicates potential underutilization"
                        ],
                        agent_id=self.agent_id,
                        agent_reasoning="Resource shows patterns consistent with underutilization"
                    )
                    
                    findings.append(finding)
        
        return findings
    
    def _calculate_spike_severity(self, spike_ratio: float, cost: float) -> Severity:
        """Calculate severity based on spike ratio and absolute cost."""
        if spike_ratio >= 3.0 or cost >= 1000:
            return Severity.CRITICAL
        elif spike_ratio >= 2.0 or cost >= 500:
            return Severity.HIGH
        elif spike_ratio >= 1.5 or cost >= 200:
            return Severity.MEDIUM
        else:
            return Severity.LOW
    
    def _estimate_optimization_potential(self, service_name: str, cost: float) -> float:
        """Estimate optimization potential for a service (simplified heuristic)."""
        # Service-specific optimization estimates
        optimization_rates = {
            'EC2-Instance': 0.25,  # 25% potential savings through rightsizing
            'RDS': 0.20,           # 20% through instance optimization
            'S3': 0.15,            # 15% through lifecycle policies
            'Lambda': 0.10,        # 10% through memory optimization
        }
        
        rate = optimization_rates.get(service_name, 0.15)  # Default 15%
        return cost * rate
    
    def _is_potentially_underutilized(self, resource: Dict[str, Any]) -> bool:
        """Determine if a resource is potentially underutilized (simplified heuristic)."""
        # In a real implementation, this would analyze CloudWatch metrics
        # For now, use simple heuristics based on cost patterns
        
        usage_amount = float(resource.get('usage_amount', 0))
        cost = float(resource.get('cost', 0))
        
        # If cost is high but usage is low, might be underutilized
        if cost > 50 and usage_amount < 10:
            return True
        
        return False
    
    def _publish_findings_event(self, findings: List[CostFinding]) -> None:
        """Publish findings to EventBridge for other agents."""
        if not findings:
            return
        
        try:
            event_detail = {
                'agent_id': self.agent_id,
                'findings_count': len(findings),
                'findings': [finding.dict() for finding in findings],
                'timestamp': datetime.utcnow().isoformat()
            }
            
            self.eventbridge.put_events(
                Entries=[
                    {
                        'Source': 'finops.cost-monitor',
                        'DetailType': 'Cost Findings Generated',
                        'Detail': json.dumps(event_detail, default=str),
                        'EventBusName': Config.EVENT_BUS_NAME
                    }
                ]
            )
            
            logger.info(f"Published findings event with {len(findings)} findings")
            
        except Exception as e:
            logger.error(f"Failed to publish findings event: {e}")


def lambda_handler(event: Dict[str, Any], context: Any) -> Dict[str, Any]:
    """Lambda handler for Cost Monitor Agent."""
    
    try:
        logger.info("Cost Monitor Agent invoked", extra={'event_type': event.get('source', 'unknown')})
        
        agent = CostMonitorAgent()
        
        # Extract cost data from event
        cost_data = event.get('detail', {}).get('cost_data', {})
        
        if not cost_data:
            logger.warning("No cost data provided in event")
            return {
                'statusCode': 400,
                'body': json.dumps({'error': 'No cost data provided'})
            }
        
        # Analyze cost data
        findings = agent.analyze_cost_data(cost_data)
        
        # Store findings in DynamoDB
        stored_count = 0
        for finding in findings:
            try:
                agent.findings_repo.create_finding(finding)
                stored_count += 1
            except Exception as e:
                logger.error(f"Failed to store finding {finding.finding_id}: {e}")
        
        # Publish findings event
        if findings:
            agent._publish_findings_event(findings)
        
        response = {
            'statusCode': 200,
            'body': json.dumps({
                'agent_id': agent.agent_id,
                'findings_generated': len(findings),
                'findings_stored': stored_count,
                'execution_time': datetime.utcnow().isoformat()
            })
        }
        
        logger.info(f"Cost Monitor Agent completed successfully. Generated {len(findings)} findings")
        return response
        
    except Exception as e:
        logger.error(f"Cost Monitor Agent failed: {e}", exc_info=True)
        return {
            'statusCode': 500,
            'body': json.dumps({'error': str(e)})
        }
"""
Optimization Planner Agent - AI-powered cost optimization planning and recommendations.
"""

import json
import uuid
from datetime import datetime, timedelta
from decimal import Decimal
from typing import Dict, Any, List, Optional

try:
    from ..shared.config import Config
    from ..shared.logging_config import setup_logging, log_agent_execution, LogContext
    from ..shared.models import (
        CostFinding, Recommendation, RecommendationType, Priority, 
        RiskLevel, ImplementationStep, Status
    )
    from ..shared.dynamodb_utils import CostFindingRepository, RecommendationRepository
    from ..shared.aws_clients import aws_clients
except ImportError:
    # For local testing
    from shared.config import Config
    from shared.logging_config import setup_logging, log_agent_execution, LogContext
    from shared.models import (
        CostFinding, Recommendation, RecommendationType, Priority, 
        RiskLevel, ImplementationStep, Status
    )
    from shared.dynamodb_utils import CostFindingRepository, RecommendationRepository
    from shared.aws_clients import aws_clients

logger = setup_logging("optimization_planner_agent")


class OptimizationPlannerAgent:
    """Agent responsible for creating detailed optimization plans and recommendations."""
    
    def __init__(self):
        self.agent_id = "optimization_planner_agent"
        self.findings_repo = CostFindingRepository()
        self.recommendations_repo = RecommendationRepository()
        self.stepfunctions = aws_clients.get_stepfunctions_client()
        self.eventbridge = aws_clients.get_eventbridge_client()
    
    @log_agent_execution(logger)
    def create_optimization_plan(self, finding_id: str) -> Dict[str, Any]:
        """Create a comprehensive optimization plan for a cost finding."""
        
        correlation_id = str(uuid.uuid4())
        
        with LogContext(logger, finding_id=finding_id, correlation_id=correlation_id):
            logger.info("Creating optimization plan")
            
            # Retrieve the finding
            finding = self.findings_repo.get_finding(finding_id)
            if not finding:
                raise ValueError(f"Finding {finding_id} not found")
            
            # Generate recommendations based on finding type
            recommendations = self._generate_recommendations(finding)
            
            # Create implementation roadmap
            roadmap = self._create_implementation_roadmap(recommendations)
            
            # Calculate business impact
            business_impact = self._calculate_business_impact(finding, recommendations)
            
            # Store recommendations
            stored_recommendations = []
            for rec in recommendations:
                try:
                    self.recommendations_repo.create_recommendation(rec)
                    stored_recommendations.append(rec)
                except Exception as e:
                    logger.error(f"Failed to store recommendation {rec.recommendation_id}: {e}")
            
            optimization_plan = {
                'plan_id': correlation_id,
                'finding_id': finding_id,
                'recommendations': [rec.dict() for rec in stored_recommendations],
                'implementation_roadmap': roadmap,
                'business_impact': business_impact,
                'total_potential_savings': sum(float(rec.cost_impact) for rec in recommendations),
                'estimated_implementation_time': self._estimate_total_implementation_time(recommendations),
                'risk_assessment': self._assess_overall_risk(recommendations),
                'success_metrics': self._define_success_metrics(finding, recommendations),
                'created_at': datetime.utcnow().isoformat(),
                'created_by': self.agent_id
            }
            
            logger.info(f"Optimization plan created with {len(recommendations)} recommendations")
            
            return optimization_plan
    
    def _generate_recommendations(self, finding: CostFinding) -> List[Recommendation]:
        """Generate specific recommendations based on the finding."""
        
        recommendations = []
        
        # Generate recommendations based on finding type
        if finding.finding_type.value == "cost_spike":
            recommendations.extend(self._generate_cost_spike_recommendations(finding))
        elif finding.finding_type.value == "underutilized":
            recommendations.extend(self._generate_underutilization_recommendations(finding))
        elif finding.finding_type.value == "oversized":
            recommendations.extend(self._generate_rightsizing_recommendations(finding))
        elif finding.finding_type.value == "idle_resource":
            recommendations.extend(self._generate_idle_resource_recommendations(finding))
        else:
            recommendations.extend(self._generate_generic_recommendations(finding))
        
        return recommendations
    
    def _generate_cost_spike_recommendations(self, finding: CostFinding) -> List[Recommendation]:
        """Generate recommendations for cost spike findings."""
        
        recommendations = []
        
        # Immediate cost control recommendation
        immediate_rec = Recommendation(
            recommendation_id=str(uuid.uuid4()),
            finding_id=finding.finding_id,
            recommendation_type=RecommendationType.IMMEDIATE,
            priority=Priority.HIGH,
            title="Implement immediate cost controls",
            executive_summary=f"Implement immediate cost controls to prevent further cost escalation in {finding.service_name}",
            detailed_analysis=f"""
            Cost spike detected in {finding.service_name} with {float(finding.potential_savings):.2f} increase.
            Immediate action required to prevent continued cost escalation.
            
            Analysis shows:
            - Current cost: ${float(finding.current_cost):.2f}
            - Baseline deviation: ${float(finding.potential_savings):.2f}
            - Confidence: {finding.confidence_score:.1%}
            """,
            cost_impact=finding.potential_savings,
            business_value="Prevent continued cost escalation and budget overruns",
            risk_level=RiskLevel.LOW,
            effort_required="Low - Configuration changes only",
            implementation_plan=self._create_cost_control_steps(finding),
            rollback_plan="Revert configuration changes if business impact detected",
            success_criteria=[
                "Cost growth rate reduced to baseline levels",
                "No business functionality impact",
                "Monitoring alerts configured"
            ],
            monitoring_metrics=[
                "Daily cost trend",
                "Service utilization metrics",
                "Alert frequency"
            ],
            agent_id=self.agent_id,
            agent_confidence=0.85
        )
        
        recommendations.append(immediate_rec)
        
        # Long-term optimization recommendation
        if float(finding.current_cost) > 500:  # For significant costs
            longterm_rec = Recommendation(
                recommendation_id=str(uuid.uuid4()),
                finding_id=finding.finding_id,
                recommendation_type=RecommendationType.STRATEGIC,
                priority=Priority.MEDIUM,
                title="Strategic cost optimization review",
                executive_summary=f"Conduct comprehensive review of {finding.service_name} architecture for long-term optimization",
                detailed_analysis=f"""
                Strategic review recommended for {finding.service_name} due to high cost impact.
                
                Recommended analysis areas:
                - Architecture optimization opportunities
                - Reserved Instance/Savings Plans evaluation
                - Automation and scaling policies
                - Cost allocation and governance
                """,
                cost_impact=finding.potential_savings * Decimal('0.3'),  # 30% of spike as long-term savings
                business_value="Long-term cost efficiency and architectural improvements",
                risk_level=RiskLevel.MEDIUM,
                effort_required="High - Requires architectural review",
                implementation_plan=self._create_strategic_review_steps(finding),
                rollback_plan="Phased implementation with rollback checkpoints",
                success_criteria=[
                    "20% reduction in service costs",
                    "Improved cost predictability",
                    "Enhanced monitoring and governance"
                ],
                monitoring_metrics=[
                    "Monthly cost trend",
                    "Cost per unit metrics",
                    "Governance compliance score"
                ],
                agent_id=self.agent_id,
                agent_confidence=0.7
            )
            
            recommendations.append(longterm_rec)
        
        return recommendations
    
    def _generate_underutilization_recommendations(self, finding: CostFinding) -> List[Recommendation]:
        """Generate recommendations for underutilized resources."""
        
        rightsizing_rec = Recommendation(
            recommendation_id=str(uuid.uuid4()),
            finding_id=finding.finding_id,
            recommendation_type=RecommendationType.SHORT_TERM,
            priority=Priority.MEDIUM,
            title="Rightsize underutilized resource",
            executive_summary=f"Rightsize {finding.resource_id or 'resource'} in {finding.service_name} to match actual usage patterns",
            detailed_analysis=f"""
            Resource analysis indicates underutilization in {finding.service_name}.
            
            Current state:
            - Resource cost: ${float(finding.current_cost):.2f}
            - Utilization: Below optimal thresholds
            - Potential savings: ${float(finding.potential_savings):.2f}
            
            Rightsizing will optimize resource allocation while maintaining performance.
            """,
            cost_impact=finding.potential_savings,
            business_value="Improved cost efficiency without performance impact",
            risk_level=RiskLevel.LOW,
            effort_required="Medium - Requires testing and validation",
            implementation_plan=self._create_rightsizing_steps(finding),
            rollback_plan="Revert to original configuration if performance issues detected",
            success_criteria=[
                "Maintain performance SLAs",
                f"Achieve ${float(finding.potential_savings):.2f} monthly savings",
                "No user experience degradation"
            ],
            monitoring_metrics=[
                "Resource utilization",
                "Performance metrics",
                "Cost per unit"
            ],
            agent_id=self.agent_id,
            agent_confidence=0.8
        )
        
        return [rightsizing_rec]
    
    def _generate_rightsizing_recommendations(self, finding: CostFinding) -> List[Recommendation]:
        """Generate recommendations for oversized resources."""
        
        return self._generate_underutilization_recommendations(finding)  # Similar approach
    
    def _generate_idle_resource_recommendations(self, finding: CostFinding) -> List[Recommendation]:
        """Generate recommendations for idle resources."""
        
        cleanup_rec = Recommendation(
            recommendation_id=str(uuid.uuid4()),
            finding_id=finding.finding_id,
            recommendation_type=RecommendationType.IMMEDIATE,
            priority=Priority.HIGH,
            title="Remove idle resource",
            executive_summary=f"Safely remove idle resource {finding.resource_id or 'resource'} in {finding.service_name}",
            detailed_analysis=f"""
            Resource identified as idle with no recent activity.
            
            Resource details:
            - Service: {finding.service_name}
            - Resource: {finding.resource_id or 'Unknown'}
            - Monthly cost: ${float(finding.current_cost):.2f}
            - Activity: No significant usage detected
            
            Safe removal will eliminate unnecessary costs.
            """,
            cost_impact=finding.current_cost,  # Full cost savings
            business_value="Eliminate waste and improve cost efficiency",
            risk_level=RiskLevel.MEDIUM,
            effort_required="Low - Resource termination",
            implementation_plan=self._create_cleanup_steps(finding),
            rollback_plan="Restore from backup if resource needed",
            success_criteria=[
                "Resource successfully terminated",
                f"${float(finding.current_cost):.2f} monthly cost eliminated",
                "No business impact reported"
            ],
            monitoring_metrics=[
                "Cost reduction verification",
                "Business impact monitoring",
                "Cleanup completion status"
            ],
            agent_id=self.agent_id,
            agent_confidence=0.9
        )
        
        return [cleanup_rec]
    
    def _generate_generic_recommendations(self, finding: CostFinding) -> List[Recommendation]:
        """Generate generic recommendations for unknown finding types."""
        
        review_rec = Recommendation(
            recommendation_id=str(uuid.uuid4()),
            finding_id=finding.finding_id,
            recommendation_type=RecommendationType.SHORT_TERM,
            priority=Priority.MEDIUM,
            title="Manual cost optimization review",
            executive_summary=f"Conduct manual review of {finding.service_name} for optimization opportunities",
            detailed_analysis=f"""
            Cost finding requires manual analysis for optimization opportunities.
            
            Finding details:
            - Service: {finding.service_name}
            - Cost impact: ${float(finding.current_cost):.2f}
            - Finding type: {finding.finding_type.value}
            
            Manual review will identify specific optimization strategies.
            """,
            cost_impact=finding.potential_savings,
            business_value="Identify and implement cost optimization opportunities",
            risk_level=RiskLevel.LOW,
            effort_required="Medium - Manual analysis required",
            implementation_plan=self._create_manual_review_steps(finding),
            rollback_plan="No changes until review complete",
            success_criteria=[
                "Complete cost analysis",
                "Identify optimization opportunities",
                "Develop implementation plan"
            ],
            monitoring_metrics=[
                "Review completion status",
                "Opportunities identified",
                "Implementation progress"
            ],
            agent_id=self.agent_id,
            agent_confidence=0.6
        )
        
        return [review_rec]
    
    def _create_cost_control_steps(self, finding: CostFinding) -> List[ImplementationStep]:
        """Create implementation steps for cost control."""
        
        return [
            ImplementationStep(
                step_number=1,
                title="Set up cost alerts",
                description=f"Configure billing alerts for {finding.service_name}",
                estimated_duration="30 minutes",
                prerequisites=["Access to AWS Billing console"],
                validation_criteria=["Alerts configured and tested"]
            ),
            ImplementationStep(
                step_number=2,
                title="Review recent changes",
                description="Analyze recent infrastructure changes that may have caused the spike",
                estimated_duration="1 hour",
                prerequisites=["Access to CloudTrail logs"],
                validation_criteria=["Change analysis completed"]
            ),
            ImplementationStep(
                step_number=3,
                title="Implement temporary controls",
                description="Apply temporary cost controls if spike continues",
                estimated_duration="2 hours",
                prerequisites=["Stakeholder approval"],
                validation_criteria=["Controls implemented and monitored"]
            )
        ]
    
    def _create_strategic_review_steps(self, finding: CostFinding) -> List[ImplementationStep]:
        """Create implementation steps for strategic review."""
        
        return [
            ImplementationStep(
                step_number=1,
                title="Architecture assessment",
                description=f"Comprehensive architecture review of {finding.service_name}",
                estimated_duration="1 week",
                prerequisites=["Architecture team engagement"],
                validation_criteria=["Assessment report completed"]
            ),
            ImplementationStep(
                step_number=2,
                title="Cost optimization analysis",
                description="Identify specific optimization opportunities",
                estimated_duration="3 days",
                prerequisites=["Assessment report"],
                validation_criteria=["Optimization plan developed"]
            ),
            ImplementationStep(
                step_number=3,
                title="Implementation planning",
                description="Create detailed implementation roadmap",
                estimated_duration="2 days",
                prerequisites=["Optimization plan"],
                validation_criteria=["Implementation plan approved"]
            )
        ]
    
    def _create_rightsizing_steps(self, finding: CostFinding) -> List[ImplementationStep]:
        """Create implementation steps for rightsizing."""
        
        return [
            ImplementationStep(
                step_number=1,
                title="Performance baseline",
                description="Establish current performance baseline",
                estimated_duration="3 days",
                prerequisites=["Monitoring tools access"],
                validation_criteria=["Baseline metrics collected"]
            ),
            ImplementationStep(
                step_number=2,
                title="Rightsizing analysis",
                description="Analyze optimal resource configuration",
                estimated_duration="1 day",
                prerequisites=["Baseline data"],
                validation_criteria=["Rightsizing recommendations ready"]
            ),
            ImplementationStep(
                step_number=3,
                title="Test implementation",
                description="Implement changes in test environment",
                estimated_duration="2 days",
                prerequisites=["Test environment"],
                validation_criteria=["Test results validated"]
            ),
            ImplementationStep(
                step_number=4,
                title="Production deployment",
                description="Deploy rightsizing changes to production",
                estimated_duration="4 hours",
                prerequisites=["Test validation", "Change approval"],
                validation_criteria=["Production deployment successful"]
            )
        ]
    
    def _create_cleanup_steps(self, finding: CostFinding) -> List[ImplementationStep]:
        """Create implementation steps for resource cleanup."""
        
        return [
            ImplementationStep(
                step_number=1,
                title="Verify idle status",
                description="Confirm resource is truly idle and safe to remove",
                estimated_duration="1 hour",
                prerequisites=["Monitoring data access"],
                validation_criteria=["Idle status confirmed"]
            ),
            ImplementationStep(
                step_number=2,
                title="Stakeholder notification",
                description="Notify stakeholders of planned resource removal",
                estimated_duration="1 day",
                prerequisites=["Stakeholder contact list"],
                validation_criteria=["Notifications sent and acknowledged"]
            ),
            ImplementationStep(
                step_number=3,
                title="Create backup",
                description="Create backup if resource contains data",
                estimated_duration="2 hours",
                prerequisites=["Backup procedures"],
                validation_criteria=["Backup completed and verified"]
            ),
            ImplementationStep(
                step_number=4,
                title="Resource termination",
                description="Safely terminate the idle resource",
                estimated_duration="30 minutes",
                prerequisites=["Backup completion", "Final approval"],
                validation_criteria=["Resource successfully terminated"]
            )
        ]
    
    def _create_manual_review_steps(self, finding: CostFinding) -> List[ImplementationStep]:
        """Create implementation steps for manual review."""
        
        return [
            ImplementationStep(
                step_number=1,
                title="Data collection",
                description="Gather comprehensive cost and usage data",
                estimated_duration="4 hours",
                prerequisites=["Data access permissions"],
                validation_criteria=["Complete data set collected"]
            ),
            ImplementationStep(
                step_number=2,
                title="Analysis and recommendations",
                description="Analyze data and develop optimization recommendations",
                estimated_duration="1 week",
                prerequisites=["Data collection complete"],
                validation_criteria=["Recommendations documented"]
            ),
            ImplementationStep(
                step_number=3,
                title="Implementation planning",
                description="Create implementation plan for recommendations",
                estimated_duration="2 days",
                prerequisites=["Approved recommendations"],
                validation_criteria=["Implementation plan ready"]
            )
        ]
    
    def _create_implementation_roadmap(self, recommendations: List[Recommendation]) -> Dict[str, Any]:
        """Create implementation roadmap for recommendations."""
        
        # Sort recommendations by priority and type
        immediate = [r for r in recommendations if r.recommendation_type == RecommendationType.IMMEDIATE]
        short_term = [r for r in recommendations if r.recommendation_type == RecommendationType.SHORT_TERM]
        strategic = [r for r in recommendations if r.recommendation_type == RecommendationType.STRATEGIC]
        
        roadmap = {
            'phases': [
                {
                    'phase': 'Immediate (0-1 weeks)',
                    'recommendations': [r.recommendation_id for r in immediate],
                    'estimated_savings': sum(float(r.cost_impact) for r in immediate),
                    'key_activities': ['Cost controls', 'Alert setup', 'Quick wins']
                },
                {
                    'phase': 'Short-term (1-4 weeks)',
                    'recommendations': [r.recommendation_id for r in short_term],
                    'estimated_savings': sum(float(r.cost_impact) for r in short_term),
                    'key_activities': ['Rightsizing', 'Configuration optimization', 'Process improvements']
                },
                {
                    'phase': 'Strategic (1-3 months)',
                    'recommendations': [r.recommendation_id for r in strategic],
                    'estimated_savings': sum(float(r.cost_impact) for r in strategic),
                    'key_activities': ['Architecture review', 'Long-term optimization', 'Governance implementation']
                }
            ],
            'total_estimated_savings': sum(float(r.cost_impact) for r in recommendations),
            'implementation_timeline': '3 months',
            'resource_requirements': self._estimate_resource_requirements(recommendations)
        }
        
        return roadmap
    
    def _calculate_business_impact(self, finding: CostFinding, 
                                 recommendations: List[Recommendation]) -> Dict[str, Any]:
        """Calculate business impact of the optimization plan."""
        
        total_savings = sum(float(r.cost_impact) for r in recommendations)
        annual_savings = total_savings * 12
        
        return {
            'monthly_savings': total_savings,
            'annual_savings': annual_savings,
            'roi_percentage': (annual_savings / float(finding.current_cost)) * 100 if finding.current_cost > 0 else 0,
            'payback_period': 'Immediate' if total_savings > 0 else 'N/A',
            'risk_mitigation': f"Reduces cost volatility in {finding.service_name}",
            'operational_benefits': [
                'Improved cost predictability',
                'Enhanced resource efficiency',
                'Better cost governance'
            ]
        }
    
    def _estimate_total_implementation_time(self, recommendations: List[Recommendation]) -> str:
        """Estimate total implementation time for all recommendations."""
        
        # Simple heuristic based on recommendation types and effort
        total_hours = 0
        
        for rec in recommendations:
            if rec.effort_required.lower().startswith('low'):
                total_hours += 8
            elif rec.effort_required.lower().startswith('medium'):
                total_hours += 40
            else:  # high
                total_hours += 120
        
        if total_hours <= 40:
            return f"{total_hours} hours (1 week)"
        elif total_hours <= 160:
            return f"{total_hours} hours (1 month)"
        else:
            return f"{total_hours} hours (2-3 months)"
    
    def _assess_overall_risk(self, recommendations: List[Recommendation]) -> Dict[str, Any]:
        """Assess overall risk of the optimization plan."""
        
        risk_levels = [r.risk_level for r in recommendations]
        high_risk_count = sum(1 for r in risk_levels if r == RiskLevel.HIGH)
        medium_risk_count = sum(1 for r in risk_levels if r == RiskLevel.MEDIUM)
        
        if high_risk_count > 0:
            overall_risk = "High"
            mitigation = "Requires careful planning and phased implementation"
        elif medium_risk_count > len(recommendations) / 2:
            overall_risk = "Medium"
            mitigation = "Standard change management processes recommended"
        else:
            overall_risk = "Low"
            mitigation = "Low risk implementation with standard monitoring"
        
        return {
            'overall_risk_level': overall_risk,
            'risk_mitigation_strategy': mitigation,
            'high_risk_items': high_risk_count,
            'medium_risk_items': medium_risk_count,
            'monitoring_requirements': [
                'Performance impact monitoring',
                'Cost impact tracking',
                'Business continuity verification'
            ]
        }
    
    def _define_success_metrics(self, finding: CostFinding, 
                              recommendations: List[Recommendation]) -> List[Dict[str, Any]]:
        """Define success metrics for the optimization plan."""
        
        metrics = [
            {
                'metric': 'Cost Reduction',
                'target': f"${sum(float(r.cost_impact) for r in recommendations):.2f} monthly savings",
                'measurement': 'Monthly cost comparison',
                'timeline': '30 days post-implementation'
            },
            {
                'metric': 'Performance Maintenance',
                'target': 'No degradation in key performance indicators',
                'measurement': 'Performance monitoring dashboards',
                'timeline': 'Continuous monitoring'
            },
            {
                'metric': 'Implementation Success',
                'target': f"{len(recommendations)} recommendations implemented",
                'measurement': 'Implementation tracking',
                'timeline': 'Per implementation timeline'
            }
        ]
        
        return metrics
    
    def _estimate_resource_requirements(self, recommendations: List[Recommendation]) -> Dict[str, Any]:
        """Estimate resource requirements for implementation."""
        
        return {
            'engineering_hours': sum(
                8 if r.effort_required.lower().startswith('low') else
                40 if r.effort_required.lower().startswith('medium') else 120
                for r in recommendations
            ),
            'stakeholder_involvement': 'Medium - Regular updates and approvals required',
            'tools_required': ['AWS Console', 'Monitoring tools', 'Change management system'],
            'skills_needed': ['Cloud architecture', 'Cost optimization', 'Performance monitoring']
        }


def lambda_handler(event: Dict[str, Any], context: Any) -> Dict[str, Any]:
    """Lambda handler for Optimization Planner Agent."""
    
    try:
        logger.info("Optimization Planner Agent invoked")
        
        agent = OptimizationPlannerAgent()
        
        # Extract finding ID from event
        finding_id = event.get('detail', {}).get('finding_id')
        
        if not finding_id:
            return {
                'statusCode': 400,
                'body': json.dumps({'error': 'No finding ID provided'})
            }
        
        # Create optimization plan
        optimization_plan = agent.create_optimization_plan(finding_id)
        
        # Publish optimization plan event
        try:
            agent.eventbridge.put_events(
                Entries=[
                    {
                        'Source': 'finops.optimization-planner',
                        'DetailType': 'Optimization Plan Created',
                        'Detail': json.dumps({
                            'optimization_plan': optimization_plan,
                            'timestamp': datetime.utcnow().isoformat()
                        }, default=str),
                        'EventBusName': Config.EVENT_BUS_NAME
                    }
                ]
            )
        except Exception as e:
            logger.error(f"Failed to publish optimization plan event: {e}")
        
        response = {
            'statusCode': 200,
            'body': json.dumps({
                'agent_id': agent.agent_id,
                'plan_id': optimization_plan['plan_id'],
                'finding_id': finding_id,
                'recommendations_count': len(optimization_plan['recommendations']),
                'total_potential_savings': optimization_plan['total_potential_savings'],
                'execution_time': datetime.utcnow().isoformat()
            }, default=str)
        }
        
        logger.info("Optimization Planner Agent completed successfully")
        return response
        
    except Exception as e:
        logger.error(f"Optimization Planner Agent failed: {e}", exc_info=True)
        return {
            'statusCode': 500,
            'body': json.dumps({'error': str(e)})
        }
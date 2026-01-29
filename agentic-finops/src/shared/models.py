"""
Shared data models for the Agentic FinOps Platform.
"""

from datetime import datetime
from decimal import Decimal
from enum import Enum
from typing import Dict, List, Optional, Any
from pydantic import BaseModel, Field


class Severity(str, Enum):
    CRITICAL = "critical"
    HIGH = "high"
    MEDIUM = "medium"
    LOW = "low"


class Status(str, Enum):
    ACTIVE = "active"
    PENDING = "pending"
    APPROVED = "approved"
    REJECTED = "rejected"
    IMPLEMENTED = "implemented"
    DISMISSED = "dismissed"


class Priority(str, Enum):
    CRITICAL = "critical"
    HIGH = "high"
    MEDIUM = "medium"
    LOW = "low"


class FindingType(str, Enum):
    COST_SPIKE = "cost_spike"
    UNDERUTILIZED = "underutilized"
    OVERSIZED = "oversized"
    IDLE_RESOURCE = "idle_resource"
    POLICY_VIOLATION = "policy_violation"
    OPTIMIZATION = "optimization"


class CostFinding(BaseModel):
    """Cost finding detected by analysis agents."""
    
    finding_id: str = Field(..., description="Unique finding identifier")
    finding_type: FindingType = Field(..., description="Type of finding")
    service_name: str = Field(..., description="AWS service name")
    resource_id: Optional[str] = Field(None, description="Specific resource identifier")
    region: Optional[str] = Field(None, description="AWS region")
    
    title: str = Field(..., description="Human-readable title")
    description: str = Field(..., description="Detailed description")
    
    current_cost: Decimal = Field(..., description="Current cost impact")
    potential_savings: Decimal = Field(..., description="Potential cost savings")
    confidence_score: float = Field(..., ge=0.0, le=1.0, description="AI confidence score")
    
    severity: Severity = Field(..., description="Finding severity")
    priority: Priority = Field(..., description="Business priority")
    
    evidence: List[str] = Field(default_factory=list, description="Supporting evidence")
    tags: Dict[str, str] = Field(default_factory=dict, description="Resource tags")
    
    agent_id: str = Field(..., description="Agent that created the finding")
    agent_reasoning: str = Field(..., description="AI reasoning explanation")
    
    status: Status = Field(default=Status.ACTIVE, description="Finding status")
    created_at: datetime = Field(default_factory=datetime.utcnow)
    updated_at: datetime = Field(default_factory=datetime.utcnow)
    
    class Config:
        json_encoders = {
            datetime: lambda v: v.isoformat(),
            Decimal: lambda v: float(v)
        }


class RecommendationType(str, Enum):
    IMMEDIATE = "immediate"
    SHORT_TERM = "short_term"
    STRATEGIC = "strategic"


class RiskLevel(str, Enum):
    LOW = "low"
    MEDIUM = "medium"
    HIGH = "high"


class ImplementationStep(BaseModel):
    """Individual step in implementation plan."""
    
    step_number: int = Field(..., description="Step order")
    title: str = Field(..., description="Step title")
    description: str = Field(..., description="Step description")
    estimated_duration: str = Field(..., description="Estimated time to complete")
    prerequisites: List[str] = Field(default_factory=list)
    validation_criteria: List[str] = Field(default_factory=list)


class Recommendation(BaseModel):
    """AI-generated optimization recommendation."""
    
    recommendation_id: str = Field(..., description="Unique recommendation identifier")
    finding_id: str = Field(..., description="Related finding ID")
    
    recommendation_type: RecommendationType = Field(..., description="Type of recommendation")
    priority: Priority = Field(..., description="Business priority")
    
    title: str = Field(..., description="Recommendation title")
    executive_summary: str = Field(..., description="Executive summary")
    detailed_analysis: str = Field(..., description="Detailed technical analysis")
    
    cost_impact: Decimal = Field(..., description="Expected cost impact")
    business_value: str = Field(..., description="Business value proposition")
    
    risk_level: RiskLevel = Field(..., description="Implementation risk level")
    effort_required: str = Field(..., description="Implementation effort estimate")
    
    implementation_plan: List[ImplementationStep] = Field(default_factory=list)
    rollback_plan: str = Field(..., description="Rollback procedure")
    
    success_criteria: List[str] = Field(default_factory=list)
    monitoring_metrics: List[str] = Field(default_factory=list)
    
    agent_id: str = Field(..., description="Agent that created recommendation")
    agent_confidence: float = Field(..., ge=0.0, le=1.0, description="AI confidence")
    
    approval_required: bool = Field(default=True, description="Requires human approval")
    approved_by: Optional[str] = Field(None, description="Approver identifier")
    approval_timestamp: Optional[datetime] = Field(None, description="Approval time")
    
    status: Status = Field(default=Status.PENDING, description="Recommendation status")
    created_at: datetime = Field(default_factory=datetime.utcnow)
    updated_at: datetime = Field(default_factory=datetime.utcnow)
    
    class Config:
        json_encoders = {
            datetime: lambda v: v.isoformat(),
            Decimal: lambda v: float(v)
        }


class ActionType(str, Enum):
    RESIZE_INSTANCE = "resize_instance"
    STOP_INSTANCE = "stop_instance"
    DELETE_RESOURCE = "delete_resource"
    MODIFY_SCHEDULE = "modify_schedule"
    UPDATE_POLICY = "update_policy"
    APPLY_TAGS = "apply_tags"


class OptimizationAction(BaseModel):
    """Executable optimization action."""
    
    action_id: str = Field(..., description="Unique action identifier")
    recommendation_id: str = Field(..., description="Source recommendation ID")
    
    action_type: ActionType = Field(..., description="Type of action")
    service_name: str = Field(..., description="Target AWS service")
    resource_id: str = Field(..., description="Target resource")
    region: str = Field(..., description="AWS region")
    
    action_parameters: Dict[str, Any] = Field(..., description="Action-specific parameters")
    
    estimated_savings: Decimal = Field(..., description="Expected cost savings")
    risk_assessment: str = Field(..., description="Risk assessment")
    
    dry_run_results: Optional[Dict[str, Any]] = Field(None, description="Dry run validation")
    
    approved_by: str = Field(..., description="Approver identifier")
    approval_timestamp: datetime = Field(..., description="Approval time")
    
    execution_timestamp: Optional[datetime] = Field(None, description="Execution time")
    completion_timestamp: Optional[datetime] = Field(None, description="Completion time")
    
    execution_results: Optional[Dict[str, Any]] = Field(None, description="Execution results")
    rollback_data: Optional[Dict[str, Any]] = Field(None, description="Rollback information")
    
    status: Status = Field(default=Status.APPROVED, description="Action status")
    created_at: datetime = Field(default_factory=datetime.utcnow)
    updated_at: datetime = Field(default_factory=datetime.utcnow)
    
    class Config:
        json_encoders = {
            datetime: lambda v: v.isoformat(),
            Decimal: lambda v: float(v)
        }


class AgentEvent(BaseModel):
    """Event payload for agent communication."""
    
    event_id: str = Field(..., description="Unique event identifier")
    event_type: str = Field(..., description="Event type")
    source_agent: Optional[str] = Field(None, description="Source agent")
    target_agent: Optional[str] = Field(None, description="Target agent")
    
    payload: Dict[str, Any] = Field(..., description="Event payload data")
    correlation_id: Optional[str] = Field(None, description="Correlation ID for tracking")
    
    timestamp: datetime = Field(default_factory=datetime.utcnow)
    
    class Config:
        json_encoders = {
            datetime: lambda v: v.isoformat()
        }


class KnowledgeDocument(BaseModel):
    """Document in the knowledge base."""
    
    document_id: str = Field(..., description="Unique document identifier")
    title: str = Field(..., description="Document title")
    content: str = Field(..., description="Document content")
    document_type: str = Field(..., description="Type of document")
    
    metadata: Dict[str, Any] = Field(default_factory=dict, description="Document metadata")
    tags: List[str] = Field(default_factory=list, description="Document tags")
    
    embedding_vector: Optional[List[float]] = Field(None, description="Document embedding")
    
    created_at: datetime = Field(default_factory=datetime.utcnow)
    updated_at: datetime = Field(default_factory=datetime.utcnow)
    
    class Config:
        json_encoders = {
            datetime: lambda v: v.isoformat()
        }
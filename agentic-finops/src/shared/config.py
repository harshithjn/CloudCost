"""
Configuration management for the Agentic FinOps Platform.
"""

import os
from typing import Optional


class Config:
    """Configuration settings loaded from environment variables."""
    
    # AWS Configuration
    AWS_REGION: str = os.getenv("AWS_REGION", "us-east-1")
    
    # DynamoDB Tables
    COST_FINDINGS_TABLE: str = os.getenv("COST_FINDINGS_TABLE", "finops-cost-findings")
    RECOMMENDATIONS_TABLE: str = os.getenv("RECOMMENDATIONS_TABLE", "finops-recommendations")
    OPTIMIZATION_ACTIONS_TABLE: str = os.getenv("OPTIMIZATION_ACTIONS_TABLE", "finops-optimization-actions")
    KNOWLEDGE_BASE_TABLE: str = os.getenv("KNOWLEDGE_BASE_TABLE", "finops-knowledge-base")
    AGENT_STATE_TABLE: str = os.getenv("AGENT_STATE_TABLE", "finops-agent-state")
    
    # S3 Configuration
    VECTOR_STORE_BUCKET: str = os.getenv("VECTOR_STORE_BUCKET", "finops-vector-store")
    VECTOR_STORE_PREFIX: str = os.getenv("VECTOR_STORE_PREFIX", "embeddings/")
    
    # Step Functions
    OPTIMIZATION_WORKFLOW_ARN: str = os.getenv("OPTIMIZATION_WORKFLOW_ARN", "")
    APPROVAL_WORKFLOW_ARN: str = os.getenv("APPROVAL_WORKFLOW_ARN", "")
    
    # EventBridge
    EVENT_BUS_NAME: str = os.getenv("EVENT_BUS_NAME", "finops-event-bus")
    
    # LLM Configuration
    LLM_PROVIDER: str = os.getenv("LLM_PROVIDER", "openai")  # "openai" or "local"
    OPENAI_API_KEY: Optional[str] = os.getenv("OPENAI_API_KEY")
    LOCAL_LLM_ENDPOINT: Optional[str] = os.getenv("LOCAL_LLM_ENDPOINT")
    
    # Embedding Model
    EMBEDDING_MODEL: str = os.getenv("EMBEDDING_MODEL", "sentence-transformers/all-MiniLM-L6-v2")
    
    # Cost Thresholds
    COST_SPIKE_THRESHOLD: float = float(os.getenv("COST_SPIKE_THRESHOLD", "1.5"))  # 50% increase
    SIGNIFICANT_COST_THRESHOLD: float = float(os.getenv("SIGNIFICANT_COST_THRESHOLD", "100.0"))  # $100
    
    # Agent Configuration
    MAX_RETRY_ATTEMPTS: int = int(os.getenv("MAX_RETRY_ATTEMPTS", "3"))
    AGENT_TIMEOUT_SECONDS: int = int(os.getenv("AGENT_TIMEOUT_SECONDS", "300"))
    
    # Logging
    LOG_LEVEL: str = os.getenv("LOG_LEVEL", "INFO")
    
    # Safety Configuration
    DRY_RUN_MODE: bool = os.getenv("DRY_RUN_MODE", "true").lower() == "true"
    REQUIRE_APPROVAL: bool = os.getenv("REQUIRE_APPROVAL", "true").lower() == "true"
    
    @classmethod
    def validate(cls) -> None:
        """Validate required configuration."""
        required_vars = [
            "COST_FINDINGS_TABLE",
            "RECOMMENDATIONS_TABLE", 
            "OPTIMIZATION_ACTIONS_TABLE",
            "VECTOR_STORE_BUCKET"
        ]
        
        missing_vars = []
        for var in required_vars:
            if not getattr(cls, var):
                missing_vars.append(var)
        
        if missing_vars:
            raise ValueError(f"Missing required environment variables: {missing_vars}")
    
    @classmethod
    def get_table_name(cls, table_type: str) -> str:
        """Get DynamoDB table name by type."""
        table_mapping = {
            "findings": cls.COST_FINDINGS_TABLE,
            "recommendations": cls.RECOMMENDATIONS_TABLE,
            "actions": cls.OPTIMIZATION_ACTIONS_TABLE,
            "knowledge": cls.KNOWLEDGE_BASE_TABLE,
            "state": cls.AGENT_STATE_TABLE
        }
        
        if table_type not in table_mapping:
            raise ValueError(f"Unknown table type: {table_type}")
        
        return table_mapping[table_type]
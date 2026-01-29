# Agentic FinOps Platform

Enterprise-grade AI-powered FinOps platform built on AWS serverless architecture.

## Architecture

- **Lambda Agents**: Stateless AI workers for cost analysis and optimization
- **Step Functions**: Orchestration of multi-step workflows
- **DynamoDB**: State management and data persistence
- **S3 + FAISS**: Vector-based knowledge retrieval (RAG)
- **EventBridge**: Event-driven agent coordination

## Agents

1. **CostMonitorAgent**: Real-time cost anomaly detection
2. **CostDiagnosisAgent**: Root cause analysis of cost incidents
3. **KnowledgeRetrievalAgent**: RAG-based context retrieval
4. **OptimizationPlannerAgent**: AI-powered optimization recommendations
5. **ApprovalExecutorAgent**: Safe execution of approved actions

## Deployment

Designed for AWS CDK deployment with least-privilege IAM and serverless-first architecture.

## Development

```bash
# Install dependencies
pip install -r requirements.txt

# Run tests
python -m pytest tests/

# Package for deployment
./scripts/package.sh
```
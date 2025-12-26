# CloudCost

CloudCost is a cloud-native cost optimization platform that provides comprehensive visibility, analytics, and automated optimization for AWS infrastructure costs. The system ingests AWS Cost and Usage Reports, performs real-time analytics, and delivers actionable recommendations through both programmatic APIs and a professional web interface.

## Technology Stack

- **Backend Services**: Go with microservices architecture
- **Analytics Engine**: DuckDB for high-performance columnar analytics
- **Database**: PostgreSQL for structured data storage
- **Frontend**: React 18 with TypeScript and Tailwind CSS
- **Forecasting**: Python with FastAPI and statistical models
- **Infrastructure**: Terraform for AWS resource management
- **Containerization**: Docker and Docker Compose
- **Data Storage**: AWS S3 with IAM least-privilege access

## High-Level Architecture

AWS CUR data flows from S3 through DuckDB analytics processing into PostgreSQL storage. Go-based microservices provide specialized functionality for ingestion, analytics, recommendations, forecasting, automation, and observability. A React TypeScript frontend consumes RESTful APIs to deliver an enterprise-grade cost management dashboard.

## Quick Start

```bash
# Start infrastructure and generate sample data
make setup-phase9

# Start services (in separate terminals)
make run-api          # Backend API service
make run-frontend     # React development server

# Access the application
open http://localhost:3000
```

## Documentation

For comprehensive technical details, implementation decisions, and deployment guidance, see:

- [Technical Deep Dive](docs/CloudCost_Technical_Deep_Dive.md) - Complete system architecture and engineering decisions
- [Deployment Guide](docs/CloudCost_Run_and_Deploy_Guide.md) - Local setup and production deployment instructions

# CloudCost - Cloud-Native Cost Optimization Platform

CloudCost is a production-style cloud cost optimization platform designed to ingest, analyze, and provide actionable insights on AWS Cost & Usage Report (CUR) data. Built with simplicity and clarity in mind, it focuses on clean backend engineering without overengineering.

## 🎯 Project Goals

- **Ingest** AWS Cost & Usage Report (CUR) data from S3 (Parquet format)
- **Analyze** cost data using embedded DuckDB analytics
- **Store** aggregated results in PostgreSQL for fast querying
- **Expose** HTTP APIs for cost visibility and insights
- **Generate** cost-saving recommendations and automation opportunities

## 🏗️ Architecture Overview

```
┌─────────────────┐    ┌──────────────┐    ┌─────────────────┐
│   AWS S3        │    │   DuckDB     │    │  PostgreSQL     │
│  (CUR Parquet)  │───▶│ (Analytics)  │───▶│ (Aggregated     │
│                 │    │              │    │  Results)       │
└─────────────────┘    └──────────────┘    └─────────────────┘
                              │
                              ▼
                    ┌──────────────────┐
                    │   Go Backend     │
                    │  (HTTP APIs)     │
                    └──────────────────┘
                              │
                              ▼
                    ┌──────────────────┐
                    │   Frontend       │
                    │  (Cost Insights) │
                    └──────────────────┘
```

## 🛠️ Tech Stack

### Backend
- **Go** - Core backend services with net/http (no heavy frameworks)
- **DuckDB** - Embedded analytics engine for Parquet processing
- **PostgreSQL** - Metadata storage and aggregated results

### Infrastructure
- **AWS S3** - CUR Parquet data storage
- **Terraform** - Infrastructure as Code
- **Docker** - Local PostgreSQL development

### Data Processing
- **Parquet** - Columnar storage format for CUR data
- **DuckDB httpfs** - Direct S3 access for analytics

## 📁 Repository Structure

```
cloudcost/
├── backend/
│   ├── ingestion/          # Data ingestion service
│   ├── analytics/          # Cost analytics service
│   └── autoscaler/         # Automation service
├── frontend/               # Web interface
├── forecasting/            # Lightweight forecasting service
├── infra/
│   └── terraform/          # AWS infrastructure
├── scripts/                # Utility scripts
└── docs/                   # Documentation
```

## 🚀 Getting Started

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Terraform 1.0+
- AWS CLI configured
- Python 3.9+ (for forecasting service)

### Quick Start (Phase 2)

1. **Complete Setup**
   ```bash
   make setup
   ```

   This will:
   - Start PostgreSQL
   - Generate sample CUR data
   - Run the ingestion service
   - Display cost summary

### Manual Setup

1. **Deploy AWS Infrastructure**
   ```bash
   make terraform-init
   make terraform-plan
   make terraform-apply
   ```

2. **Start Local Services**
   ```bash
   make docker-up
   ```

3. **Generate and Process Data**
   ```bash
   make generate-data
   make run-ingestion
   ```

4. **Check Results**
   ```bash
   make db-status
   make db-connect
   ```

### Development Commands

```bash
# Phase 2 - Data Layer
make generate-data      # Generate sample CUR data
make run-ingestion      # Run ingestion service
make test-ingestion     # Test ingestion pipeline

# Phase 3 - API Service
make run-api            # Run API service
make test-api           # Test all API endpoints
make api-health         # Test health endpoint
make api-summary        # Get cost summary
make api-daily          # Get daily costs
make api-jobs           # List ingestion jobs
make api-ingest         # Trigger local ingestion

# Database operations
make db-status          # Show database status
make db-connect         # Connect to PostgreSQL

# Infrastructure
make terraform-plan     # Plan infrastructure changes
make docker-up          # Start local services
make docker-down        # Stop local services

# Full setup
make setup-phase2       # Complete Phase 2 setup
make setup-phase3       # Complete Phase 3 setup

# Cleanup
make clean              # Clean generated files
```

## 🔒 Security & Best Practices

### IAM Policies
- **Least Privilege**: IAM policies grant minimal required permissions
- **S3 Access**: Read-only access to CUR bucket
- **Cost Explorer**: Limited access to AWS Cost Explorer APIs

### Data Security
- **Encryption**: S3 bucket encrypted with AES256
- **Access Control**: Public access blocked on S3 bucket
- **Versioning**: S3 bucket versioning enabled

### Development
- **No Hardcoded Credentials**: All AWS credentials via environment variables
- **Clean Git**: Terraform state, Parquet files, and Docker volumes excluded
- **Error Handling**: Graceful handling of IAM permission errors

## 📊 Development Phases

- **Phase 1** ✅ Foundation & Infrastructure
- **Phase 2** ✅ Data Layer & Local Ingestion
- **Phase 3** ✅ S3-Based Ingestion & APIs
- **Phase 4** ⏳ Cost Analytics & Spike Detection
- **Phase 5** ⏳ Recommendation Engine (FinOps)
- **Phase 6** ⏳ Forecasting (Lightweight)
- **Phase 7** ⏳ Automation (One Real Action)
- **Phase 8** ⏳ Observability & Polish

## 🎯 Design Constraints

- **Single Cloud**: AWS only
- **No Kubernetes**: Simple deployment model
- **No Kafka/Spark**: Lightweight data processing
- **No Advanced ML**: Rule-based recommendations only
- **Clean Code**: Readable, explainable, production-ready

## 📝 Environment Variables

```bash
# AWS Configuration
AWS_ACCESS_KEY_ID=your-access-key-id
AWS_SECRET_ACCESS_KEY=your-secret-access-key
AWS_REGION=ap-south-1

# Database Configuration
POSTGRES_HOST=localhost
POSTGRES_PORT=5433
POSTGRES_DB=cost_optimizer
POSTGRES_USER=cost_admin
POSTGRES_PASSWORD=cost_pass

# S3 Configuration
CUR_BUCKET_NAME=cloud-cost-cur-data-harshith
```

## 📈 Current Status (Phase 3 Complete)

### ✅ Working Features

**Phase 1 - Infrastructure:**
- Terraform configuration for AWS S3 and IAM
- Secure S3 bucket with proper access controls
- IAM policies with least privilege access

**Phase 2 - Data Layer:**
- Realistic CUR data generation with 12 AWS services
- DuckDB analytics for efficient Parquet processing
- PostgreSQL storage with proper indexing and job tracking

**Phase 3 - Cloud-Native APIs:**
- **HTTP API Service**: RESTful endpoints for ingestion and analytics
- **S3 Integration**: Direct ingestion from S3 using DuckDB httpfs
- **Local File Support**: Process local Parquet files for development
- **Job Tracking**: Monitor ingestion job status and progress
- **Cost Analytics**: Query cost summaries and daily breakdowns
- **Health Monitoring**: Health check endpoint for service monitoring
- **CORS Support**: Cross-origin requests for frontend integration

### 🌐 API Endpoints

```
GET  /health           - Health check and service status
POST /ingest           - Trigger data ingestion (S3 or local)
GET  /jobs             - List recent ingestion jobs
GET  /jobs/{id}        - Get specific job status
GET  /cost/summary     - Get comprehensive cost summary
GET  /cost/daily       - Get daily cost breakdown
```

### 📊 Sample API Usage

```bash
# Health check
curl http://localhost:8080/health | jq

# Trigger S3 ingestion
curl -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{"source": "s3", "file_path": "s3://bucket/cur/*.parquet"}' | jq

# Get cost summary
curl "http://localhost:8080/cost/summary?start_date=2025-12-01" | jq

# Get daily costs
curl "http://localhost:8080/cost/daily?limit=7" | jq
```

### 📊 Sample Output

**Cost Summary Response:**
```json
{
  "success": true,
  "data": {
    "summary": {
      "total_cost": 99.73,
      "services_used": 12,
      "date_range": {
        "start_date": "2025-11-26T00:00:00Z",
        "end_date": "2025-12-26T00:00:00Z"
      }
    },
    "service_costs": [
      {
        "service": "AmazonElastiCache",
        "total_cost": 41.29,
        "percentage": 41.4,
        "avg_daily_cost": 5.90
      }
    ]
  }
}
```

**Ingestion Response:**
```json
{
  "success": true,
  "data": {
    "job_id": "uuid-here",
    "status": "completed",
    "records_processed": 284,
    "records_inserted": 284,
    "processing_time_ms": 179
  }
}
```

## 🤝 Contributing

This project follows clean engineering principles:
- **Simplicity over complexity**
- **Clarity over cleverness**
- **Working code over perfect code**
- **Documentation for decisions**

## 📄 License

This project is built for educational and demonstration purposes.
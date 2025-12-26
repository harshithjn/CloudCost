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
# Data operations
make generate-data      # Generate sample CUR data
make run-ingestion      # Run ingestion service
make test-ingestion     # Test ingestion pipeline

# Database operations
make db-status          # Show database status
make db-connect         # Connect to PostgreSQL

# Infrastructure
make terraform-plan     # Plan infrastructure changes
make docker-up          # Start local services
make docker-down        # Stop local services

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
- **Phase 3** ⏳ S3-Based Ingestion & APIs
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

## 📈 Current Status (Phase 2 Complete)

### ✅ Working Features

- **Data Generation**: Realistic CUR data generation with 12 AWS services
- **DuckDB Analytics**: Efficient Parquet processing and aggregation
- **PostgreSQL Storage**: Structured storage with proper indexing
- **Job Tracking**: Complete ingestion job monitoring
- **Error Handling**: Robust error handling and logging
- **Testing**: Comprehensive test suite and verification

### 📊 Sample Output

```
🚀 Starting CloudCost Ingestion Service
✅ PostgreSQL connection established
✅ DuckDB extensions loaded successfully
📊 Analyzed 82 daily cost summaries from sample_cur.parquet
🔍 Analyzed 194 resource cost records from sample_cur.parquet

📊 === INGESTION SUMMARY ===
💰 Total Cost (30 days): $91.61
🏷️  Services Used: 12
📅 Records: 82 daily summaries
✅ Ingestion completed successfully!
```

## 🤝 Contributing

This project follows clean engineering principles:
- **Simplicity over complexity**
- **Clarity over cleverness**
- **Working code over perfect code**
- **Documentation for decisions**

## 📄 License

This project is built for educational and demonstration purposes.
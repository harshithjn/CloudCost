# CloudCost: Run and Deploy Guide

## Local Setup (Step-by-Step)

### Prerequisites

Ensure the following software is installed on your development machine:

- **Docker**: Version 20.0+ with Docker Compose
- **Go**: Version 1.21 or higher
- **Python**: Version 3.9 or higher with pip
- **Node.js**: Version 18 or higher with npm
- **Make**: GNU Make for build automation
- **Git**: For repository management

### Environment Variables

Create a `.env` file in the project root with the following configuration:

```bash
# Database Configuration
POSTGRES_HOST=localhost
POSTGRES_PORT=5433
POSTGRES_USER=cost_admin
POSTGRES_PASSWORD=cost_pass
POSTGRES_DB=cost_optimizer

# AWS Configuration (Optional for local development)
AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=your_access_key
AWS_SECRET_ACCESS_KEY=your_secret_key
S3_BUCKET_NAME=cloud-cost-cur-data-your-suffix

# Analytics Configuration
SPIKE_THRESHOLD_MULTIPLIER=2.0
MIN_SPIKE_AMOUNT=1.0
TREND_ANALYSIS_DAYS=14

# API Configuration
API_PORT=8080
FORECASTING_PORT=8000
OBSERVABILITY_PORT=9090

# Frontend Configuration
VITE_API_BASE_URL=http://localhost:8080

# Grafana Configuration
GRAFANA_PORT=3000
GRAFANA_ADMIN_USER=admin
GRAFANA_ADMIN_PASSWORD=admin123
```

### Step 1: Infrastructure Setup

Start the local PostgreSQL database and Grafana:

```bash
# Start PostgreSQL and Grafana containers
make docker-up

# Verify services are running
make db-status
make grafana-status
```

### Step 2: Grafana Dashboard Setup

Configure Grafana for CloudCost monitoring and visualization:

```bash
# Access Grafana web interface
open http://localhost:3000

# Default credentials:
# Username: admin
# Password: admin123
```

**Configure PostgreSQL Data Source:**

1. Navigate to **Configuration > Data Sources**
2. Click **Add data source**
3. Select **PostgreSQL**
4. Configure connection:
   - **Host**: `postgres:5432` (or `localhost:5433` if running locally)
   - **Database**: `cost_optimizer`
   - **User**: `cost_admin`
   - **Password**: `cost_pass`
   - **SSL Mode**: `disable` (for local development)
5. Click **Save & Test**

**Import CloudCost Dashboards:**

```bash
# Import pre-built dashboards
make grafana-import-dashboards

# Or manually import from the Grafana UI:
# 1. Go to Dashboards > Import
# 2. Upload JSON files from ./grafana/dashboards/
```

**Available Dashboards:**

1. **Cost Overview Dashboard**
   - Total spend metrics
   - Daily/weekly/monthly trends
   - Service breakdown charts
   - Cost spike alerts

2. **Service Performance Dashboard**
   - Per-service cost analysis
   - Resource utilization metrics
   - Optimization opportunities
   - Forecasting charts

3. **Operational Dashboard**
   - System health metrics
   - API response times
   - Database performance
   - Error rates and alerts

4. **Executive Summary Dashboard**
   - High-level cost KPIs
   - Savings achieved
   - Budget vs actual spending
   - ROI metrics

### Step 3: Sample Data Generation

Generate sample AWS CUR data for development:

```bash
# Generate 7 days of sample data with 50 records per day
make generate-data

# Verify data generation
ls -la *.parquet
```

### Step 4: Data Ingestion

Process the sample data through the ingestion pipeline:

```bash
# Run ingestion service to process sample data
make run-ingestion

# Verify data was ingested successfully
make db-status
```

### Step 5: Analytics Processing

Run analytics to generate insights and recommendations:

```bash
# Run analytics analysis
make run-analytics

# Generate recommendations
make run-recommendations
```

### Step 6: Backend Services

Start the API service to expose data through REST endpoints:

```bash
# Start API service (runs on port 8080)
make run-api

# Test API health in another terminal
make api-health
make api-summary
```

### Step 7: Observability Service

Start the observability service for metrics collection:

```bash
# Start observability service (runs on port 9090)
make run-observability

# Verify metrics endpoint
curl http://localhost:9090/metrics
```

### Step 8: Frontend Development

Install dependencies and start the React development server:

```bash
# Install frontend dependencies
make install-frontend

# Start development server (runs on port 5173)
make run-frontend
```

### Step 9: Access Application

Open your browser and navigate to:

- **Frontend Application**: http://localhost:5173
- **Grafana Dashboards**: http://localhost:3000 (admin/admin123)
- **API Health Check**: http://localhost:8080/health
- **Cost Summary API**: http://localhost:8080/cost/summary
- **Observability Metrics**: http://localhost:9090/metrics

## Grafana Dashboard Configuration

### Dashboard Panels and Queries

**1. Total Cost Overview Panel:**
```sql
SELECT 
    DATE_TRUNC('day', usage_date) as time,
    SUM(unblended_cost) as total_cost
FROM cost_data 
WHERE usage_date >= NOW() - INTERVAL '30 days'
GROUP BY DATE_TRUNC('day', usage_date)
ORDER BY time;
```

**2. Service Cost Breakdown Panel:**
```sql
SELECT 
    service_name,
    SUM(unblended_cost) as cost,
    COUNT(*) as usage_count
FROM cost_data 
WHERE usage_date >= NOW() - INTERVAL '7 days'
GROUP BY service_name
ORDER BY cost DESC
LIMIT 10;
```

**3. Cost Spikes Alert Panel:**
```sql
SELECT 
    detected_date as time,
    service_name,
    spike_cost,
    baseline_cost,
    severity
FROM cost_spikes 
WHERE detected_date >= NOW() - INTERVAL '24 hours'
ORDER BY detected_date DESC;
```

**4. Recommendations Panel:**
```sql
SELECT 
    created_at as time,
    service_name,
    title,
    potential_savings,
    priority
FROM recommendations 
WHERE status = 'active'
ORDER BY potential_savings DESC
LIMIT 5;
```

### Setting Up Alerts

**1. Cost Spike Alert:**
- **Query**: Cost increase > 50% from baseline
- **Condition**: `spike_multiplier > 1.5`
- **Frequency**: Every 5 minutes
- **Notification**: Slack/Email

**2. High Cost Service Alert:**
- **Query**: Service cost > $1000/day
- **Condition**: `daily_cost > 1000`
- **Frequency**: Daily at 9 AM
- **Notification**: Email to FinOps team

**3. Recommendation Alert:**
- **Query**: New high-priority recommendations
- **Condition**: `priority = 'high' AND created_at > NOW() - INTERVAL '1 hour'`
- **Frequency**: Hourly
- **Notification**: Slack channel

### Custom Dashboard Creation

**Create a New Dashboard:**

1. Go to **Dashboards > New Dashboard**
2. Click **Add Panel**
3. Select **PostgreSQL** as data source
4. Write your SQL query
5. Configure visualization type (Graph, Table, Stat, etc.)
6. Set panel title and description
7. Save the dashboard

**Example Custom Panel - Monthly Savings:**
```sql
SELECT 
    DATE_TRUNC('month', created_at) as month,
    SUM(potential_savings) as total_savings,
    COUNT(*) as recommendations_count
FROM recommendations 
WHERE status = 'implemented'
GROUP BY DATE_TRUNC('month', created_at)
ORDER BY month;
```

### Grafana Variables and Templating

**Create Dashboard Variables:**

1. Go to **Dashboard Settings > Variables**
2. Add new variable:
   - **Name**: `service_filter`
   - **Type**: Query
   - **Query**: `SELECT DISTINCT service_name FROM cost_data ORDER BY service_name`
3. Use in panels: `WHERE service_name = '$service_filter'`

**Time Range Variables:**
- Use Grafana's built-in `$__timeFrom()` and `$__timeTo()` functions
- Example: `WHERE usage_date BETWEEN $__timeFrom() AND $__timeTo()`

## Running Backend Services

### Individual Service Commands

```bash
# Ingestion Service
cd backend/ingestion && go run .

# Analytics Service
cd backend/analytics && go run . analyze

# API Service
cd backend/api && go run .

# Recommendations Service
cd backend/recommendations && go run . -generate

# Forecasting Service (Python)
cd forecasting && python -m forecasting.main

# Automation Service
cd backend/autoscaler && go run . -server

# Observability Service
cd backend/observability && go run . -server
```

### Service Health Checks

```bash
# API Service Health
curl http://localhost:8080/health

# Forecasting Service Health
curl http://localhost:8000/health

# Observability Service Health
curl http://localhost:9090/health
```

## Running Frontend

### Development Mode

```bash
cd frontend

# Install dependencies
npm install

# Start development server with hot reload
npm run dev

# Access at http://localhost:3000
```

### Production Build

```bash
cd frontend

# Create production build
npm run build

# Preview production build
npm run preview

# Type checking
npm run type-check

# Linting
npm run lint
```

## Deploying Backend

### AWS EC2 Deployment

**1. Prepare EC2 Instance:**

```bash
# Launch EC2 instance (Amazon Linux 2)
# Install Docker
sudo yum update -y
sudo yum install -y docker
sudo systemctl start docker
sudo systemctl enable docker
sudo usermod -a -G docker ec2-user

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/latest/download/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose
```

**2. Deploy Application:**

```bash
# Clone repository
git clone https://github.com/your-org/cloudcost.git
cd cloudcost

# Set environment variables
cp .env.example .env
# Edit .env with production values

# Start services
docker-compose up -d postgres
make generate-data
make run-ingestion
make run-api
```

### Container Deployment

**Docker Build:**

```bash
# Build Go services
cd backend/api
docker build -t cloudcost-api .

cd ../analytics
docker build -t cloudcost-analytics .

# Build Python forecasting service
cd ../../forecasting
docker build -t cloudcost-forecasting .
```

**Docker Compose Production:**

```yaml
version: '3.8'
services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
      POSTGRES_DB: ${POSTGRES_DB}
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

  api:
    image: cloudcost-api
    environment:
      POSTGRES_HOST: postgres
      POSTGRES_PORT: 5432
    ports:
      - "8080:8080"
    depends_on:
      - postgres

  forecasting:
    image: cloudcost-forecasting
    environment:
      DATABASE_URL: postgresql://user:pass@postgres:5432/cost_optimizer
    ports:
      - "8000:8000"
    depends_on:
      - postgres

volumes:
  postgres_data:
```

### AWS RDS Database Setup

**1. Create RDS Instance:**

```bash
# Using AWS CLI
aws rds create-db-instance \
    --db-instance-identifier cloudcost-postgres \
    --db-instance-class db.t3.micro \
    --engine postgres \
    --engine-version 15.4 \
    --master-username cost_admin \
    --master-user-password your_secure_password \
    --allocated-storage 20 \
    --vpc-security-group-ids sg-xxxxxxxxx \
    --db-subnet-group-name your-subnet-group
```

**2. Update Environment Variables:**

```bash
# Update .env for RDS connection
POSTGRES_HOST=cloudcost-postgres.xxxxxxxxx.us-east-1.rds.amazonaws.com
POSTGRES_PORT=5432
POSTGRES_USER=cost_admin
POSTGRES_PASSWORD=your_secure_password
POSTGRES_DB=cost_optimizer
```

## Deploying Frontend

### AWS S3 + CloudFront Deployment

**1. Build Production Assets:**

```bash
cd frontend
npm run build
```

**2. Create S3 Bucket:**

```bash
# Create S3 bucket for static hosting
aws s3 mb s3://cloudcost-frontend-your-suffix

# Configure bucket for static website hosting
aws s3 website s3://cloudcost-frontend-your-suffix \
    --index-document index.html \
    --error-document index.html
```

**3. Deploy to S3:**

```bash
# Sync build files to S3
aws s3 sync dist/ s3://cloudcost-frontend-your-suffix/ \
    --delete \
    --cache-control "public, max-age=31536000" \
    --exclude "*.html" \
    --exclude "service-worker.js"

# Upload HTML files with shorter cache
aws s3 sync dist/ s3://cloudcost-frontend-your-suffix/ \
    --delete \
    --cache-control "public, max-age=0, must-revalidate" \
    --include "*.html" \
    --include "service-worker.js"
```

**4. Create CloudFront Distribution:**

```bash
# Create CloudFront distribution (use AWS Console or CLI)
aws cloudfront create-distribution \
    --distribution-config file://cloudfront-config.json
```

### Netlify Deployment

**1. Build Configuration:**

Create `netlify.toml`:

```toml
[build]
  publish = "frontend/dist"
  command = "cd frontend && npm run build"

[[redirects]]
  from = "/*"
  to = "/index.html"
  status = 200

[build.environment]
  VITE_API_BASE_URL = "https://api.cloudcost.your-domain.com"
```

**2. Deploy:**

```bash
# Install Netlify CLI
npm install -g netlify-cli

# Deploy to Netlify
cd frontend
netlify deploy --prod --dir=dist
```

## Common Issues and Fixes

### Database Connection Issues

**Problem**: Cannot connect to PostgreSQL

**Solutions**:
```bash
# Check if PostgreSQL is running
docker ps | grep postgres

# Restart PostgreSQL container
make docker-down
make docker-up

# Check database logs
make docker-logs

# Verify connection parameters
make db-connect
```

### Port Conflicts

**Problem**: Port already in use errors

**Solutions**:
```bash
# Check what's using the port
lsof -i :8080
lsof -i :3000
lsof -i :5433

# Kill processes using the ports
kill -9 $(lsof -t -i:8080)

# Use different ports in .env file
API_PORT=8081
POSTGRES_PORT=5434
```

### Frontend Build Issues

**Problem**: TypeScript compilation errors

**Solutions**:
```bash
# Clear node_modules and reinstall
cd frontend
rm -rf node_modules package-lock.json
npm install

# Run type checking
npm run type-check

# Fix linting issues
npm run lint --fix
```

### AWS Permissions Issues

**Problem**: Access denied when accessing S3

**Solutions**:
```bash
# Verify AWS credentials
aws sts get-caller-identity

# Check IAM permissions
aws iam get-user-policy --user-name your-user --policy-name CloudCostPolicy

# Test S3 access
aws s3 ls s3://your-bucket-name/
```

### Memory Issues with Large Data

**Problem**: Out of memory errors during data processing

**Solutions**:
```bash
# Increase Docker memory limits
# Edit Docker Desktop settings to allocate more memory

# Process smaller data chunks
python scripts/generate_cur_data.py --days 1 --records-per-day 10

# Monitor memory usage
docker stats
```

### Service Discovery Issues

**Problem**: Services cannot communicate

**Solutions**:
```bash
# Check service health
make api-health

# Verify network connectivity
docker network ls
docker network inspect cloudcost_default

# Check service logs
docker-compose logs api
docker-compose logs postgres
```

## Production Deployment Checklist

### Security
- [ ] Environment variables configured securely
- [ ] Database passwords are strong and unique
- [ ] AWS IAM roles follow least-privilege principle
- [ ] HTTPS enabled for all external endpoints
- [ ] Security groups restrict access appropriately

### Performance
- [ ] Database indexes created for common queries
- [ ] CDN configured for frontend assets
- [ ] API response caching implemented
- [ ] Database connection pooling configured
- [ ] Load balancing configured for high availability

### Monitoring
- [ ] Health check endpoints responding correctly
- [ ] Application logs configured and accessible
- [ ] Database monitoring enabled
- [ ] Alert thresholds configured
- [ ] Backup procedures tested

### Scalability
- [ ] Auto-scaling policies configured
- [ ] Database read replicas configured if needed
- [ ] Container resource limits set appropriately
- [ ] Load testing completed
- [ ] Disaster recovery procedures documented
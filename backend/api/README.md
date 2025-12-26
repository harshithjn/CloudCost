# CloudCost API Service

The API service provides HTTP endpoints for triggering data ingestion and querying cost analytics. It supports both S3-based and local file ingestion with comprehensive cost analysis APIs.

## Features

- **HTTP API**: RESTful endpoints for ingestion and analytics
- **S3 Integration**: Direct ingestion from S3 using DuckDB httpfs
- **Local File Support**: Process local Parquet files for development
- **Job Tracking**: Monitor ingestion job status and progress
- **Cost Analytics**: Query cost summaries and daily breakdowns
- **Health Monitoring**: Health check endpoint for service monitoring
- **CORS Support**: Cross-origin requests for frontend integration

## API Endpoints

### Health & Status

#### `GET /health`
Health check endpoint with service status.

**Response:**
```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "timestamp": "2025-12-26T13:00:00Z",
    "version": "1.0.0",
    "database": {
      "connected": true,
      "status": "Connected"
    },
    "services": {
      "duckdb": true,
      "postgresql": true
    }
  }
}
```

### Ingestion

#### `POST /ingest`
Trigger data ingestion from S3 or local files.

**Request:**
```json
{
  "source": "s3",  // "s3" or "local"
  "file_path": "s3://bucket/path/*.parquet",
  "force_rerun": false
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "job_id": "uuid-here",
    "status": "completed",
    "message": "Successfully processed 150 records from S3",
    "records_processed": 150,
    "records_inserted": 150,
    "processing_time_ms": 2500,
    "started_at": "2025-12-26T13:00:00Z",
    "completed_at": "2025-12-26T13:00:02Z"
  }
}
```

#### `GET /jobs`
List recent ingestion jobs.

**Query Parameters:**
- `limit`: Number of jobs to return (default: 10, max: 100)

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "job_id": "uuid-here",
      "status": "completed",
      "source_file": "s3://bucket/path/*.parquet",
      "records_processed": 150,
      "records_inserted": 150,
      "processing_time_ms": 2500,
      "started_at": "2025-12-26T13:00:00Z",
      "completed_at": "2025-12-26T13:00:02Z"
    }
  ]
}
```

#### `GET /jobs/{job_id}`
Get specific job status.

**Response:**
```json
{
  "success": true,
  "data": {
    "job_id": "uuid-here",
    "status": "completed",
    "source_file": "s3://bucket/path/*.parquet",
    "records_processed": 150,
    "records_inserted": 150,
    "processing_time_ms": 2500,
    "error_message": "",
    "started_at": "2025-12-26T13:00:00Z",
    "completed_at": "2025-12-26T13:00:02Z"
  }
}
```

### Cost Analytics

#### `GET /cost/summary`
Get comprehensive cost summary with service breakdowns.

**Query Parameters:**
- `start_date`: Start date (YYYY-MM-DD, default: 30 days ago)
- `end_date`: End date (YYYY-MM-DD, default: today)
- `services`: Comma-separated service names to filter

**Response:**
```json
{
  "success": true,
  "data": {
    "summary": {
      "total_cost": 89.04,
      "services_used": 12,
      "date_range": {
        "start_date": "2025-11-26T00:00:00Z",
        "end_date": "2025-12-26T00:00:00Z"
      }
    },
    "daily_costs": [
      {
        "date": "2025-12-25T00:00:00Z",
        "service": "AmazonElastiCache",
        "total_cost": 10.46,
        "total_usage_amount": 24.0,
        "record_count": 5,
        "avg_cost_per_unit": 0.436
      }
    ],
    "service_costs": [
      {
        "service": "AmazonElastiCache",
        "total_cost": 37.97,
        "percentage": 42.6,
        "days_active": 7,
        "avg_daily_cost": 5.42
      }
    ]
  }
}
```

#### `GET /cost/daily`
Get daily cost breakdown with top services per day.

**Query Parameters:**
- `start_date`: Start date (YYYY-MM-DD, default: 30 days ago)
- `end_date`: End date (YYYY-MM-DD, default: today)
- `limit`: Number of days to return (default: 30, max: 365)

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "date": "2025-12-25T00:00:00Z",
      "total_cost": 15.23,
      "service_count": 8,
      "top_services": [
        {
          "service": "AmazonElastiCache",
          "cost": 10.46
        },
        {
          "service": "AmazonEBS",
          "cost": 2.37
        }
      ]
    }
  ]
}
```

## Configuration

Set these environment variables:

```bash
# Server Configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# Database Configuration
POSTGRES_HOST=localhost
POSTGRES_PORT=5433
POSTGRES_DB=cost_optimizer
POSTGRES_USER=cost_admin
POSTGRES_PASSWORD=cost_pass

# AWS Configuration (for S3 ingestion)
AWS_ACCESS_KEY_ID=your-access-key
AWS_SECRET_ACCESS_KEY=your-secret-key
AWS_REGION=ap-south-1
CUR_BUCKET_NAME=your-bucket-name
PARQUET_PATH=cur/2025/01/*.parquet
```

## Usage

### Development

1. **Start PostgreSQL**:
   ```bash
   docker-compose up -d postgres
   ```

2. **Start API Server**:
   ```bash
   cd backend/api
   go run .
   ```

3. **Test API**:
   ```bash
   ./test_api.sh
   ```

### Manual Testing

```bash
# Health check
curl http://localhost:8080/health | jq

# Trigger local ingestion
curl -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{"source": "local", "file_path": "sample_cur.parquet"}' | jq

# Get cost summary
curl "http://localhost:8080/cost/summary?start_date=2025-12-01&end_date=2025-12-31" | jq

# Get daily costs
curl "http://localhost:8080/cost/daily?limit=7" | jq

# List jobs
curl http://localhost:8080/jobs | jq
```

### S3 Ingestion

```bash
# Trigger S3 ingestion (requires AWS credentials)
curl -X POST http://localhost:8080/ingest \
  -H "Content-Type: application/json" \
  -d '{
    "source": "s3",
    "file_path": "s3://your-bucket/cur/2025/01/*.parquet"
  }' | jq
```

## Error Handling

The API returns consistent error responses:

```json
{
  "success": false,
  "error": "Error message here"
}
```

Common HTTP status codes:
- `200`: Success
- `400`: Bad Request (invalid parameters)
- `404`: Not Found (invalid endpoint or resource)
- `405`: Method Not Allowed
- `500`: Internal Server Error
- `503`: Service Unavailable (database connection issues)

## Performance

- **Concurrent Requests**: Handles multiple simultaneous requests
- **Timeouts**: 30-second read/write timeouts, 60-second idle timeout
- **Memory**: Efficient streaming processing with DuckDB
- **Database**: Connection pooling and prepared statements

## Security

- **CORS**: Configurable cross-origin request handling
- **Input Validation**: Request parameter validation
- **Error Handling**: Secure error messages without sensitive data
- **Credentials**: Environment-based AWS credential management

## Monitoring

- Health check endpoint for load balancer integration
- Structured logging with request tracking
- Job status tracking for ingestion monitoring
- Database connectivity monitoring

## Next Steps (Phase 4)

- Cost spike detection endpoints
- Service trend analysis APIs
- Resource-level cost queries
- Alerting and notification webhooks
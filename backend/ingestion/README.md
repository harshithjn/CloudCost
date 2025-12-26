# CloudCost Ingestion Service

The ingestion service is responsible for processing AWS Cost & Usage Report (CUR) data from Parquet files and storing aggregated results in PostgreSQL.

## Features

- **DuckDB Analytics**: Uses embedded DuckDB for efficient Parquet processing
- **PostgreSQL Storage**: Stores aggregated cost summaries and resource-level data
- **Job Tracking**: Tracks ingestion jobs with status and metrics
- **Error Handling**: Graceful error handling with detailed logging
- **Configuration**: Environment-based configuration with sensible defaults

## Architecture

```
Parquet Files → DuckDB (Analytics) → PostgreSQL (Storage)
```

## Data Flow

1. **Read**: DuckDB reads Parquet files (local or S3)
2. **Analyze**: Aggregates cost data by date, service, and resource
3. **Store**: Inserts results into PostgreSQL tables
4. **Track**: Records job status and metrics

## Database Schema

### Tables

- `daily_cost_summary`: Daily cost aggregations by service
- `resource_costs`: Resource-level cost tracking
- `ingestion_jobs`: Job tracking and status

### Key Indexes

- Date-based indexes for time-series queries
- Service-based indexes for filtering
- Cost-based indexes for ranking

## Configuration

Set these environment variables:

```bash
# Database
POSTGRES_HOST=localhost
POSTGRES_PORT=5433
POSTGRES_DB=cost_optimizer
POSTGRES_USER=cost_admin
POSTGRES_PASSWORD=cost_pass

# S3 (for Phase 3)
CUR_BUCKET_NAME=your-bucket-name
AWS_ACCESS_KEY_ID=your-access-key
AWS_SECRET_ACCESS_KEY=your-secret-key
AWS_REGION=ap-south-1
```

## Usage

### Local Development

1. **Start PostgreSQL**:
   ```bash
   docker-compose up -d postgres
   ```

2. **Generate Sample Data**:
   ```bash
   python ../../scripts/generate_cur_data.py --days 7 --records-per-day 50
   cp ../../sample_cur.parquet .
   ```

3. **Run Ingestion**:
   ```bash
   go run .
   ```

4. **Run Tests**:
   ```bash
   ./test_ingestion.sh
   ```

### Production

1. **Build Binary**:
   ```bash
   go build -o ingestion .
   ```

2. **Run with Environment**:
   ```bash
   export POSTGRES_PASSWORD=your-password
   export CUR_BUCKET_NAME=your-bucket
   ./ingestion
   ```

## Output

The service provides detailed logging:

```
🚀 Starting CloudCost Ingestion Service
📋 Configuration loaded - DB: localhost:5433, Bucket: your-bucket
✅ PostgreSQL connection established
✅ DuckDB extensions loaded successfully
📊 Analyzed 82 daily cost summaries from sample_cur.parquet
🔍 Analyzed 194 resource cost records from sample_cur.parquet
✅ Processed 82 daily summaries and 194 resource records

📊 === INGESTION SUMMARY ===
💰 Total Cost (30 days): $91.61
🏷️  Services Used: 12
📅 Records: 82 daily summaries
✅ Ingestion completed successfully!
```

## Data Verification

Query the results:

```sql
-- Daily cost summary
SELECT usage_date, service_name, total_cost 
FROM daily_cost_summary 
ORDER BY total_cost DESC 
LIMIT 10;

-- Service totals
SELECT service_name, SUM(total_cost) as total_cost 
FROM daily_cost_summary 
GROUP BY service_name 
ORDER BY total_cost DESC;

-- Job status
SELECT job_id, status, records_processed, processing_time_seconds 
FROM ingestion_jobs 
ORDER BY started_at DESC;
```

## Performance

- **DuckDB**: Columnar processing for fast Parquet analytics
- **Batch Inserts**: Efficient PostgreSQL insertions
- **Indexes**: Optimized for time-series and cost queries
- **Memory**: Low memory footprint with streaming processing

## Error Handling

- Database connection failures are logged and retried
- Malformed Parquet data is skipped with warnings
- Job status is tracked for monitoring and debugging
- Detailed error messages for troubleshooting

## Next Steps (Phase 3)

- S3 direct access using DuckDB httpfs
- HTTP API endpoints for triggering ingestion
- Real-time ingestion scheduling
- Cost spike detection during ingestion
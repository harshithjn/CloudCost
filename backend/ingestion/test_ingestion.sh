#!/bin/bash

# Test script for CloudCost ingestion service
echo "🧪 Testing CloudCost Ingestion Service"

# Check if PostgreSQL is running
echo "📋 Checking PostgreSQL connection..."
docker exec cost-postgres psql -U cost_admin -d cost_optimizer -c "SELECT version();" > /dev/null 2>&1
if [ $? -eq 0 ]; then
    echo "✅ PostgreSQL is running"
else
    echo "❌ PostgreSQL is not running. Please start it with: docker-compose up -d postgres"
    exit 1
fi

# Check if sample data exists
if [ ! -f "sample_cur.parquet" ]; then
    echo "📁 Generating sample data..."
    python ../../scripts/generate_cur_data.py --days 5 --records-per-day 30
    if [ $? -ne 0 ]; then
        echo "❌ Failed to generate sample data"
        exit 1
    fi
fi

# Run ingestion
echo "🔄 Running ingestion service..."
go run . 2>&1 | tee ingestion_test.log

# Verify data was inserted
echo "🔍 Verifying data insertion..."
DAILY_COUNT=$(docker exec cost-postgres psql -U cost_admin -d cost_optimizer -t -c "SELECT COUNT(*) FROM daily_cost_summary;" | tr -d ' ')
RESOURCE_COUNT=$(docker exec cost-postgres psql -U cost_admin -d cost_optimizer -t -c "SELECT COUNT(*) FROM resource_costs;" | tr -d ' ')

echo "📊 Daily summaries: $DAILY_COUNT"
echo "🔍 Resource costs: $RESOURCE_COUNT"

if [ "$DAILY_COUNT" -gt 0 ] && [ "$RESOURCE_COUNT" -gt 0 ]; then
    echo "✅ Ingestion test passed!"
    
    # Show sample data
    echo "📈 Sample daily costs:"
    docker exec cost-postgres psql -U cost_admin -d cost_optimizer -c "
        SELECT usage_date, service_name, ROUND(total_cost::numeric, 2) as cost 
        FROM daily_cost_summary 
        ORDER BY total_cost DESC 
        LIMIT 5;
    "
    
    echo "🏷️ Service totals:"
    docker exec cost-postgres psql -U cost_admin -d cost_optimizer -c "
        SELECT service_name, ROUND(SUM(total_cost)::numeric, 2) as total_cost 
        FROM daily_cost_summary 
        GROUP BY service_name 
        ORDER BY total_cost DESC 
        LIMIT 5;
    "
else
    echo "❌ Ingestion test failed - no data found"
    exit 1
fi

echo "🎉 All tests passed!"
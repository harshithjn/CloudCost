#!/bin/bash

# Test script for CloudCost API service
echo "🧪 Testing CloudCost API Service"

API_URL="http://localhost:8080"

# Function to test API endpoint
test_endpoint() {
    local method=$1
    local endpoint=$2
    local data=$3
    local expected_status=$4
    
    echo "🔍 Testing $method $endpoint"
    
    if [ -n "$data" ]; then
        response=$(curl -s -w "\n%{http_code}" -X $method \
            -H "Content-Type: application/json" \
            -d "$data" \
            "$API_URL$endpoint")
    else
        response=$(curl -s -w "\n%{http_code}" -X $method "$API_URL$endpoint")
    fi
    
    # Extract status code (last line)
    status_code=$(echo "$response" | tail -n1)
    # Extract response body (all but last line)
    body=$(echo "$response" | head -n -1)
    
    if [ "$status_code" -eq "$expected_status" ]; then
        echo "✅ $method $endpoint - Status: $status_code"
        if [ "$method" = "GET" ] && [ -n "$body" ]; then
            echo "   Response: $(echo "$body" | jq -r '.message // .data.status // "OK"' 2>/dev/null || echo "OK")"
        fi
    else
        echo "❌ $method $endpoint - Expected: $expected_status, Got: $status_code"
        echo "   Response: $body"
        return 1
    fi
    
    echo ""
    return 0
}

# Check if API server is running
echo "📡 Checking if API server is running..."
if ! curl -s "$API_URL/health" > /dev/null; then
    echo "❌ API server is not running on $API_URL"
    echo "💡 Start the server with: go run . (in backend/api directory)"
    exit 1
fi

echo "✅ API server is running"
echo ""

# Test health endpoint
test_endpoint "GET" "/health" "" 200

# Test cost summary endpoint
test_endpoint "GET" "/cost/summary" "" 200

# Test daily costs endpoint
test_endpoint "GET" "/cost/daily" "" 200

# Test jobs endpoint
test_endpoint "GET" "/jobs" "" 200

# Test ingestion endpoint with local file
echo "🔍 Testing ingestion with local file..."
if [ -f "sample_cur.parquet" ]; then
    ingest_data='{"source": "local", "file_path": "sample_cur.parquet"}'
    test_endpoint "POST" "/ingest" "$ingest_data" 200
else
    echo "⚠️ No sample_cur.parquet file found, skipping local ingestion test"
fi

# Test ingestion endpoint with S3 (will likely fail without credentials)
echo "🔍 Testing S3 ingestion (may fail without AWS credentials)..."
s3_ingest_data='{"source": "s3", "file_path": "s3://cloud-cost-cur-data-harshith/cur/2025/01/*.parquet"}'
# Don't fail the test if S3 ingestion fails (expected without credentials)
curl -s -X POST \
    -H "Content-Type: application/json" \
    -d "$s3_ingest_data" \
    "$API_URL/ingest" > /dev/null
echo "   S3 ingestion test completed (may have failed without credentials)"
echo ""

# Test with query parameters
echo "🔍 Testing endpoints with query parameters..."
test_endpoint "GET" "/cost/summary?start_date=2025-12-01&end_date=2025-12-31" "" 200
test_endpoint "GET" "/cost/daily?limit=7" "" 200
test_endpoint "GET" "/jobs?limit=5" "" 200

# Test invalid endpoints
echo "🔍 Testing error handling..."
test_endpoint "GET" "/invalid-endpoint" "" 404
test_endpoint "POST" "/health" "" 405

echo "🎉 API testing completed!"
echo ""
echo "📊 Try these manual tests:"
echo "   curl $API_URL/health | jq"
echo "   curl $API_URL/cost/summary | jq"
echo "   curl $API_URL/cost/daily | jq"
echo "   curl $API_URL/jobs | jq"
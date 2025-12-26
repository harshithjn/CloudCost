#!/usr/bin/env python3
"""
Upload sample CUR data to S3 for testing S3-based ingestion.
This script uploads the generated Parquet file to the configured S3 bucket.
"""

import boto3
import os
import sys
from datetime import datetime

def upload_to_s3():
    """Upload sample CUR data to S3."""
    
    # Configuration
    bucket_name = os.getenv('CUR_BUCKET_NAME', 'cloud-cost-cur-data-harshith')
    aws_region = os.getenv('AWS_REGION', 'ap-south-1')
    local_file = 'sample_cur.parquet'
    
    # Generate S3 key with current date
    current_date = datetime.now()
    s3_key = f"cur/{current_date.year}/{current_date.month:02d}/sample_cur_{current_date.strftime('%Y%m%d_%H%M%S')}.parquet"
    
    # Check if local file exists
    if not os.path.exists(local_file):
        print(f"❌ Local file not found: {local_file}")
        print("💡 Run 'make generate-data' first to create sample data")
        return False
    
    try:
        # Initialize S3 client
        s3_client = boto3.client('s3', region_name=aws_region)
        
        print(f"📤 Uploading {local_file} to s3://{bucket_name}/{s3_key}")
        
        # Upload file
        s3_client.upload_file(local_file, bucket_name, s3_key)
        
        print(f"✅ Successfully uploaded to S3")
        print(f"📍 S3 Location: s3://{bucket_name}/{s3_key}")
        print(f"🔗 S3 Path for API: s3://{bucket_name}/cur/{current_date.year}/{current_date.month:02d}/*.parquet")
        
        # Test S3 ingestion command
        api_command = f'''curl -X POST http://localhost:8080/ingest \\
  -H "Content-Type: application/json" \\
  -d '{{"source": "s3", "file_path": "s3://{bucket_name}/cur/{current_date.year}/{current_date.month:02d}/*.parquet"}}'
'''
        
        print(f"\n💡 Test S3 ingestion with:")
        print(api_command)
        
        return True
        
    except Exception as e:
        print(f"❌ Failed to upload to S3: {e}")
        print("💡 Make sure AWS credentials are configured:")
        print("   export AWS_ACCESS_KEY_ID=your-access-key")
        print("   export AWS_SECRET_ACCESS_KEY=your-secret-key")
        print("   export AWS_REGION=ap-south-1")
        return False

def main():
    print("📤 CloudCost S3 Upload Utility")
    print("=" * 40)
    
    # Check AWS credentials
    if not os.getenv('AWS_ACCESS_KEY_ID') or not os.getenv('AWS_SECRET_ACCESS_KEY'):
        print("⚠️  AWS credentials not found in environment variables")
        print("💡 Set AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY")
        print("💡 Or configure AWS CLI with 'aws configure'")
        print()
    
    success = upload_to_s3()
    
    if success:
        print("\n🎉 Upload completed successfully!")
        print("🚀 You can now test S3-based ingestion via the API")
    else:
        print("\n❌ Upload failed")
        sys.exit(1)

if __name__ == "__main__":
    main()
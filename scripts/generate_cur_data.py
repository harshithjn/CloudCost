#!/usr/bin/env python3
"""
Generate realistic AWS Cost & Usage Report (CUR) data in Parquet format.
This script creates synthetic data that matches the structure of actual CUR files.
"""

import pandas as pd
import numpy as np
from datetime import datetime, timedelta
import argparse
import os

def generate_cur_data(days=30, records_per_day=100, output_file="sample_cur.parquet"):
    """Generate synthetic CUR data with realistic AWS service usage patterns."""
    
    # AWS services with realistic cost patterns
    services = [
        "AmazonEC2", "AmazonS3", "AmazonRDS", "AmazonCloudFront", 
        "AmazonVPC", "AmazonRoute53", "AmazonCloudWatch", "AWSLambda",
        "AmazonEBS", "AmazonElastiCache", "AmazonRedshift", "AmazonSNS"
    ]
    
    # Service-specific cost ranges (min, max)
    service_costs = {
        "AmazonEC2": (0.05, 5.0),
        "AmazonS3": (0.001, 0.5),
        "AmazonRDS": (0.1, 3.0),
        "AmazonCloudFront": (0.01, 0.2),
        "AmazonVPC": (0.005, 0.1),
        "AmazonRoute53": (0.01, 0.05),
        "AmazonCloudWatch": (0.001, 0.1),
        "AWSLambda": (0.0001, 0.01),
        "AmazonEBS": (0.01, 1.0),
        "AmazonElastiCache": (0.05, 2.0),
        "AmazonRedshift": (0.25, 10.0),
        "AmazonSNS": (0.0001, 0.01)
    }
    
    # Generate resource IDs for different services
    ec2_instances = [f"i-{np.random.randint(100000000, 999999999):09x}" for _ in range(15)]
    rds_instances = [f"db-{np.random.choice(['prod', 'staging', 'dev'])}-{i:02d}" for i in range(5)]
    s3_buckets = [f"bucket-{np.random.choice(['data', 'logs', 'backup'])}-{i:02d}" for i in range(8)]
    
    resource_mapping = {
        "AmazonEC2": ec2_instances,
        "AmazonRDS": rds_instances,
        "AmazonS3": s3_buckets,
        "AmazonEBS": [f"vol-{np.random.randint(100000000, 999999999):09x}" for _ in range(10)]
    }
    
    # Usage types for different services
    usage_types = {
        "AmazonEC2": ["BoxUsage:t3.medium", "BoxUsage:t3.large", "BoxUsage:m5.xlarge"],
        "AmazonS3": ["TimedStorage-ByteHrs", "Requests-Tier1", "DataTransfer-Out-Bytes"],
        "AmazonRDS": ["InstanceUsage:db.t3.micro", "InstanceUsage:db.t3.small"],
        "AmazonEBS": ["EBS:VolumeUsage.gp2", "EBS:VolumeUsage.gp3"]
    }
    
    rows = []
    start_date = datetime.now() - timedelta(days=days)
    
    print(f"Generating {days} days of CUR data with ~{records_per_day} records per day...")
    
    for day in range(days):
        current_date = start_date + timedelta(days=day)
        
        # Weekend cost reduction (less usage)
        weekend_factor = 0.7 if current_date.weekday() >= 5 else 1.0
        daily_records = int(records_per_day * weekend_factor)
        
        for _ in range(daily_records):
            service = np.random.choice(services)
            cost_range = service_costs.get(service, (0.01, 1.0))
            
            # Generate cost with some services having higher probability of higher costs
            if service in ["AmazonEC2", "AmazonRDS", "AmazonRedshift"]:
                cost = np.random.lognormal(np.log(cost_range[0] * 2), 0.8)
                cost = min(cost, cost_range[1])
            else:
                cost = np.random.uniform(cost_range[0], cost_range[1])
            
            # Get resource ID based on service
            resource_id = ""
            if service in resource_mapping:
                resource_id = np.random.choice(resource_mapping[service])
            
            # Get usage type
            usage_type = usage_types.get(service, ["General"])[0]
            if service in usage_types:
                usage_type = np.random.choice(usage_types[service])
            
            row = {
                "identity_line_item_id": f"line-{np.random.randint(1000000000, 9999999999)}",
                "bill_billing_period_start_date": current_date.replace(day=1),
                "line_item_usage_start_date": current_date,
                "line_item_usage_end_date": current_date + timedelta(hours=1),
                "line_item_product_code": service,
                "line_item_usage_type": usage_type,
                "line_item_operation": "RunInstances" if service == "AmazonEC2" else "Standard",
                "line_item_availability_zone": np.random.choice(["ap-south-1a", "ap-south-1b", "ap-south-1c"]),
                "line_item_resource_id": resource_id,
                "line_item_usage_amount": round(np.random.uniform(0.1, 10.0), 6),
                "line_item_unblended_rate": round(cost / max(1, np.random.uniform(0.5, 2.0)), 6),
                "line_item_unblended_cost": round(cost, 4),
                "line_item_blended_rate": round(cost / max(1, np.random.uniform(0.5, 2.0)), 6),
                "line_item_blended_cost": round(cost * np.random.uniform(0.95, 1.05), 4),
                "pricing_currency": "USD",
                "pricing_unit": np.random.choice(["Hrs", "GB", "Requests", "GB-Mo"]),
                "product_product_name": service.replace("Amazon", "Amazon ").replace("AWS", "AWS "),
                "product_region": "ap-south-1",
                "resource_tags_user_name": np.random.choice(["", "dev-team", "prod-team", "data-team"]),
                "resource_tags_user_environment": np.random.choice(["", "production", "staging", "development"]),
                "resource_tags_user_project": np.random.choice(["", "web-app", "data-pipeline", "ml-training"])
            }
            
            rows.append(row)
    
    # Create DataFrame and save as Parquet
    df = pd.DataFrame(rows)
    
    # Ensure proper data types
    df['bill_billing_period_start_date'] = pd.to_datetime(df['bill_billing_period_start_date'])
    df['line_item_usage_start_date'] = pd.to_datetime(df['line_item_usage_start_date'])
    df['line_item_usage_end_date'] = pd.to_datetime(df['line_item_usage_end_date'])
    
    # Save to Parquet
    df.to_parquet(output_file, engine="pyarrow", index=False)
    
    # Print summary statistics
    total_cost = df['line_item_unblended_cost'].sum()
    service_costs_summary = df.groupby('line_item_product_code')['line_item_unblended_cost'].sum().sort_values(ascending=False)
    
    print(f"\n✅ Generated {len(df)} records in {output_file}")
    print(f"📊 Total cost: ${total_cost:.2f}")
    print(f"📅 Date range: {df['line_item_usage_start_date'].min()} to {df['line_item_usage_start_date'].max()}")
    print(f"\n🏷️  Top services by cost:")
    for service, cost in service_costs_summary.head(5).items():
        print(f"   {service}: ${cost:.2f}")
    
    return output_file

def main():
    parser = argparse.ArgumentParser(description="Generate synthetic AWS CUR data")
    parser.add_argument("--days", type=int, default=30, help="Number of days of data to generate")
    parser.add_argument("--records-per-day", type=int, default=100, help="Average records per day")
    parser.add_argument("--output", type=str, default="sample_cur.parquet", help="Output file name")
    
    args = parser.parse_args()
    
    # Create output directory if it doesn't exist
    output_dir = os.path.dirname(args.output) if os.path.dirname(args.output) else "."
    os.makedirs(output_dir, exist_ok=True)
    
    generate_cur_data(args.days, args.records_per_day, args.output)

if __name__ == "__main__":
    main()

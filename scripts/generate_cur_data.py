import pandas as pd
import numpy as np
from datetime import datetime, timedelta

days = 30
records_per_day = 50

services = ["AmazonEC2", "AmazonS3", "AmazonRDS"]
instance_ids = [f"i-0{np.random.randint(100000)}" for _ in range(20)]

rows = []
start_date = datetime.now() - timedelta(days=days)

for day in range(days):
    date = start_date + timedelta(days=day)
    for _ in range(records_per_day):
        rows.append({
            "line_item_usage_start_date": date,
            "line_item_product_code": np.random.choice(services),
            "line_item_resource_id": np.random.choice(instance_ids),
            "line_item_unblended_cost": round(np.random.uniform(0.01, 2.5), 4),
            "pricing_unit": "Hrs"
        })

df = pd.DataFrame(rows)
df.to_parquet("sample_cur.parquet", engine="pyarrow")

print("Sample CUR data generated")

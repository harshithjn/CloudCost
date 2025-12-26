# S3 bucket for CUR data storage
resource "aws_s3_bucket" "cur_bucket" {
  bucket = var.bucket_name

  tags = {
    Name        = "CloudCost CUR Data"
    Environment = var.environment
    Project     = var.project_name
  }
}

# S3 bucket versioning
resource "aws_s3_bucket_versioning" "cur_bucket_versioning" {
  bucket = aws_s3_bucket.cur_bucket.id
  versioning_configuration {
    status = "Enabled"
  }
}

# S3 bucket server-side encryption
resource "aws_s3_bucket_server_side_encryption_configuration" "cur_bucket_encryption" {
  bucket = aws_s3_bucket.cur_bucket.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

# S3 bucket public access block
resource "aws_s3_bucket_public_access_block" "cur_bucket_pab" {
  bucket = aws_s3_bucket.cur_bucket.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# IAM policy for CloudCost application
resource "aws_iam_policy" "cloudcost_policy" {
  name        = "CloudCostPolicy"
  description = "IAM policy for CloudCost application with least privilege access"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "s3:GetObject",
          "s3:ListBucket"
        ]
        Resource = [
          aws_s3_bucket.cur_bucket.arn,
          "${aws_s3_bucket.cur_bucket.arn}/*"
        ]
      },
      {
        Effect = "Allow"
        Action = [
          "ce:GetCostAndUsage",
          "ce:GetUsageReport"
        ]
        Resource = "*"
      }
    ]
  })

  tags = {
    Name    = "CloudCost Policy"
    Project = var.project_name
  }
}

# IAM user for CloudCost application
resource "aws_iam_user" "cloudcost_user" {
  name = var.iam_user_name

  tags = {
    Name    = "CloudCost Application User"
    Project = var.project_name
  }
}

# Attach policy to user
resource "aws_iam_user_policy_attachment" "cloudcost_policy_attachment" {
  user       = aws_iam_user.cloudcost_user.name
  policy_arn = aws_iam_policy.cloudcost_policy.arn
}

# Access key for programmatic access (use with caution)
resource "aws_iam_access_key" "cloudcost_access_key" {
  user = aws_iam_user.cloudcost_user.name
}

# Outputs
output "s3_bucket_name" {
  description = "Name of the S3 bucket for CUR data"
  value       = aws_s3_bucket.cur_bucket.bucket
}

output "s3_bucket_arn" {
  description = "ARN of the S3 bucket for CUR data"
  value       = aws_s3_bucket.cur_bucket.arn
}

output "iam_user_name" {
  description = "Name of the IAM user for CloudCost application"
  value       = aws_iam_user.cloudcost_user.name
}

output "access_key_id" {
  description = "Access Key ID for CloudCost application"
  value       = aws_iam_access_key.cloudcost_access_key.id
}

output "secret_access_key" {
  description = "Secret Access Key for CloudCost application"
  value       = aws_iam_access_key.cloudcost_access_key.secret
  sensitive   = true
}

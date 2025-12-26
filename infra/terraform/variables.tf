# Variables for CloudCost Terraform configuration

variable "aws_region" {
  description = "AWS region for resources"
  type        = string
  default     = "ap-south-1"
}

variable "bucket_name" {
  description = "Name of the S3 bucket for CUR data"
  type        = string
  default     = "cloud-cost-cur-data-harshith"
}

variable "project_name" {
  description = "Name of the project"
  type        = string
  default     = "cloudcost"
}

variable "environment" {
  description = "Environment name"
  type        = string
  default     = "production"
}

variable "iam_user_name" {
  description = "Name of the IAM user for CloudCost application"
  type        = string
  default     = "cloudcost-app"
}
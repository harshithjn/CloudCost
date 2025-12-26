# CloudCost Makefile

.PHONY: help terraform-init terraform-plan terraform-apply terraform-destroy docker-up docker-down clean generate-data run-ingestion test-ingestion

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Terraform commands
terraform-init: ## Initialize Terraform
	cd infra/terraform && terraform init

terraform-plan: ## Plan Terraform changes
	cd infra/terraform && terraform plan

terraform-apply: ## Apply Terraform changes
	cd infra/terraform && terraform apply

terraform-destroy: ## Destroy Terraform resources
	cd infra/terraform && terraform destroy

# Docker commands
docker-up: ## Start local PostgreSQL
	docker-compose up -d postgres

docker-down: ## Stop local services
	docker-compose down

docker-logs: ## Show PostgreSQL logs
	docker-compose logs -f postgres

# Data commands
generate-data: ## Generate sample CUR data
	python scripts/generate_cur_data.py --days 7 --records-per-day 50
	cp sample_cur.parquet backend/ingestion/

# Development commands
run-ingestion: ## Run ingestion service
	cd backend/ingestion && go run .

test-ingestion: ## Test ingestion service
	cd backend/ingestion && ./test_ingestion.sh

build-ingestion: ## Build ingestion binary
	cd backend/ingestion && go build -o ingestion .

# Database commands
db-connect: ## Connect to PostgreSQL
	docker exec -it cost-postgres psql -U cost_admin -d cost_optimizer

db-status: ## Show database status
	@echo "📊 Database Status:"
	@docker exec cost-postgres psql -U cost_admin -d cost_optimizer -c "SELECT COUNT(*) as daily_summaries FROM daily_cost_summary;"
	@docker exec cost-postgres psql -U cost_admin -d cost_optimizer -c "SELECT COUNT(*) as resource_costs FROM resource_costs;"
	@docker exec cost-postgres psql -U cost_admin -d cost_optimizer -c "SELECT COUNT(*) as ingestion_jobs FROM ingestion_jobs;"

# Full workflow
setup: ## Complete setup (Phase 2)
	@echo "🚀 Setting up CloudCost Phase 2..."
	make docker-up
	@echo "⏳ Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo "✅ Phase 2 setup complete!"

# Cleanup
clean: ## Clean generated files
	rm -f *.parquet
	rm -f backend/ingestion/*.parquet
	rm -f backend/ingestion/ingestion
	rm -f backend/ingestion/ingestion_test.log
	rm -rf .terraform/
	docker-compose down -v
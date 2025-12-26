# CloudCost Makefile

.PHONY: help terraform-init terraform-plan terraform-apply terraform-destroy docker-up docker-down clean generate-data run-ingestion test-ingestion run-api test-api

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
	cp sample_cur.parquet backend/api/

# Development commands
run-ingestion: ## Run ingestion service
	cd backend/ingestion && go run .

test-ingestion: ## Test ingestion service
	cd backend/ingestion && ./test_ingestion.sh

build-ingestion: ## Build ingestion binary
	cd backend/ingestion && go build -o ingestion .

run-api: ## Run API service
	cd backend/api && go run .

test-api: ## Test API service
	cd backend/api && ./test_api.sh

build-api: ## Build API binary
	cd backend/api && go build -o api .

# Database commands
db-connect: ## Connect to PostgreSQL
	docker exec -it cost-postgres psql -U cost_admin -d cost_optimizer

db-status: ## Show database status
	@echo "📊 Database Status:"
	@docker exec cost-postgres psql -U cost_admin -d cost_optimizer -c "SELECT COUNT(*) as daily_summaries FROM daily_cost_summary;"
	@docker exec cost-postgres psql -U cost_admin -d cost_optimizer -c "SELECT COUNT(*) as resource_costs FROM resource_costs;"
	@docker exec cost-postgres psql -U cost_admin -d cost_optimizer -c "SELECT COUNT(*) as ingestion_jobs FROM ingestion_jobs;"

# API testing commands
api-health: ## Test API health endpoint
	curl -s http://localhost:8080/health | jq

api-summary: ## Get cost summary from API
	curl -s "http://localhost:8080/cost/summary" | jq

api-daily: ## Get daily costs from API
	curl -s "http://localhost:8080/cost/daily?limit=5" | jq

api-jobs: ## List ingestion jobs from API
	curl -s "http://localhost:8080/jobs" | jq

api-ingest: ## Trigger local ingestion via API
	curl -s -X POST http://localhost:8080/ingest -H "Content-Type: application/json" -d '{"source": "local", "file_path": "sample_cur.parquet"}' | jq

# Full workflow
setup-phase2: ## Complete Phase 2 setup
	@echo "🚀 Setting up CloudCost Phase 2..."
	make docker-up
	@echo "⏳ Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo "✅ Phase 2 setup complete!"

setup-phase3: ## Complete Phase 3 setup
	@echo "🚀 Setting up CloudCost Phase 3..."
	make docker-up
	@echo "⏳ Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo "🌐 Starting API service..."
	@echo "💡 Run 'make run-api' in another terminal to start the API server"
	@echo "💡 Then run 'make test-api' to test all endpoints"
	@echo "✅ Phase 3 setup complete!"

# Cleanup
clean: ## Clean generated files
	rm -f *.parquet
	rm -f backend/ingestion/*.parquet
	rm -f backend/api/*.parquet
	rm -f backend/ingestion/ingestion
	rm -f backend/api/api
	rm -f backend/ingestion/ingestion_test.log
	rm -f backend/api/api_test.log
	rm -rf .terraform/
	docker-compose down -v
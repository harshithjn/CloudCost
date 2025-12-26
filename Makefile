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
docker-up: ## Start local PostgreSQL and Grafana
	docker-compose up -d

docker-down: ## Stop local services
	docker-compose down

docker-logs: ## Show PostgreSQL logs
	docker-compose logs -f postgres

grafana-logs: ## Show Grafana logs
	docker-compose logs -f grafana

grafana-status: ## Check Grafana status
	@echo "🔍 Grafana Status:"
	@curl -s http://localhost:3000/api/health | jq || echo "Grafana not responding"
	@echo "📊 Access Grafana at: http://localhost:3000 (admin/admin123)"

grafana-import-dashboards: ## Import CloudCost dashboards to Grafana
	@echo "📊 Importing CloudCost dashboards..."
	@echo "Dashboards are automatically provisioned from ./grafana/dashboards/"
	@echo "Access them at: http://localhost:3000/dashboards"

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

run-analytics: ## Run analytics service
	cd backend/analytics && go run . analyze

test-analytics: ## Test analytics service
	cd backend/analytics && ./test_analytics.sh

build-analytics: ## Build analytics binary
	cd backend/analytics && go build -o analytics .

run-recommendations: ## Run recommendations service
	cd backend/recommendations && go run . -generate

test-recommendations: ## Test recommendations service
	cd backend/recommendations && ./test_recommendations.sh

build-recommendations: ## Build recommendations binary
	cd backend/recommendations && go build -o recommendations .

list-recommendations: ## List existing recommendations
	cd backend/recommendations && go run . -list -format table -limit 10

recommendations-report: ## Generate recommendations report
	cd backend/recommendations && go run . -generate && go run . -list -format table

run-forecasting: ## Start forecasting service
	cd forecasting && python -m forecasting.main

test-forecasting: ## Test forecasting service
	cd forecasting && python test_forecasting.py

forecast-ec2: ## Generate EC2 forecast
	cd forecasting && python -m forecasting.cli forecast --service AmazonEC2 --format table

forecast-batch: ## Generate batch forecasts
	cd forecasting && python -m forecasting.cli batch --format table

forecast-services: ## List available services for forecasting
	cd forecasting && python -m forecasting.cli services

run-autoscaler: ## Run autoscaler service
	cd backend/autoscaler && go run . -server

test-autoscaler: ## Test autoscaler service
	cd backend/autoscaler && ./test_autoscaler.sh

build-autoscaler: ## Build autoscaler binary
	cd backend/autoscaler && go build -o autoscaler .

autoscaler-shutdown: ## Execute shutdown automation
	cd backend/autoscaler && go run . -shutdown

autoscaler-startup: ## Execute startup automation
	cd backend/autoscaler && go run . -startup

autoscaler-status: ## Show autoscaler status
	cd backend/autoscaler && go run . -status

autoscaler-history: ## Show autoscaler history
	cd backend/autoscaler && go run . -history

autoscaler-test: ## Test autoscaler connectivity
	cd backend/autoscaler && go run . -test

run-observability: ## Run observability service
	cd backend/observability && go run . -server

test-observability: ## Test observability service
	cd backend/observability && ./test_observability.sh

build-observability: ## Build observability binary
	cd backend/observability && go build -o observability .

observability-status: ## Show system status via observability
	cd backend/observability && go run . -status

observability-health: ## Perform health checks via observability
	cd backend/observability && go run . -health-check

observability-metrics: ## Generate metrics report via observability
	cd backend/observability && go run . -metrics-report

observability-alerts: ## Test alert configuration
	cd backend/observability && go run . -test-alerts

observability-validate: ## Validate observability configuration
	cd backend/observability && go run . -validate-config

run-frontend: ## Start frontend development server
	cd frontend && npm run dev

build-frontend: ## Build frontend for production
	cd frontend && npm run build

test-frontend: ## Test frontend
	cd frontend && npm run type-check && npm run lint

install-frontend: ## Install frontend dependencies
	cd frontend && npm install

# Database commands
db-connect: ## Connect to PostgreSQL
	docker exec -it cost-postgres psql -U cost_admin -d cost_optimizer

db-status: ## Show database status
	@echo " Database Status:"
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

api-spikes: ## Get cost spikes from API
	curl -s "http://localhost:8080/cost/spikes" | jq

api-trends: ## Get cost trends from API
	curl -s "http://localhost:8080/cost/trends" | jq

api-report: ## Get analytics report from API
	curl -s "http://localhost:8080/analytics/report" | jq

api-insights: ## Get service insights from API
	curl -s "http://localhost:8080/analytics/insights" | jq

api-recommendations: ## Get recommendations from API
	curl -s "http://localhost:8080/recommendations" | jq

api-finops: ## Get FinOps recommendations from API
	curl -s "http://localhost:8080/recommendations/finops" | jq

api-rec-report: ## Get recommendation report from API
	curl -s "http://localhost:8080/recommendations/report" | jq

api-forecast: ## Get forecast from API
	curl -s "http://localhost:8080/forecast?service=AmazonEC2&method=linear_trend&horizon=60" | jq

api-forecast-comprehensive: ## Get comprehensive forecast from API
	curl -s "http://localhost:8080/forecast/comprehensive?method=linear_trend&horizon=60" | jq

api-automation-shutdown: ## Trigger shutdown automation via API
	curl -s -X POST http://localhost:8080/automation/shutdown | jq

api-automation-startup: ## Trigger startup automation via API
	curl -s -X POST http://localhost:8080/automation/startup | jq

api-automation-status: ## Get automation status from API
	curl -s "http://localhost:8080/automation/status" | jq

api-automation-history: ## Get automation history from API
	curl -s "http://localhost:8080/automation/history?days=7" | jq

api-automation-actions: ## Get automation actions from API
	curl -s "http://localhost:8080/automation/actions?limit=10" | jq

api-observability-health: ## Get observability health from API
	curl -s "http://localhost:9090/health" | jq

api-observability-status: ## Get system status from observability API
	curl -s "http://localhost:9090/status" | jq

api-observability-services: ## Get services list from observability API
	curl -s "http://localhost:9090/services" | jq

api-observability-metrics: ## Get metrics from observability API
	curl -s "http://localhost:9090/metrics" | jq

api-observability-alerts: ## Get active alerts from observability API
	curl -s "http://localhost:9090/alerts" | jq

api-observability-dashboard: ## Get dashboard data from observability API
	curl -s "http://localhost:9090/dashboard" | jq

api-observability-test-alert: ## Send test alert via observability API
	curl -s -X POST "http://localhost:9090/alerts/test" | jq

# Full workflow
setup-phase2: ## Complete Phase 2 setup
	@echo " Setting up CloudCost Phase 2..."
	make docker-up
	@echo " Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo " Phase 2 setup complete!"

setup-phase3: ## Complete Phase 3 setup
	@echo " Setting up CloudCost Phase 3..."
	make docker-up
	@echo " Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo " Starting API service..."
	@echo " Run 'make run-api' in another terminal to start the API server"
	@echo " Then run 'make test-api' to test all endpoints"
	@echo " Phase 3 setup complete!"

setup-phase4: ## Complete Phase 4 setup
	@echo " Setting up CloudCost Phase 4..."
	make docker-up
	@echo " Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo " Running analytics analysis..."
	make run-analytics
	@echo " Starting API service..."
	@echo " Run 'make run-api' in another terminal to start the API server"
	@echo " Then test analytics endpoints:"
	@echo "   make api-spikes"
	@echo "   make api-trends" 
	@echo "   make api-report"
	@echo "   make api-insights"
	@echo " Phase 4 setup complete!"

setup-phase5: ## Complete Phase 5 setup
	@echo " Setting up CloudCost Phase 5..."
	make docker-up
	@echo " Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo " Running analytics analysis..."
	make run-analytics
	@echo " Generating recommendations..."
	make run-recommendations
	@echo " Starting API service..."
	@echo " Run 'make run-api' in another terminal to start the API server"
	@echo " Then test recommendation endpoints:"
	@echo "   make api-recommendations"
	@echo "   make api-finops"
	@echo "   make api-rec-report"
	@echo " Or use CLI to view recommendations:"
	@echo "   make list-recommendations"
	@echo " Phase 5 setup complete!"

setup-phase6: ## Complete Phase 6 setup
	@echo " Setting up CloudCost Phase 6..."
	make docker-up
	@echo " Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo " Running analytics analysis..."
	make run-analytics
	@echo " Generating recommendations..."
	make run-recommendations
	@echo "🔮 Starting forecasting service..."
	@echo " Run 'make run-forecasting' in another terminal to start the forecasting service"
	@echo " Starting API service..."
	@echo " Run 'make run-api' in another terminal to start the API server"
	@echo " Then test forecasting endpoints:"
	@echo "   make api-forecast"
	@echo "   make api-forecast-comprehensive"
	@echo " Or use CLI to generate forecasts:"
	@echo "   make forecast-ec2"
	@echo "   make forecast-batch"
	@echo " Phase 6 setup complete!"

setup-phase7: ## Complete Phase 7 setup
	@echo " Setting up CloudCost Phase 7..."
	make docker-up
	@echo " Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo " Running analytics analysis..."
	make run-analytics
	@echo " Generating recommendations..."
	make run-recommendations
	@echo "🔮 Starting forecasting service..."
	@echo " Run 'make run-forecasting' in another terminal to start the forecasting service"
	@echo " Starting autoscaler service..."
	@echo " Run 'make run-autoscaler' in another terminal to start the autoscaler service"
	@echo " Starting API service..."
	@echo " Run 'make run-api' in another terminal to start the API server"
	@echo " Then test automation endpoints:"
	@echo "   make api-automation-status"
	@echo "   make api-automation-shutdown"
	@echo "   make api-automation-startup"
	@echo "   make api-automation-history"
	@echo "   make api-automation-actions"
	@echo " Or use CLI to test automation:"
	@echo "   make autoscaler-test"
	@echo "   make autoscaler-status"
	@echo "   make autoscaler-shutdown"
	@echo " Phase 7 setup complete!"

setup-phase8: ## Complete Phase 8 setup (Full Observability)
	@echo " Setting up CloudCost Phase 8 - Full Observability..."
	make docker-up
	@echo " Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo " Running analytics analysis..."
	make run-analytics
	@echo " Generating recommendations..."
	make run-recommendations
	@echo "🔮 Starting forecasting service..."
	@echo " Run 'make run-forecasting' in another terminal to start the forecasting service"
	@echo " Starting autoscaler service..."
	@echo " Run 'make run-autoscaler' in another terminal to start the autoscaler service"
	@echo " Starting observability service..."
	@echo " Run 'make run-observability' in another terminal to start the observability service"
	@echo " Starting API service..."
	@echo " Run 'make run-api' in another terminal to start the API server"
	@echo ""
	@echo " Phase 8 Services:"
	@echo "   API Service:          http://localhost:8080"
	@echo "   Forecasting Service:  http://localhost:8000"
	@echo "   Autoscaler Service:   http://localhost:8083"
	@echo "   Observability Service: http://localhost:9090"
	@echo ""
	@echo " Test observability endpoints:"
	@echo "   make api-observability-health"
	@echo "   make api-observability-status"
	@echo "   make api-observability-dashboard"
	@echo "   make api-observability-metrics"
	@echo "   make api-observability-alerts"
	@echo ""
	@echo " Use CLI for detailed monitoring:"
	@echo "   make observability-status"
	@echo "   make observability-health"
	@echo "   make observability-metrics"
	@echo "   make observability-alerts"
	@echo ""
	@echo " Phase 8 setup complete - Full observability stack running!"

setup-phase9: ## Complete Phase 9 setup (Full Stack with Frontend)
	@echo " Setting up CloudCost Phase 9 - Complete Platform with Frontend..."
	make docker-up
	@echo " Waiting for PostgreSQL to start..."
	@sleep 5
	make generate-data
	make run-ingestion
	@echo " Running analytics analysis..."
	make run-analytics
	@echo " Generating recommendations..."
	make run-recommendations
	@echo " Installing frontend dependencies..."
	make install-frontend
	@echo ""
	@echo " CloudCost Platform Services:"
	@echo "   Frontend:             http://localhost:3000"
	@echo "   API Service:          http://localhost:8080"
	@echo "   Forecasting Service:  http://localhost:8000"
	@echo "   Autoscaler Service:   http://localhost:8083"
	@echo "   Observability Service: http://localhost:9090"
	@echo ""
	@echo " Start all services:"
	@echo "   Terminal 1: make run-api"
	@echo "   Terminal 2: make run-forecasting"
	@echo "   Terminal 3: make run-autoscaler"
	@echo "   Terminal 4: make run-observability"
	@echo "   Terminal 5: make run-frontend"
	@echo ""
	@echo " Access the application:"
	@echo "   Landing Page: http://localhost:3000"
	@echo "   Dashboard:    http://localhost:3000/dashboard"
	@echo ""
	@echo " Phase 9 setup complete - Full-stack CloudCost platform ready!"

# System testing
test-system: ## Run comprehensive system integration tests
	cd backend/tests && go test -v

test-system-run: ## Run system tests directly (without go test framework)
	cd backend/tests && go run system_test.go

# Cleanup
clean: ## Clean generated files
	rm -f *.parquet
	rm -f backend/ingestion/*.parquet
	rm -f backend/api/*.parquet
	rm -f backend/ingestion/ingestion
	rm -f backend/api/api
	rm -f backend/analytics/analytics
	rm -f backend/recommendations/recommendations
	rm -f backend/autoscaler/autoscaler
	rm -f backend/observability/observability
	rm -f backend/ingestion/ingestion_test.log
	rm -f backend/api/api_test.log
	rm -f backend/analytics/analytics_test.log
	rm -f backend/recommendations/recommendations_test.log
	rm -f backend/autoscaler/autoscaler_test.log
	rm -f backend/observability/observability_test.log
	rm -rf .terraform/
	docker-compose down -v
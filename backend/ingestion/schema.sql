-- CloudCost PostgreSQL Schema
-- This schema stores aggregated cost data and metadata

-- Daily cost summaries by service
CREATE TABLE IF NOT EXISTS daily_cost_summary (
    id SERIAL PRIMARY KEY,
    usage_date DATE NOT NULL,
    service_name VARCHAR(100) NOT NULL,
    total_cost DECIMAL(12, 4) NOT NULL,
    total_usage_amount DECIMAL(15, 6) NOT NULL,
    record_count INTEGER NOT NULL,
    avg_cost_per_unit DECIMAL(12, 6),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(usage_date, service_name)
);

-- Service-level cost trends (weekly aggregations)
CREATE TABLE IF NOT EXISTS service_cost_trends (
    id SERIAL PRIMARY KEY,
    service_name VARCHAR(100) NOT NULL,
    week_start_date DATE NOT NULL,
    total_cost DECIMAL(12, 4) NOT NULL,
    avg_daily_cost DECIMAL(12, 4) NOT NULL,
    cost_change_percent DECIMAL(8, 2),
    trend_direction VARCHAR(20), -- 'increasing', 'decreasing', 'stable'
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE(service_name, week_start_date)
);

-- Resource-level cost tracking
CREATE TABLE IF NOT EXISTS resource_costs (
    id SERIAL PRIMARY KEY,
    usage_date DATE NOT NULL,
    service_name VARCHAR(100) NOT NULL,
    resource_id VARCHAR(200),
    availability_zone VARCHAR(50),
    usage_type VARCHAR(200),
    total_cost DECIMAL(12, 4) NOT NULL,
    usage_amount DECIMAL(15, 6) NOT NULL,
    tags JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_resource_costs_date (usage_date),
    INDEX idx_resource_costs_service (service_name),
    INDEX idx_resource_costs_resource (resource_id)
);

-- Cost spikes detection results
CREATE TABLE IF NOT EXISTS cost_spikes (
    id SERIAL PRIMARY KEY,
    detected_date DATE NOT NULL,
    service_name VARCHAR(100) NOT NULL,
    resource_id VARCHAR(200),
    spike_cost DECIMAL(12, 4) NOT NULL,
    baseline_cost DECIMAL(12, 4) NOT NULL,
    spike_multiplier DECIMAL(6, 2) NOT NULL,
    spike_reason VARCHAR(500),
    severity VARCHAR(20), -- 'low', 'medium', 'high', 'critical'
    status VARCHAR(20) DEFAULT 'detected', -- 'detected', 'investigating', 'resolved', 'false_positive'
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_cost_spikes_date (detected_date),
    INDEX idx_cost_spikes_service (service_name),
    INDEX idx_cost_spikes_severity (severity)
);

-- Ingestion job tracking
CREATE TABLE IF NOT EXISTS ingestion_jobs (
    id SERIAL PRIMARY KEY,
    job_id VARCHAR(100) UNIQUE NOT NULL,
    source_file VARCHAR(500),
    status VARCHAR(50) NOT NULL, -- 'started', 'processing', 'completed', 'failed'
    records_processed INTEGER DEFAULT 0,
    records_inserted INTEGER DEFAULT 0,
    processing_time_seconds INTEGER,
    error_message TEXT,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    
    INDEX idx_ingestion_jobs_status (status),
    INDEX idx_ingestion_jobs_started (started_at)
);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_daily_cost_summary_date ON daily_cost_summary(usage_date);
CREATE INDEX IF NOT EXISTS idx_daily_cost_summary_service ON daily_cost_summary(service_name);
CREATE INDEX IF NOT EXISTS idx_daily_cost_summary_cost ON daily_cost_summary(total_cost DESC);

CREATE INDEX IF NOT EXISTS idx_service_trends_service ON service_cost_trends(service_name);
CREATE INDEX IF NOT EXISTS idx_service_trends_week ON service_cost_trends(week_start_date);

-- Create a view for easy cost analysis
CREATE OR REPLACE VIEW cost_overview AS
SELECT 
    usage_date,
    SUM(total_cost) as daily_total_cost,
    COUNT(DISTINCT service_name) as services_used,
    SUM(record_count) as total_records
FROM daily_cost_summary 
GROUP BY usage_date 
ORDER BY usage_date DESC;

-- Create a view for service rankings
CREATE OR REPLACE VIEW service_cost_ranking AS
SELECT 
    service_name,
    SUM(total_cost) as total_cost,
    AVG(total_cost) as avg_daily_cost,
    COUNT(DISTINCT usage_date) as days_active,
    MAX(usage_date) as last_usage_date
FROM daily_cost_summary 
WHERE usage_date >= CURRENT_DATE - INTERVAL '30 days'
GROUP BY service_name 
ORDER BY total_cost DESC;
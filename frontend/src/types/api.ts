// API Response Types
export interface APIResponse<T = any> {
    success: boolean;
    data?: T;
    error?: string;
    message?: string;
    timestamp?: string;
}

// Cost Summary Types
export interface CostSummary {
    total_cost: number;
    period_start: string;
    period_end: string;
    services: ServiceCost[];
    daily_breakdown: DailyCost[];
    cost_change_percent: number;
    previous_period_cost: number;
}

export interface ServiceCost {
    service_name: string;
    total_cost: number;
    cost_percent: number;
    usage_hours?: number;
    avg_hourly_cost?: number;
}

export interface DailyCost {
    date: string;
    total_cost: number;
    service_breakdown: ServiceCost[];
}

// Cost Spikes Types
export interface CostSpike {
    detected_date: string;
    service_name: string;
    spike_cost: number;
    baseline_cost: number;
    spike_multiplier: number;
    severity: 'critical' | 'high' | 'medium' | 'low';
    spike_reason: string;
    resource_id?: string;
}

// Recommendations Types
export interface Recommendation {
    id: number;
    recommendation_type: string;
    service_name: string;
    resource_id?: string;
    title: string;
    description: string;
    current_cost: number;
    potential_savings: number;
    savings_percent: number;
    confidence: number;
    priority: 'high' | 'medium' | 'low';
    category: string;
    estimated_effort: 'low' | 'medium' | 'high';
    time_to_implement: string;
    impact_area: 'immediate' | 'short_term' | 'long_term';
    status: 'active' | 'implemented' | 'dismissed';
    created_at: string;
}

// Chart Data Types
export interface ChartDataPoint {
    name: string;
    value: number;
    date?: string;
}

export interface ServiceSpendData {
    service: string;
    cost: number;
    percentage: number;
}

export interface DailySpendData {
    date: string;
    cost: number;
    formattedDate: string;
}
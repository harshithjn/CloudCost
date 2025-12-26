import { APIResponse, CostSummary, CostSpike, Recommendation } from '@/types/api';

const API_BASE_URL = '/api';

class ApiError extends Error {
    constructor(message: string, public status?: number) {
        super(message);
        this.name = 'ApiError';
    }
}

async function fetchApi<T>(endpoint: string): Promise<T> {
    try {
        const response = await fetch(`${API_BASE_URL}${endpoint}`);

        if (!response.ok) {
            throw new ApiError(`HTTP error! status: ${response.status}`, response.status);
        }

        const data: APIResponse<T> = await response.json();

        if (!data.success) {
            throw new ApiError(data.error || 'API request failed');
        }

        return data.data as T;
    } catch (error) {
        if (error instanceof ApiError) {
            throw error;
        }
        throw new ApiError(`Network error: ${error instanceof Error ? error.message : 'Unknown error'}`);
    }
}

export const api = {
    // Cost Summary
    getCostSummary: async (params?: {
        start_date?: string;
        end_date?: string;
        services?: string[];
    }): Promise<CostSummary> => {
        const searchParams = new URLSearchParams();
        if (params?.start_date) searchParams.append('start_date', params.start_date);
        if (params?.end_date) searchParams.append('end_date', params.end_date);
        if (params?.services?.length) searchParams.append('services', params.services.join(','));

        const query = searchParams.toString();
        return fetchApi<CostSummary>(`/cost/summary${query ? `?${query}` : ''}`);
    },

    // Daily Costs
    getDailyCosts: async (params?: {
        start_date?: string;
        end_date?: string;
        limit?: number;
    }) => {
        const searchParams = new URLSearchParams();
        if (params?.start_date) searchParams.append('start_date', params.start_date);
        if (params?.end_date) searchParams.append('end_date', params.end_date);
        if (params?.limit) searchParams.append('limit', params.limit.toString());

        const query = searchParams.toString();
        return fetchApi<any[]>(`/cost/daily${query ? `?${query}` : ''}`);
    },

    // Cost Spikes
    getCostSpikes: async (params?: {
        start_date?: string;
        end_date?: string;
        severity?: string;
        limit?: number;
    }): Promise<CostSpike[]> => {
        const searchParams = new URLSearchParams();
        if (params?.start_date) searchParams.append('start_date', params.start_date);
        if (params?.end_date) searchParams.append('end_date', params.end_date);
        if (params?.severity) searchParams.append('severity', params.severity);
        if (params?.limit) searchParams.append('limit', params.limit.toString());

        const query = searchParams.toString();
        return fetchApi<CostSpike[]>(`/cost/spikes${query ? `?${query}` : ''}`);
    },

    // Recommendations
    getRecommendations: async (params?: {
        service?: string;
        priority?: string;
        status?: string;
        limit?: number;
    }): Promise<Recommendation[]> => {
        const searchParams = new URLSearchParams();
        if (params?.service) searchParams.append('service', params.service);
        if (params?.priority) searchParams.append('priority', params.priority);
        if (params?.status) searchParams.append('status', params.status);
        if (params?.limit) searchParams.append('limit', params.limit.toString());

        const query = searchParams.toString();
        return fetchApi<Recommendation[]>(`/recommendations${query ? `?${query}` : ''}`);
    },

    // Health Check
    getHealth: async () => {
        return fetchApi<any>('/health');
    }
};

export { ApiError };
import { useState, useEffect } from 'react';
import DashboardLayout from '@/layout/DashboardLayout';
import MetricCard from '@/components/MetricCard';
import ServiceSpendChart from '@/components/ServiceSpendChart';
import DailySpendChart from '@/components/DailySpendChart';
import CostSpikesTable from '@/components/CostSpikesTable';
import RecommendationsTable from '@/components/RecommendationsTable';
import { api } from '@/services/api';
import { CostSummary, CostSpike, Recommendation, ServiceSpendData, DailySpendData } from '@/types/api';
import { formatDateShort } from '@/lib/utils';
import { DollarSign, TrendingUp, AlertTriangle, Lightbulb } from 'lucide-react';

export default function Dashboard() {
    // State for data
    const [costSummary, setCostSummary] = useState<CostSummary | null>(null);
    const [costSpikes, setCostSpikes] = useState<CostSpike[]>([]);
    const [recommendations, setRecommendations] = useState<Recommendation[]>([]);
    const [dailyCosts, setDailyCosts] = useState<any[]>([]);

    // Loading states
    const [loadingSummary, setLoadingSummary] = useState(true);
    const [loadingSpikes, setLoadingSpikes] = useState(true);
    const [loadingRecommendations, setLoadingRecommendations] = useState(true);
    const [loadingDaily, setLoadingDaily] = useState(true);

    // Error states
    const [error] = useState<string | null>(null);

    // Fetch data on component mount
    useEffect(() => {
        fetchDashboardData();
    }, []);

    const fetchDashboardData = async () => {
        try {
            // Fetch cost summary
            const summary = await api.getCostSummary();
            setCostSummary(summary);
            setLoadingSummary(false);
        } catch (err) {
            console.error('Failed to fetch cost summary:', err);
            setLoadingSummary(false);
        }

        try {
            // Fetch daily costs
            const daily = await api.getDailyCosts({ limit: 30 });
            setDailyCosts(daily);
            setLoadingDaily(false);
        } catch (err) {
            console.error('Failed to fetch daily costs:', err);
            setLoadingDaily(false);
        }

        try {
            // Fetch cost spikes
            const spikes = await api.getCostSpikes({ limit: 10 });
            setCostSpikes(spikes);
            setLoadingSpikes(false);
        } catch (err) {
            console.error('Failed to fetch cost spikes:', err);
            setLoadingSpikes(false);
        }

        try {
            // Fetch recommendations
            const recs = await api.getRecommendations({ limit: 10, status: 'active' });
            setRecommendations(recs);
            setLoadingRecommendations(false);
        } catch (err) {
            console.error('Failed to fetch recommendations:', err);
            setLoadingRecommendations(false);
        }
    };

    // Transform data for charts
    const serviceSpendData: ServiceSpendData[] = costSummary?.services?.map(service => ({
        service: service.service_name,
        cost: service.total_cost,
        percentage: service.cost_percent
    })) || [];

    const dailySpendData: DailySpendData[] = dailyCosts?.map(day => ({
        date: day.date,
        cost: day.total_cost,
        formattedDate: formatDateShort(day.date)
    })) || [];

    // Calculate metrics
    const totalSpend = costSummary?.total_cost || 0;
    const costChange = costSummary?.cost_change_percent || 0;
    const totalSavings = recommendations.reduce((sum, rec) => sum + rec.potential_savings, 0);

    return (
        <DashboardLayout>
            {error && (
                <div className="mb-6 rounded-lg border border-red-900/40 bg-red-950/50 p-4 animate-fade-in-up">
                    <div className="text-red-300">
                        <strong>Error:</strong> {error}
                    </div>
                </div>
            )}

            {/* Overview Section */}
            <section className="mb-8 animate-fade-in-up">
                <h2 className="mb-6 text-2xl font-bold text-white">
                    <span className="bg-gradient-to-r from-blue-400 to-cyan-400 bg-clip-text text-transparent">
                        Cost Overview
                    </span>
                </h2>

                <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-4">
                    <MetricCard
                        title="Total Cloud Spend"
                        value={totalSpend}
                        change={costChange}
                        changeLabel="vs last period"
                        icon={<DollarSign className="h-5 w-5 text-blue-400" />}
                        loading={loadingSummary}
                    />

                    <MetricCard
                        title="Potential Savings"
                        value={totalSavings}
                        icon={<TrendingUp className="h-5 w-5 text-green-400" />}
                        loading={loadingRecommendations}
                    />

                    <MetricCard
                        title="Cost Spikes"
                        value={costSpikes.length.toString()}
                        icon={<AlertTriangle className="h-5 w-5 text-orange-400" />}
                        loading={loadingSpikes}
                    />

                    <MetricCard
                        title="Recommendations"
                        value={recommendations.length.toString()}
                        icon={<Lightbulb className="h-5 w-5 text-yellow-400" />}
                        loading={loadingRecommendations}
                    />
                </div>
            </section>


            {/* Charts Section */}
            <section className="mb-8 animate-slide-in-left" style={{ animationDelay: '0.2s' }}>
                <h2 className="mb-6 text-2xl font-bold text-white">
                    <span className="bg-gradient-to-r from-purple-400 to-pink-400 bg-clip-text text-transparent">
                        Analytics & Trends
                    </span>
                </h2>
                <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
                    <ServiceSpendChart
                        data={serviceSpendData}
                        loading={loadingSummary}
                    />
                    <DailySpendChart
                        data={dailySpendData}
                        loading={loadingDaily}
                    />
                </div>
            </section>

            {/* Cost Spikes Section */}
            <section className="mb-8 animate-slide-in-right" style={{ animationDelay: '0.4s' }}>
                <h2 className="mb-6 text-2xl font-bold text-white">
                    <span className="bg-gradient-to-r from-orange-400 to-red-400 bg-clip-text text-transparent">
                        Cost Anomalies
                    </span>
                </h2>
                <CostSpikesTable
                    data={costSpikes}
                    loading={loadingSpikes}
                />
            </section>

            {/* Recommendations Section */}
            <section className="mb-8 animate-fade-in-up" style={{ animationDelay: '0.6s' }}>
                <h2 className="mb-6 text-2xl font-bold text-white">
                    <span className="bg-gradient-to-r from-green-400 to-emerald-400 bg-clip-text text-transparent">
                        Optimization Recommendations
                    </span>
                </h2>
                <RecommendationsTable
                    data={recommendations}
                    loading={loadingRecommendations}
                />
            </section>
        </DashboardLayout>
    );
}
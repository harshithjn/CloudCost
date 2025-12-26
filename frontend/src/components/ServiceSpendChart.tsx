import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatCurrency } from '@/lib/utils';
import { ServiceSpendData } from '@/types/api';
import { BarChart3 } from 'lucide-react';

interface ServiceSpendChartProps {
    data: ServiceSpendData[];
    loading?: boolean;
}

export default function ServiceSpendChart({ data, loading = false }: ServiceSpendChartProps) {
    if (loading) {
        return (
            <Card className="chart-container">
                <CardHeader>
                    <div className="flex items-center space-x-2">
                        <BarChart3 className="h-5 w-5 text-blue-400" />
                        <CardTitle className="text-white">Spend by Service</CardTitle>
                    </div>
                </CardHeader>
                <CardContent>
                    <div className="h-80 skeleton rounded shimmer"></div>
                </CardContent>
            </Card>
        );
    }

    const CustomTooltip = ({ active, payload, label }: any) => {
        if (active && payload && payload.length) {
            return (
                <div className="bg-gray-900/95 border border-gray-700 p-3 rounded-lg shadow-lg backdrop-blur-sm">
                    <p className="font-medium text-white">{label}</p>
                    <p className="text-blue-400">
                        Cost: {formatCurrency(payload[0].value)}
                    </p>
                    <p className="text-gray-300 text-sm">
                        {payload[0].payload.percentage.toFixed(1)}% of total
                    </p>
                </div>
            );
        }
        return null;
    };

    // Color palette for dark mode
    const colors = [
        '#3b82f6', '#8b5cf6', '#06b6d4', '#10b981', '#f59e0b',
        '#ef4444', '#ec4899', '#84cc16', '#f97316', '#6366f1'
    ];

    const dataWithColors = data.map((item, index) => ({
        ...item,
        fill: colors[index % colors.length]
    }));

    return (
        <Card className="chart-container animate-slide-in-left">
            <CardHeader>
                <div className="flex items-center space-x-2">
                    <BarChart3 className="h-5 w-5 text-blue-400" />
                    <CardTitle className="text-white">Spend by Service</CardTitle>
                </div>
            </CardHeader>
            <CardContent>
                <ResponsiveContainer width="100%" height={320}>
                    <BarChart data={dataWithColors} margin={{ top: 20, right: 30, left: 20, bottom: 5 }}>
                        <CartesianGrid strokeDasharray="3 3" stroke="#374151" opacity={0.3} />
                        <XAxis
                            dataKey="service"
                            tick={{ fontSize: 12, fill: '#9ca3af' }}
                            stroke="#9ca3af"
                            angle={-45}
                            textAnchor="end"
                            height={80}
                        />
                        <YAxis
                            tick={{ fontSize: 12, fill: '#9ca3af' }}
                            stroke="#9ca3af"
                            tickFormatter={(value) => `${value}`}
                        />
                        <Tooltip content={<CustomTooltip />} />
                        <Bar
                            dataKey="cost"
                            radius={[4, 4, 0, 0]}
                            className="hover:opacity-80 transition-opacity"
                        />
                    </BarChart>
                </ResponsiveContainer>
            </CardContent>
        </Card>
    );
}
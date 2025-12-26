import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatCurrency } from '@/lib/utils';
import { DailySpendData } from '@/types/api';
import { TrendingUp } from 'lucide-react';

interface DailySpendChartProps {
    data: DailySpendData[];
    loading?: boolean;
}

export default function DailySpendChart({ data, loading = false }: DailySpendChartProps) {
    if (loading) {
        return (
            <Card className="chart-container">
                <CardHeader>
                    <div className="flex items-center space-x-2">
                        <TrendingUp className="h-5 w-5 text-green-400" />
                        <CardTitle className="text-white">Daily Spend Trend</CardTitle>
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
                    <p className="text-green-400">
                        Cost: {formatCurrency(payload[0].value)}
                    </p>
                </div>
            );
        }
        return null;
    };

    return (
        <Card className="chart-container animate-slide-in-right">
            <CardHeader>
                <div className="flex items-center space-x-2">
                    <TrendingUp className="h-5 w-5 text-green-400" />
                    <CardTitle className="text-white">Daily Spend Trend</CardTitle>
                </div>
            </CardHeader>
            <CardContent>
                <ResponsiveContainer width="100%" height={320}>
                    <LineChart data={data} margin={{ top: 20, right: 30, left: 20, bottom: 5 }}>
                        <CartesianGrid strokeDasharray="3 3" stroke="#374151" opacity={0.3} />
                        <XAxis
                            dataKey="formattedDate"
                            tick={{ fontSize: 12, fill: '#9ca3af' }}
                            stroke="#9ca3af"
                        />
                        <YAxis
                            tick={{ fontSize: 12, fill: '#9ca3af' }}
                            stroke="#9ca3af"
                            tickFormatter={(value) => `${value}`}
                        />
                        <Tooltip content={<CustomTooltip />} />
                        <Line
                            type="monotone"
                            dataKey="cost"
                            stroke="#10b981"
                            strokeWidth={3}
                            dot={{ fill: '#10b981', strokeWidth: 2, r: 4 }}
                            activeDot={{ r: 6, stroke: '#10b981', strokeWidth: 2 }}
                            className="drop-shadow-sm"
                        />
                    </LineChart>
                </ResponsiveContainer>
            </CardContent>
        </Card>
    );
}
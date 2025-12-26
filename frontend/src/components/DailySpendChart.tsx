import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatCurrency, formatDateShort } from '@/lib/utils';
import { DailySpendData } from '@/types/api';

interface DailySpendChartProps {
    data: DailySpendData[];
    loading?: boolean;
}

export default function DailySpendChart({ data, loading = false }: DailySpendChartProps) {
    if (loading) {
        return (
            <Card>
                <CardHeader>
                    <CardTitle>Daily Spend Trend</CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="h-80 animate-pulse bg-slate-200 rounded"></div>
                </CardContent>
            </Card>
        );
    }

    const CustomTooltip = ({ active, payload, label }: any) => {
        if (active && payload && payload.length) {
            return (
                <div className="bg-white p-3 border border-slate-200 rounded-lg shadow-lg">
                    <p className="font-medium text-slate-900">{formatDateShort(label)}</p>
                    <p className="text-blue-600">
                        Cost: {formatCurrency(payload[0].value)}
                    </p>
                </div>
            );
        }
        return null;
    };

    return (
        <Card>
            <CardHeader>
                <CardTitle>Daily Spend Trend</CardTitle>
            </CardHeader>
            <CardContent>
                <ResponsiveContainer width="100%" height={320}>
                    <LineChart data={data} margin={{ top: 20, right: 30, left: 20, bottom: 5 }}>
                        <CartesianGrid strokeDasharray="3 3" stroke="#f1f5f9" />
                        <XAxis
                            dataKey="date"
                            tick={{ fontSize: 12 }}
                            stroke="#64748b"
                            tickFormatter={(value) => formatDateShort(value)}
                        />
                        <YAxis
                            tick={{ fontSize: 12 }}
                            stroke="#64748b"
                            tickFormatter={(value) => `$${value}`}
                        />
                        <Tooltip content={<CustomTooltip />} />
                        <Line
                            type="monotone"
                            dataKey="cost"
                            stroke="#3b82f6"
                            strokeWidth={2}
                            dot={{ fill: '#3b82f6', strokeWidth: 2, r: 4 }}
                            activeDot={{ r: 6, stroke: '#3b82f6', strokeWidth: 2 }}
                        />
                    </LineChart>
                </ResponsiveContainer>
            </CardContent>
        </Card>
    );
}
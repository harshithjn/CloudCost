import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatCurrency } from '@/lib/utils';
import { ServiceSpendData } from '@/types/api';

interface ServiceSpendChartProps {
    data: ServiceSpendData[];
    loading?: boolean;
}

export default function ServiceSpendChart({ data, loading = false }: ServiceSpendChartProps) {
    if (loading) {
        return (
            <Card>
                <CardHeader>
                    <CardTitle>Spend by Service</CardTitle>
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
                    <p className="font-medium text-slate-900">{label}</p>
                    <p className="text-blue-600">
                        Cost: {formatCurrency(payload[0].value)}
                    </p>
                    <p className="text-slate-600 text-sm">
                        {payload[0].payload.percentage.toFixed(1)}% of total
                    </p>
                </div>
            );
        }
        return null;
    };

    return (
        <Card>
            <CardHeader>
                <CardTitle>Spend by Service</CardTitle>
            </CardHeader>
            <CardContent>
                <ResponsiveContainer width="100%" height={320}>
                    <BarChart data={data} margin={{ top: 20, right: 30, left: 20, bottom: 5 }}>
                        <CartesianGrid strokeDasharray="3 3" stroke="#f1f5f9" />
                        <XAxis
                            dataKey="service"
                            tick={{ fontSize: 12 }}
                            stroke="#64748b"
                            angle={-45}
                            textAnchor="end"
                            height={80}
                        />
                        <YAxis
                            tick={{ fontSize: 12 }}
                            stroke="#64748b"
                            tickFormatter={(value) => `$${value}`}
                        />
                        <Tooltip content={<CustomTooltip />} />
                        <Bar
                            dataKey="cost"
                            fill="#3b82f6"
                            radius={[4, 4, 0, 0]}
                        />
                    </BarChart>
                </ResponsiveContainer>
            </CardContent>
        </Card>
    );
}
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatCurrency, formatPercentage } from '@/lib/utils';
import { TrendingUp, TrendingDown, Minus } from 'lucide-react';

interface MetricCardProps {
    title: string;
    value: string | number;
    change?: number;
    changeLabel?: string;
    icon?: React.ReactNode;
    loading?: boolean;
}

export default function MetricCard({
    title,
    value,
    change,
    changeLabel,
    icon,
    loading = false
}: MetricCardProps) {
    const formatValue = (val: string | number) => {
        if (typeof val === 'number') {
            return formatCurrency(val);
        }
        return val;
    };

    const getTrendIcon = () => {
        if (change === undefined) return null;
        if (change > 0) return <TrendingUp className="h-4 w-4 text-red-500" />;
        if (change < 0) return <TrendingDown className="h-4 w-4 text-green-500" />;
        return <Minus className="h-4 w-4 text-slate-500" />;
    };

    const getTrendColor = () => {
        if (change === undefined) return 'text-slate-600';
        if (change > 0) return 'text-red-600';
        if (change < 0) return 'text-green-600';
        return 'text-slate-600';
    };

    if (loading) {
        return (
            <Card>
                <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                    <CardTitle className="text-sm font-medium text-slate-600">
                        {title}
                    </CardTitle>
                    {icon}
                </CardHeader>
                <CardContent>
                    <div className="animate-pulse">
                        <div className="h-8 bg-slate-200 rounded mb-2"></div>
                        <div className="h-4 bg-slate-200 rounded w-24"></div>
                    </div>
                </CardContent>
            </Card>
        );
    }

    return (
        <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                <CardTitle className="text-sm font-medium text-slate-600">
                    {title}
                </CardTitle>
                {icon}
            </CardHeader>
            <CardContent>
                <div className="text-2xl font-bold text-slate-900">
                    {formatValue(value)}
                </div>
                {change !== undefined && (
                    <div className={`flex items-center space-x-1 text-xs ${getTrendColor()}`}>
                        {getTrendIcon()}
                        <span>
                            {formatPercentage(Math.abs(change))} {changeLabel || 'vs last period'}
                        </span>
                    </div>
                )}
            </CardContent>
        </Card>
    );
}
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
        if (change > 0) return <TrendingUp className="h-4 w-4 text-red-400" />;
        if (change < 0) return <TrendingDown className="h-4 w-4 text-green-400" />;
        return <Minus className="h-4 w-4 text-muted-foreground" />;
    };

    const getTrendColor = () => {
        if (change === undefined) return 'text-muted-foreground';
        if (change > 0) return 'text-red-400';
        if (change < 0) return 'text-green-400';
        return 'text-muted-foreground';
    };

    if (loading) {
        return (
            <Card className="bg-gray-900/90 border-gray-800 rounded-lg p-6 shadow-xl">
                <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                    <CardTitle className="text-sm font-medium text-gray-400">
                        {title}
                    </CardTitle>
                    <div className="opacity-50">{icon}</div>
                </CardHeader>
                <CardContent>
                    <div className="animate-pulse">
                        <div className="h-8 bg-gray-800 rounded mb-2 shimmer"></div>
                        <div className="h-4 bg-gray-800 rounded w-24 shimmer"></div>
                    </div>
                </CardContent>
            </Card>
        );
    }

    return (
        <Card className="bg-gray-900/90 border-gray-800 rounded-lg p-6 shadow-xl hover:bg-gray-800/90 transition-all duration-300 hover:scale-105 group">
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                <CardTitle className="text-sm font-medium text-gray-400 group-hover:text-white transition-colors">
                    {title}
                </CardTitle>
                <div className="opacity-70 group-hover:opacity-100 transition-opacity">
                    {icon}
                </div>
            </CardHeader>
            <CardContent>
                <div className="text-2xl font-bold text-white mb-1">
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
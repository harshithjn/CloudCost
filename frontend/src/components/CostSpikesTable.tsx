import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { formatCurrency, formatDate, getSeverityColor } from '@/lib/utils';
import { CostSpike } from '@/types/api';
import { AlertTriangle, CheckCircle } from 'lucide-react';

interface CostSpikesTableProps {
    data: CostSpike[];
    loading?: boolean;
}

export default function CostSpikesTable({ data, loading = false }: CostSpikesTableProps) {
    if (loading) {
        return (
            <Card className="data-table">
                <CardHeader>
                    <CardTitle className="flex items-center space-x-2">
                        <AlertTriangle className="h-5 w-5 text-orange-400" />
                        <span className="text-white">Cost Spikes</span>
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="space-y-3">
                        {[...Array(5)].map((_, i) => (
                            <div key={i} className="animate-pulse">
                                <div className="h-4 skeleton rounded mb-2 shimmer"></div>
                                <div className="h-3 skeleton rounded w-3/4 shimmer"></div>
                            </div>
                        ))}
                    </div>
                </CardContent>
            </Card>
        );
    }

    if (data.length === 0) {
        return (
            <Card className="data-table animate-fade-in-up">
                <CardHeader>
                    <CardTitle className="flex items-center space-x-2">
                        <CheckCircle className="h-5 w-5 text-green-400" />
                        <span className="text-white">Cost Spikes</span>
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="text-center py-8">
                        <div className="text-gray-300">No cost spikes detected</div>
                        <div className="text-sm text-gray-400 mt-1">Your costs are stable</div>
                    </div>
                </CardContent>
            </Card>
        );
    }

    return (
        <Card className="data-table animate-fade-in-up">
            <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                    <AlertTriangle className="h-5 w-5 text-orange-400" />
                    <span className="text-foreground">Cost Spikes</span>
                </CardTitle>
            </CardHeader>
            <CardContent>
                <div className="overflow-x-auto">
                    <table className="w-full">
                        <thead>
                            <tr className="border-b border-border">
                                <th className="text-left py-3 px-4 font-medium text-gray-400">Date</th>
                                <th className="text-left py-3 px-4 font-medium text-gray-400">Service</th>
                                <th className="text-left py-3 px-4 font-medium text-gray-400">Cost Delta</th>
                                <th className="text-left py-3 px-4 font-medium text-gray-400">Severity</th>
                            </tr>
                        </thead>
                        <tbody>
                            {data.map((spike, index) => (
                                <tr
                                    key={index}
                                    className="border-b border-border/50 hover:bg-gray-800/30 transition-colors animate-slide-in-left"
                                    style={{ animationDelay: `${index * 0.1}s` }}
                                >
                                    <td className="py-3 px-4 text-sm text-white">
                                        {formatDate(spike.detected_date)}
                                    </td>
                                    <td className="py-3 px-4 text-sm font-medium text-white">
                                        {spike.service_name}
                                    </td>
                                    <td className="py-3 px-4 text-sm">
                                        <div className="flex flex-col">
                                            <span className="font-medium text-red-400">
                                                +{formatCurrency(spike.spike_cost - spike.baseline_cost)}
                                            </span>
                                            <span className="text-xs text-gray-400">
                                                {spike.spike_multiplier.toFixed(1)}x increase
                                            </span>
                                        </div>
                                    </td>
                                    <td className="py-3 px-4">
                                        <Badge className={`severity-badge ${getSeverityColor(spike.severity)}`}>
                                            {spike.severity}
                                        </Badge>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </CardContent>
        </Card>
    );
}
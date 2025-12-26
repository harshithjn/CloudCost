import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { formatCurrency, formatDate, getSeverityColor } from '@/lib/utils';
import { CostSpike } from '@/types/api';
import { AlertTriangle } from 'lucide-react';

interface CostSpikesTableProps {
    data: CostSpike[];
    loading?: boolean;
}

export default function CostSpikesTable({ data, loading = false }: CostSpikesTableProps) {
    if (loading) {
        return (
            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center space-x-2">
                        <AlertTriangle className="h-5 w-5 text-orange-500" />
                        <span>Cost Spikes</span>
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="space-y-3">
                        {[...Array(5)].map((_, i) => (
                            <div key={i} className="animate-pulse">
                                <div className="h-4 bg-slate-200 rounded mb-2"></div>
                                <div className="h-3 bg-slate-200 rounded w-3/4"></div>
                            </div>
                        ))}
                    </div>
                </CardContent>
            </Card>
        );
    }

    if (data.length === 0) {
        return (
            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center space-x-2">
                        <AlertTriangle className="h-5 w-5 text-green-500" />
                        <span>Cost Spikes</span>
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="text-center py-8">
                        <div className="text-slate-500">No cost spikes detected</div>
                        <div className="text-sm text-slate-400 mt-1">Your costs are stable</div>
                    </div>
                </CardContent>
            </Card>
        );
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                    <AlertTriangle className="h-5 w-5 text-orange-500" />
                    <span>Cost Spikes</span>
                </CardTitle>
            </CardHeader>
            <CardContent>
                <div className="overflow-x-auto">
                    <table className="w-full">
                        <thead>
                            <tr className="border-b border-slate-200">
                                <th className="text-left py-3 px-4 font-medium text-slate-700">Date</th>
                                <th className="text-left py-3 px-4 font-medium text-slate-700">Service</th>
                                <th className="text-left py-3 px-4 font-medium text-slate-700">Cost Delta</th>
                                <th className="text-left py-3 px-4 font-medium text-slate-700">Severity</th>
                            </tr>
                        </thead>
                        <tbody>
                            {data.map((spike, index) => (
                                <tr key={index} className="border-b border-slate-100 hover:bg-slate-50">
                                    <td className="py-3 px-4 text-sm text-slate-900">
                                        {formatDate(spike.detected_date)}
                                    </td>
                                    <td className="py-3 px-4 text-sm font-medium text-slate-900">
                                        {spike.service_name}
                                    </td>
                                    <td className="py-3 px-4 text-sm">
                                        <div className="flex flex-col">
                                            <span className="font-medium text-red-600">
                                                +{formatCurrency(spike.spike_cost - spike.baseline_cost)}
                                            </span>
                                            <span className="text-xs text-slate-500">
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
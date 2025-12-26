import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { formatCurrency, getPriorityColor, truncateText } from '@/lib/utils';
import { Recommendation } from '@/types/api';
import { Lightbulb } from 'lucide-react';

interface RecommendationsTableProps {
    data: Recommendation[];
    loading?: boolean;
}

export default function RecommendationsTable({ data, loading = false }: RecommendationsTableProps) {
    if (loading) {
        return (
            <Card>
                <CardHeader>
                    <CardTitle className="flex items-center space-x-2">
                        <Lightbulb className="h-5 w-5 text-yellow-500" />
                        <span>Recommendations</span>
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
                        <Lightbulb className="h-5 w-5 text-green-500" />
                        <span>Recommendations</span>
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="text-center py-8">
                        <div className="text-slate-500">No recommendations available</div>
                        <div className="text-sm text-slate-400 mt-1">Your infrastructure is optimized</div>
                    </div>
                </CardContent>
            </Card>
        );
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                    <Lightbulb className="h-5 w-5 text-yellow-500" />
                    <span>Recommendations</span>
                </CardTitle>
            </CardHeader>
            <CardContent>
                <div className="overflow-x-auto">
                    <table className="w-full">
                        <thead>
                            <tr className="border-b border-slate-200">
                                <th className="text-left py-3 px-4 font-medium text-slate-700">Service / Resource</th>
                                <th className="text-left py-3 px-4 font-medium text-slate-700">Issue Detected</th>
                                <th className="text-left py-3 px-4 font-medium text-slate-700">Suggested Action</th>
                                <th className="text-left py-3 px-4 font-medium text-slate-700">Estimated Savings</th>
                                <th className="text-left py-3 px-4 font-medium text-slate-700">Priority</th>
                            </tr>
                        </thead>
                        <tbody>
                            {data.map((recommendation) => (
                                <tr key={recommendation.id} className="border-b border-slate-100 hover:bg-slate-50">
                                    <td className="py-3 px-4 text-sm">
                                        <div className="flex flex-col">
                                            <span className="font-medium text-slate-900">
                                                {recommendation.service_name}
                                            </span>
                                            {recommendation.resource_id && (
                                                <span className="text-xs text-slate-500">
                                                    {truncateText(recommendation.resource_id, 30)}
                                                </span>
                                            )}
                                        </div>
                                    </td>
                                    <td className="py-3 px-4 text-sm text-slate-700">
                                        <div className="max-w-xs">
                                            {truncateText(recommendation.title, 60)}
                                        </div>
                                    </td>
                                    <td className="py-3 px-4 text-sm text-slate-700">
                                        <div className="max-w-xs">
                                            {truncateText(recommendation.description, 80)}
                                        </div>
                                    </td>
                                    <td className="py-3 px-4 text-sm">
                                        <div className="flex flex-col">
                                            <span className="font-medium text-green-600">
                                                {formatCurrency(recommendation.potential_savings)}
                                            </span>
                                            <span className="text-xs text-slate-500">
                                                {recommendation.savings_percent.toFixed(1)}% savings
                                            </span>
                                        </div>
                                    </td>
                                    <td className="py-3 px-4">
                                        <Badge className={`severity-badge ${getPriorityColor(recommendation.priority)}`}>
                                            {recommendation.priority}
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
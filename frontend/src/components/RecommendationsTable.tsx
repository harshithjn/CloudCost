import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { formatCurrency, getPriorityColor, truncateText } from '@/lib/utils';
import { Recommendation } from '@/types/api';
import { Lightbulb, CheckCircle } from 'lucide-react';

interface RecommendationsTableProps {
    data: Recommendation[];
    loading?: boolean;
}

export default function RecommendationsTable({ data, loading = false }: RecommendationsTableProps) {
    if (loading) {
        return (
            <Card className="data-table">
                <CardHeader>
                    <CardTitle className="flex items-center space-x-2">
                        <Lightbulb className="h-5 w-5 text-yellow-400" />
                        <span className="text-white">Recommendations</span>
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
                        <span className="text-white">Recommendations</span>
                    </CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="text-center py-8">
                        <div className="text-gray-300">No recommendations available</div>
                        <div className="text-sm text-gray-400 mt-1">Your infrastructure is optimized</div>
                    </div>
                </CardContent>
            </Card>
        );
    }

    return (
        <Card className="data-table animate-fade-in-up">
            <CardHeader>
                <CardTitle className="flex items-center space-x-2">
                    <Lightbulb className="h-5 w-5 text-yellow-400" />
                    <span className="text-foreground">Recommendations</span>
                </CardTitle>
            </CardHeader>
            <CardContent>
                <div className="overflow-x-auto">
                    <table className="w-full">
                        <thead>
                            <tr className="border-b border-border">
                                <th className="text-left py-3 px-4 font-medium text-gray-400">Service / Resource</th>
                                <th className="text-left py-3 px-4 font-medium text-gray-400">Issue Detected</th>
                                <th className="text-left py-3 px-4 font-medium text-gray-400">Suggested Action</th>
                                <th className="text-left py-3 px-4 font-medium text-gray-400">Estimated Savings</th>
                                <th className="text-left py-3 px-4 font-medium text-gray-400">Priority</th>
                            </tr>
                        </thead>
                        <tbody>
                            {data.map((recommendation, index) => (
                                <tr
                                    key={recommendation.id}
                                    className="border-b border-border/50 hover:bg-gray-800/30 transition-colors animate-slide-in-left"
                                    style={{ animationDelay: `${index * 0.1}s` }}
                                >
                                    <td className="py-3 px-4 text-sm">
                                        <div className="flex flex-col">
                                            <span className="font-medium text-white">
                                                {recommendation.service_name}
                                            </span>
                                            {recommendation.resource_id && (
                                                <span className="text-xs text-gray-400">
                                                    {truncateText(recommendation.resource_id, 30)}
                                                </span>
                                            )}
                                        </div>
                                    </td>
                                    <td className="py-3 px-4 text-sm text-white">
                                        <div className="max-w-xs">
                                            {truncateText(recommendation.title, 60)}
                                        </div>
                                    </td>
                                    <td className="py-3 px-4 text-sm text-gray-300">
                                        <div className="max-w-xs">
                                            {truncateText(recommendation.description, 80)}
                                        </div>
                                    </td>
                                    <td className="py-3 px-4 text-sm">
                                        <div className="flex flex-col">
                                            <span className="font-medium text-green-400">
                                                {formatCurrency(recommendation.potential_savings)}
                                            </span>
                                            <span className="text-xs text-gray-400">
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
import { Link } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import Header from '@/layout/Header';
import {
    BarChart3,
    Eye,
    AlertTriangle,
    Zap,
    ArrowRight,
    Database,
    TrendingUp,
    Settings
} from 'lucide-react';

export default function Landing() {
    return (
        <div className="min-h-screen bg-white">
            <Header />

            {/* Hero Section */}
            <section className="relative overflow-hidden bg-slate-50 py-20">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center">
                        <h1 className="text-4xl font-bold tracking-tight text-slate-900 sm:text-6xl">
                            CloudCost
                        </h1>
                        <p className="mt-6 text-xl leading-8 text-slate-600 max-w-3xl mx-auto">
                            Cloud-native cost visibility and optimization for AWS infrastructure
                        </p>
                        <p className="mt-4 text-lg text-slate-500 max-w-2xl mx-auto">
                            Gain complete visibility into your AWS spending, detect cost anomalies,
                            and implement intelligent automation to optimize your cloud infrastructure costs.
                        </p>
                        <div className="mt-10 flex items-center justify-center gap-x-6">
                            <Button asChild size="lg">
                                <Link to="/dashboard" className="flex items-center space-x-2">
                                    <span>Enter Dashboard</span>
                                    <ArrowRight className="h-4 w-4" />
                                </Link>
                            </Button>
                        </div>
                    </div>
                </div>
            </section>

            {/* Feature Highlights */}
            <section className="py-20">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16">
                        <h2 className="text-3xl font-bold text-slate-900">
                            Complete Cost Optimization Platform
                        </h2>
                        <p className="mt-4 text-lg text-slate-600">
                            Built for engineers and platform teams who need actionable cost insights
                        </p>
                    </div>

                    <div className="grid grid-cols-1 gap-8 md:grid-cols-3">
                        {/* Cost Visibility */}
                        <Card className="border-slate-200 hover:shadow-lg transition-shadow">
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-blue-100 p-3">
                                        <Eye className="h-6 w-6 text-blue-600" />
                                    </div>
                                    <CardTitle className="text-xl">Cost Visibility</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-slate-600 leading-relaxed">
                                    Real-time visibility into your AWS spending with detailed breakdowns
                                    by service, resource, and time period. Track daily trends and identify
                                    spending patterns across your entire infrastructure.
                                </p>
                                <ul className="mt-4 space-y-2 text-sm text-slate-500">
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-blue-600 rounded-full"></div>
                                        <span>Service-level cost breakdown</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-blue-600 rounded-full"></div>
                                        <span>Daily spending trends</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-blue-600 rounded-full"></div>
                                        <span>Historical cost analysis</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Waste Detection */}
                        <Card className="border-slate-200 hover:shadow-lg transition-shadow">
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-orange-100 p-3">
                                        <AlertTriangle className="h-6 w-6 text-orange-600" />
                                    </div>
                                    <CardTitle className="text-xl">Waste Detection</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-slate-600 leading-relaxed">
                                    Intelligent algorithms detect cost spikes, underutilized resources,
                                    and optimization opportunities. Get actionable recommendations to
                                    reduce waste and improve cost efficiency.
                                </p>
                                <ul className="mt-4 space-y-2 text-sm text-slate-500">
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-orange-600 rounded-full"></div>
                                        <span>Automated spike detection</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-orange-600 rounded-full"></div>
                                        <span>Underutilization analysis</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-orange-600 rounded-full"></div>
                                        <span>FinOps recommendations</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Intelligent Automation */}
                        <Card className="border-slate-200 hover:shadow-lg transition-shadow">
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-green-100 p-3">
                                        <Zap className="h-6 w-6 text-green-600" />
                                    </div>
                                    <CardTitle className="text-xl">Intelligent Automation</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-slate-600 leading-relaxed">
                                    Automated cost optimization with safety-first design. Schedule
                                    resource shutdowns, implement right-sizing recommendations,
                                    and track savings with comprehensive audit trails.
                                </p>
                                <ul className="mt-4 space-y-2 text-sm text-slate-500">
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-green-600 rounded-full"></div>
                                        <span>Scheduled resource management</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-green-600 rounded-full"></div>
                                        <span>Safety-first automation</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-green-600 rounded-full"></div>
                                        <span>Savings tracking</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>
                    </div>
                </div>
            </section>

            {/* Architecture Snapshot */}
            <section className="py-20 bg-slate-50">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16">
                        <h2 className="text-3xl font-bold text-slate-900">
                            Architecture Overview
                        </h2>
                        <p className="mt-4 text-lg text-slate-600">
                            Cloud-native architecture built for scale and reliability
                        </p>
                    </div>

                    <div className="relative">
                        <div className="grid grid-cols-1 md:grid-cols-4 gap-8 items-center">
                            {/* AWS CUR */}
                            <div className="text-center">
                                <div className="mx-auto w-16 h-16 bg-blue-100 rounded-lg flex items-center justify-center mb-4">
                                    <Database className="h-8 w-8 text-blue-600" />
                                </div>
                                <h3 className="font-semibold text-slate-900">AWS CUR</h3>
                                <p className="text-sm text-slate-600 mt-2">
                                    Cost & Usage Reports from S3
                                </p>
                            </div>

                            {/* Arrow */}
                            <div className="hidden md:flex justify-center">
                                <ArrowRight className="h-6 w-6 text-slate-400" />
                            </div>

                            {/* Analytics Engine */}
                            <div className="text-center">
                                <div className="mx-auto w-16 h-16 bg-green-100 rounded-lg flex items-center justify-center mb-4">
                                    <TrendingUp className="h-8 w-8 text-green-600" />
                                </div>
                                <h3 className="font-semibold text-slate-900">Analytics Engine</h3>
                                <p className="text-sm text-slate-600 mt-2">
                                    DuckDB processing & PostgreSQL storage
                                </p>
                            </div>

                            {/* Arrow */}
                            <div className="hidden md:flex justify-center">
                                <ArrowRight className="h-6 w-6 text-slate-400" />
                            </div>

                            {/* Insights & Automation */}
                            <div className="text-center">
                                <div className="mx-auto w-16 h-16 bg-purple-100 rounded-lg flex items-center justify-center mb-4">
                                    <Settings className="h-8 w-8 text-purple-600" />
                                </div>
                                <h3 className="font-semibold text-slate-900">Insights & Automation</h3>
                                <p className="text-sm text-slate-600 mt-2">
                                    Recommendations & automated optimization
                                </p>
                            </div>
                        </div>
                    </div>

                    <div className="mt-16 text-center">
                        <div className="inline-flex items-center space-x-4 text-sm text-slate-600">
                            <span className="flex items-center space-x-2">
                                <div className="h-2 w-2 bg-blue-600 rounded-full"></div>
                                <span>Real-time Processing</span>
                            </span>
                            <span className="flex items-center space-x-2">
                                <div className="h-2 w-2 bg-green-600 rounded-full"></div>
                                <span>Scalable Architecture</span>
                            </span>
                            <span className="flex items-center space-x-2">
                                <div className="h-2 w-2 bg-purple-600 rounded-full"></div>
                                <span>Production Ready</span>
                            </span>
                        </div>
                    </div>
                </div>
            </section>

            {/* CTA Section */}
            <section className="py-20">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center">
                        <h2 className="text-3xl font-bold text-slate-900">
                            Ready to optimize your cloud costs?
                        </h2>
                        <p className="mt-4 text-lg text-slate-600 max-w-2xl mx-auto">
                            Get started with CloudCost and take control of your AWS infrastructure spending.
                        </p>
                        <div className="mt-8">
                            <Button asChild size="lg">
                                <Link to="/dashboard" className="flex items-center space-x-2">
                                    <BarChart3 className="h-5 w-5" />
                                    <span>Enter Dashboard</span>
                                </Link>
                            </Button>
                        </div>
                    </div>
                </div>
            </section>

            {/* Footer */}
            <footer className="border-t border-slate-200 py-8">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center text-slate-500">
                        <p>&copy; 2025 CloudCost. Built for engineers, by engineers.</p>
                    </div>
                </div>
            </footer>
        </div>
    );
}
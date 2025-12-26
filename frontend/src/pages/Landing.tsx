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
    Cloud,
    Cpu,
    Activity,
    Target,
    ExternalLink,
    CheckCircle,
    Users,
    Building2,
    Github,
    Globe
} from 'lucide-react';

export default function Landing() {
    return (
        <div className="min-h-screen bg-black">
            <Header />

            {/* Hero Section */}
            <section className="relative overflow-hidden bg-black py-20 lg:py-32">
                <div className="absolute inset-0 bg-grid-white/[0.02] bg-[size:50px_50px]" />
                <div className="absolute inset-0 bg-gradient-to-t from-black/80 to-transparent" />

                <div className="relative mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center animate-fade-in-up">
                        <div className="mb-8 inline-flex items-center rounded-full bg-blue-500/10 px-4 py-2 text-sm text-blue-400 border border-blue-500/20">
                            <Zap className="mr-2 h-4 w-4" />
                            Enterprise-Grade Cloud Cost Optimization
                        </div>

                        <h1 className="text-4xl font-bold tracking-tight text-white sm:text-6xl lg:text-7xl">
                            <span className="bg-gradient-to-r from-blue-400 to-cyan-400 bg-clip-text text-transparent">
                                CloudCost
                            </span>
                            <br />
                            <span className="text-3xl sm:text-4xl lg:text-5xl text-gray-300">
                                Intelligence Platform
                            </span>
                        </h1>

                        <p className="mt-6 text-xl leading-8 text-gray-300 max-w-3xl mx-auto">
                            Transform your AWS infrastructure with AI-powered cost optimization,
                            real-time monitoring, and intelligent automation that scales with your business.
                        </p>

                        <div className="mt-10 flex flex-col sm:flex-row items-center justify-center gap-4">
                            <Button asChild size="lg" className="group bg-blue-600 hover:bg-blue-700 text-white">
                                <Link to="/dashboard" className="flex items-center space-x-2">
                                    <BarChart3 className="h-5 w-5" />
                                    <span>Launch Dashboard</span>
                                    <ArrowRight className="h-4 w-4 group-hover:translate-x-1 transition-transform" />
                                </Link>
                            </Button>

                            <Button asChild variant="outline" size="lg" className="group border-gray-700 bg-gray-900 text-white hover:bg-gray-800">
                                <a
                                    href="http://localhost:3000"
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="flex items-center space-x-2"
                                >
                                    <Activity className="h-5 w-5" />
                                    <span>View Grafana</span>
                                    <ExternalLink className="h-4 w-4 group-hover:translate-x-1 transition-transform" />
                                </a>
                            </Button>
                        </div>

                        <div className="mt-12 flex items-center justify-center space-x-8 text-sm text-gray-400">
                            <div className="flex items-center space-x-2">
                                <CheckCircle className="h-4 w-4 text-green-500" />
                                <span>Real-time Analytics</span>
                            </div>
                            <div className="flex items-center space-x-2">
                                <CheckCircle className="h-4 w-4 text-green-500" />
                                <span>AI-Powered Insights</span>
                            </div>
                            <div className="flex items-center space-x-2">
                                <CheckCircle className="h-4 w-4 text-green-500" />
                                <span>Enterprise Security</span>
                            </div>
                        </div>

                        {/* Developer Attribution */}
                        <div className="mt-8 flex items-center justify-center space-x-4 text-sm">
                            <span className="text-gray-500">Built by</span>
                            <a
                                href="https://www.harshithj.me"
                                target="_blank"
                                rel="noopener noreferrer"
                                className="group flex items-center space-x-2 text-blue-400 hover:text-blue-300 transition-colors"
                            >
                                <span className="font-medium">Harshith J</span>
                                <ExternalLink className="h-3 w-3 group-hover:translate-x-1 transition-transform" />
                            </a>
                            <span className="text-gray-500">•</span>
                            <a
                                href="https://github.com/harshithjn/CloudCost"
                                target="_blank"
                                rel="noopener noreferrer"
                                className="group flex items-center space-x-2 text-gray-400 hover:text-white transition-colors"
                            >
                                <Github className="h-4 w-4" />
                                <span>Open Source</span>
                                <ExternalLink className="h-3 w-3 group-hover:translate-x-1 transition-transform" />
                            </a>
                        </div>
                    </div>
                </div>
            </section>

            {/* Core Features */}
            <section className="py-20 bg-black">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16 animate-fade-in-up">
                        <h2 className="text-3xl font-bold text-white lg:text-4xl">
                            Complete Cost Intelligence Suite
                        </h2>
                        <p className="mt-4 text-lg text-gray-400 max-w-2xl mx-auto">
                            Built for engineering teams who demand precision, scalability, and actionable insights
                        </p>
                    </div>

                    <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
                        {/* Real-time Visibility */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-left shadow-xl">
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-blue-500/10 p-3 border border-blue-500/20">
                                        <Eye className="h-6 w-6 text-blue-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Real-time Visibility</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 leading-relaxed mb-4">
                                    Comprehensive AWS spending visibility with millisecond-precision tracking.
                                    Monitor costs across services, regions, and teams with intelligent categorization.
                                </p>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-blue-400 rounded-full"></div>
                                        <span>Multi-dimensional cost breakdown</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-blue-400 rounded-full"></div>
                                        <span>Real-time spend tracking</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-blue-400 rounded-full"></div>
                                        <span>Historical trend analysis</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-blue-400 rounded-full"></div>
                                        <span>Custom reporting dashboards</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* AI-Powered Detection */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-fade-in-up shadow-xl" style={{ animationDelay: '0.2s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-orange-500/10 p-3 border border-orange-500/20">
                                        <AlertTriangle className="h-6 w-6 text-orange-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">AI-Powered Detection</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 leading-relaxed mb-4">
                                    Machine learning algorithms detect anomalies, predict cost spikes, and identify
                                    optimization opportunities before they impact your budget.
                                </p>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-orange-400 rounded-full"></div>
                                        <span>Predictive cost modeling</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-orange-400 rounded-full"></div>
                                        <span>Anomaly detection engine</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-orange-400 rounded-full"></div>
                                        <span>Resource utilization analysis</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-orange-400 rounded-full"></div>
                                        <span>Smart alerting system</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Intelligent Automation */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-right shadow-xl" style={{ animationDelay: '0.4s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-green-500/10 p-3 border border-green-500/20">
                                        <Zap className="h-6 w-6 text-green-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Intelligent Automation</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 leading-relaxed mb-4">
                                    Automated optimization with enterprise-grade safety controls. Implement
                                    cost-saving measures while maintaining system reliability and performance.
                                </p>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-green-400 rounded-full"></div>
                                        <span>Automated resource scaling</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-green-400 rounded-full"></div>
                                        <span>Policy-driven optimization</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-green-400 rounded-full"></div>
                                        <span>Safety-first execution</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <div className="h-1.5 w-1.5 bg-green-400 rounded-full"></div>
                                        <span>ROI tracking & reporting</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>
                    </div>
                </div>
            </section>

            {/* How It Works */}
            <section className="py-20 bg-gray-900/30">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16 animate-fade-in-up">
                        <h2 className="text-3xl font-bold text-white lg:text-4xl">
                            Enterprise Architecture
                        </h2>
                        <p className="mt-4 text-lg text-gray-400 max-w-2xl mx-auto">
                            Cloud-native platform designed for scale, security, and performance
                        </p>
                    </div>

                    <div className="relative">
                        <div className="grid grid-cols-1 md:grid-cols-5 gap-8 items-center">
                            {/* AWS Data Sources */}
                            <div className="text-center animate-slide-in-left">
                                <div className="mx-auto w-16 h-16 bg-blue-500/10 rounded-lg flex items-center justify-center mb-4 border border-blue-500/20 animate-float">
                                    <Database className="h-8 w-8 text-blue-400" />
                                </div>
                                <h3 className="font-semibold text-white">AWS Data Sources</h3>
                                <p className="text-sm text-gray-400 mt-2">
                                    CUR, CloudWatch, Cost Explorer
                                </p>
                            </div>

                            {/* Arrow */}
                            <div className="hidden md:flex justify-center">
                                <ArrowRight className="h-6 w-6 text-gray-600 animate-pulse-slow" />
                            </div>

                            {/* Processing Engine */}
                            <div className="text-center animate-fade-in-up" style={{ animationDelay: '0.2s' }}>
                                <div className="mx-auto w-16 h-16 bg-green-500/10 rounded-lg flex items-center justify-center mb-4 border border-green-500/20 animate-float" style={{ animationDelay: '1s' }}>
                                    <Cpu className="h-8 w-8 text-green-400" />
                                </div>
                                <h3 className="font-semibold text-white">Processing Engine</h3>
                                <p className="text-sm text-gray-400 mt-2">
                                    DuckDB + PostgreSQL
                                </p>
                            </div>

                            {/* Arrow */}
                            <div className="hidden md:flex justify-center">
                                <ArrowRight className="h-6 w-6 text-gray-600 animate-pulse-slow" />
                            </div>

                            {/* Intelligence Layer */}
                            <div className="text-center animate-slide-in-right" style={{ animationDelay: '0.4s' }}>
                                <div className="mx-auto w-16 h-16 bg-purple-500/10 rounded-lg flex items-center justify-center mb-4 border border-purple-500/20 animate-float" style={{ animationDelay: '2s' }}>
                                    <Zap className="h-8 w-8 text-purple-400" />
                                </div>
                                <h3 className="font-semibold text-white">Intelligence Layer</h3>
                                <p className="text-sm text-gray-400 mt-2">
                                    AI/ML + Automation
                                </p>
                            </div>
                        </div>

                        <div className="mt-16 text-center">
                            <div className="inline-flex flex-wrap items-center justify-center gap-6 text-sm text-gray-400">
                                <span className="flex items-center space-x-2">
                                    <div className="h-2 w-2 bg-blue-400 rounded-full animate-pulse"></div>
                                    <span>Real-time Processing</span>
                                </span>
                                <span className="flex items-center space-x-2">
                                    <div className="h-2 w-2 bg-green-400 rounded-full animate-pulse"></div>
                                    <span>Scalable Architecture</span>
                                </span>
                                <span className="flex items-center space-x-2">
                                    <div className="h-2 w-2 bg-purple-400 rounded-full animate-pulse"></div>
                                    <span>Enterprise Security</span>
                                </span>
                                <span className="flex items-center space-x-2">
                                    <div className="h-2 w-2 bg-orange-400 rounded-full animate-pulse"></div>
                                    <span>Open Source</span>
                                </span>
                            </div>
                        </div>
                    </div>
                </div>
            </section>

            {/* Use Cases */}
            <section className="py-20 bg-black">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16 animate-fade-in-up">
                        <h2 className="text-3xl font-bold text-white lg:text-4xl">
                            Real-World Applications
                        </h2>
                        <p className="mt-4 text-lg text-gray-400 max-w-2xl mx-auto">
                            How teams use CloudCost to optimize their cloud infrastructure
                        </p>
                    </div>

                    <div className="grid grid-cols-1 gap-8 lg:grid-cols-2">
                        {/* Enterprise Use Case */}
                        <Card className="bg-gray-900/80 border-gray-800 p-8 animate-slide-in-left shadow-xl">
                            <div className="flex items-start space-x-4">
                                <div className="rounded-lg bg-blue-500/10 p-3 border border-blue-500/20">
                                    <Building2 className="h-6 w-6 text-blue-400" />
                                </div>
                                <div>
                                    <h3 className="text-xl font-semibold text-white mb-2">Enterprise FinOps</h3>
                                    <p className="text-gray-300 mb-4">
                                        Large enterprises use CloudCost to implement comprehensive FinOps practices,
                                        achieving significant cost reductions while maintaining operational excellence.
                                    </p>
                                    <ul className="space-y-2 text-sm text-gray-400">
                                        <li className="flex items-center space-x-2">
                                            <Target className="h-4 w-4 text-blue-400" />
                                            <span>Multi-account cost governance</span>
                                        </li>
                                        <li className="flex items-center space-x-2">
                                            <Target className="h-4 w-4 text-blue-400" />
                                            <span>Automated budget enforcement</span>
                                        </li>
                                        <li className="flex items-center space-x-2">
                                            <Target className="h-4 w-4 text-blue-400" />
                                            <span>Executive reporting dashboards</span>
                                        </li>
                                    </ul>
                                </div>
                            </div>
                        </Card>

                        {/* Startup Use Case */}
                        <Card className="bg-gray-900/80 border-gray-800 p-8 animate-slide-in-right shadow-xl">
                            <div className="flex items-start space-x-4">
                                <div className="rounded-lg bg-green-500/10 p-3 border border-green-500/20">
                                    <Users className="h-6 w-6 text-green-400" />
                                </div>
                                <div>
                                    <h3 className="text-xl font-semibold text-white mb-2">High-Growth Startups</h3>
                                    <p className="text-gray-300 mb-4">
                                        Fast-growing companies leverage CloudCost to scale efficiently, preventing
                                        cost overruns while maintaining rapid development velocity.
                                    </p>
                                    <ul className="space-y-2 text-sm text-gray-400">
                                        <li className="flex items-center space-x-2">
                                            <Target className="h-4 w-4 text-green-400" />
                                            <span>Development environment optimization</span>
                                        </li>
                                        <li className="flex items-center space-x-2">
                                            <Target className="h-4 w-4 text-green-400" />
                                            <span>Automated resource scheduling</span>
                                        </li>
                                        <li className="flex items-center space-x-2">
                                            <Target className="h-4 w-4 text-green-400" />
                                            <span>Cost-aware deployment pipelines</span>
                                        </li>
                                    </ul>
                                </div>
                            </div>
                        </Card>
                    </div>
                </div>
            </section>

            {/* Footer */}
            <footer className="border-t border-gray-800 py-12 bg-black">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center">
                        <div className="flex items-center justify-center space-x-2 mb-4">
                            <Cloud className="h-6 w-6 text-blue-400" />
                            <span className="text-xl font-bold text-white">CloudCost</span>
                        </div>
                        <p className="text-gray-400 mb-6">
                            Open-source cloud cost optimization platform
                        </p>

                        {/* Developer Links */}
                        <div className="flex items-center justify-center space-x-6 mb-6">
                            <a
                                href="https://github.com/harshithjn/CloudCost"
                                target="_blank"
                                rel="noopener noreferrer"
                                className="group flex items-center space-x-2 text-gray-400 hover:text-white transition-colors duration-200"
                            >
                                <Github className="h-5 w-5 group-hover:scale-110 transition-transform" />
                                <span>View Source Code</span>
                                <ExternalLink className="h-4 w-4 group-hover:translate-x-1 transition-transform" />
                            </a>
                            <div className="h-4 w-px bg-gray-700"></div>
                            <a
                                href="https://www.harshithj.me"
                                target="_blank"
                                rel="noopener noreferrer"
                                className="group flex items-center space-x-2 text-gray-400 hover:text-white transition-colors duration-200"
                            >
                                <Globe className="h-5 w-5 group-hover:scale-110 transition-transform" />
                                <span>Developer Portfolio</span>
                                <ExternalLink className="h-4 w-4 group-hover:translate-x-1 transition-transform" />
                            </a>
                        </div>

                        <p className="text-sm text-gray-500">
                            &copy; 2025 CloudCost Intelligence Platform. Built by{' '}
                            <a
                                href="https://www.harshithj.me"
                                target="_blank"
                                rel="noopener noreferrer"
                                className="text-blue-400 hover:text-blue-300 transition-colors"
                            >
                                Harshith J
                            </a>
                            {' '}for the cloud-native community.
                        </p>
                    </div>
                </div>
            </footer>
        </div>
    );
}
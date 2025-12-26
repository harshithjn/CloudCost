import { Link } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import Header from '@/layout/Header';
import {
    ArrowRight,
    Database,
    Cpu,
    Cloud,
    Zap,
    Activity,
    BarChart3,
    AlertTriangle,
    TrendingUp,
    ExternalLink,
    CheckCircle,
    Server,
    GitBranch,
    Gauge,
    Terminal,
    Play,
    Settings,
    Download,
    FileText,
    Rocket
} from 'lucide-react';

export default function Architecture() {
    return (
        <div className="min-h-screen bg-black">
            <Header />

            {/* Hero Section */}
            <section className="relative overflow-hidden bg-black py-20">
                <div className="absolute inset-0 bg-grid-white/[0.02] bg-[size:50px_50px]" />
                <div className="absolute inset-0 bg-gradient-to-t from-black/80 to-transparent" />

                <div className="relative mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center animate-fade-in-up">
                        <h1 className="text-4xl font-bold tracking-tight text-white sm:text-6xl">
                            <span className="bg-gradient-to-r from-blue-400 to-cyan-400 bg-clip-text text-transparent">
                                System Architecture
                            </span>
                        </h1>
                        <p className="mt-6 text-xl leading-8 text-gray-300 max-w-3xl mx-auto">
                            Deep dive into CloudCost's enterprise-grade architecture, designed for scale,
                            security, and real-time cost intelligence.
                        </p>

                        <div className="mt-10 flex flex-col sm:flex-row items-center justify-center gap-4">
                            <Button asChild size="lg" className="group bg-blue-600 hover:bg-blue-700 text-white">
                                <Link to="/dashboard" className="flex items-center space-x-2">
                                    <Gauge className="h-5 w-5" />
                                    <span>View Live System</span>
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
                                    <span>Grafana Monitoring</span>
                                    <ExternalLink className="h-4 w-4 group-hover:translate-x-1 transition-transform" />
                                </a>
                            </Button>
                        </div>
                    </div>
                </div>
            </section>
            {/* Architecture Overview */}
            <section className="py-20 bg-black">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16 animate-fade-in-up">
                        <h2 className="text-3xl font-bold text-white lg:text-4xl">
                            Cloud-Native Architecture
                        </h2>
                        <p className="mt-4 text-lg text-gray-400 max-w-2xl mx-auto">
                            Microservices-based platform built for enterprise scale and reliability
                        </p>
                    </div>

                    <div className="relative">
                        <div className="grid grid-cols-1 md:grid-cols-6 gap-8 items-center">
                            {/* Data Ingestion */}
                            <div className="text-center animate-slide-in-left">
                                <div className="mx-auto w-16 h-16 bg-blue-500/10 rounded-lg flex items-center justify-center mb-4 border border-blue-500/20 animate-float">
                                    <Database className="h-8 w-8 text-blue-400" />
                                </div>
                                <h3 className="font-semibold text-white">Data Ingestion</h3>
                                <p className="text-sm text-gray-400 mt-2">
                                    AWS CUR, CloudWatch
                                </p>
                            </div>

                            <div className="hidden md:flex justify-center">
                                <ArrowRight className="h-6 w-6 text-gray-600 animate-pulse-slow" />
                            </div>

                            {/* Processing */}
                            <div className="text-center animate-fade-in-up" style={{ animationDelay: '0.2s' }}>
                                <div className="mx-auto w-16 h-16 bg-green-500/10 rounded-lg flex items-center justify-center mb-4 border border-green-500/20 animate-float" style={{ animationDelay: '1s' }}>
                                    <Cpu className="h-8 w-8 text-green-400" />
                                </div>
                                <h3 className="font-semibold text-white">Processing</h3>
                                <p className="text-sm text-gray-400 mt-2">
                                    DuckDB Engine
                                </p>
                            </div>

                            <div className="hidden md:flex justify-center">
                                <ArrowRight className="h-6 w-6 text-gray-600 animate-pulse-slow" />
                            </div>

                            {/* Analytics */}
                            <div className="text-center animate-slide-in-right" style={{ animationDelay: '0.4s' }}>
                                <div className="mx-auto w-16 h-16 bg-purple-500/10 rounded-lg flex items-center justify-center mb-4 border border-purple-500/20 animate-float" style={{ animationDelay: '2s' }}>
                                    <BarChart3 className="h-8 w-8 text-purple-400" />
                                </div>
                                <h3 className="font-semibold text-white">Analytics</h3>
                                <p className="text-sm text-gray-400 mt-2">
                                    ML & Insights
                                </p>
                            </div>

                            <div className="hidden md:flex justify-center">
                                <ArrowRight className="h-6 w-6 text-gray-600 animate-pulse-slow" />
                            </div>

                            {/* Automation */}
                            <div className="text-center animate-slide-in-left" style={{ animationDelay: '0.6s' }}>
                                <div className="mx-auto w-16 h-16 bg-orange-500/10 rounded-lg flex items-center justify-center mb-4 border border-orange-500/20 animate-float" style={{ animationDelay: '3s' }}>
                                    <Zap className="h-8 w-8 text-orange-400" />
                                </div>
                                <h3 className="font-semibold text-white">Automation</h3>
                                <p className="text-sm text-gray-400 mt-2">
                                    Cost Optimization
                                </p>
                            </div>
                        </div>
                    </div>
                </div>
            </section>
            {/* Implementation Steps */}
            <section className="py-20 bg-gray-900/30">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16 animate-fade-in-up">
                        <h2 className="text-3xl font-bold text-white lg:text-4xl">
                            Implementation Guide
                        </h2>
                        <p className="mt-4 text-lg text-gray-400 max-w-2xl mx-auto">
                            Step-by-step guide to deploy CloudCost in your organization
                        </p>
                    </div>

                    <div className="grid grid-cols-1 gap-8 lg:grid-cols-2 xl:grid-cols-3">
                        {/* Step 1 */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-left shadow-xl">
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-blue-500/10 p-3 border border-blue-500/20">
                                        <Download className="h-6 w-6 text-blue-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Step 1: Clone Repository</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Get the CloudCost source code and set up your development environment.
                                </p>
                                <div className="bg-black/50 rounded-lg p-3 mb-4">
                                    <code className="text-green-400 text-sm">
                                        git clone https://github.com/your-org/cloudcost.git<br />
                                        cd cloudcost
                                    </code>
                                </div>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-blue-400" />
                                        <span>Clone the repository</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-blue-400" />
                                        <span>Navigate to project directory</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Step 2 */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-fade-in-up shadow-xl" style={{ animationDelay: '0.2s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-green-500/10 p-3 border border-green-500/20">
                                        <Settings className="h-6 w-6 text-green-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Step 2: Environment Setup</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Configure environment variables and install dependencies.
                                </p>
                                <div className="bg-black/50 rounded-lg p-3 mb-4">
                                    <code className="text-green-400 text-sm">
                                        cp .env.example .env<br />
                                        # Edit .env with your AWS credentials
                                    </code>
                                </div>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-green-400" />
                                        <span>Configure AWS credentials</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-green-400" />
                                        <span>Set database connection</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Step 3 */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-right shadow-xl" style={{ animationDelay: '0.4s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-purple-500/10 p-3 border border-purple-500/20">
                                        <Database className="h-6 w-6 text-purple-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Step 3: Infrastructure</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Start PostgreSQL database and Grafana monitoring.
                                </p>
                                <div className="bg-black/50 rounded-lg p-3 mb-4">
                                    <code className="text-green-400 text-sm">
                                        make docker-up<br />
                                        # Starts PostgreSQL + Grafana
                                    </code>
                                </div>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-purple-400" />
                                        <span>PostgreSQL database</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-purple-400" />
                                        <span>Grafana dashboards</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Step 4 */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-left shadow-xl" style={{ animationDelay: '0.6s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-orange-500/10 p-3 border border-orange-500/20">
                                        <FileText className="h-6 w-6 text-orange-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Step 4: Sample Data</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Generate sample AWS CUR data for testing and development.
                                </p>
                                <div className="bg-black/50 rounded-lg p-3 mb-4">
                                    <code className="text-green-400 text-sm">
                                        make generate-data<br />
                                        make run-ingestion
                                    </code>
                                </div>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-orange-400" />
                                        <span>Generate CUR data</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-orange-400" />
                                        <span>Process data pipeline</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Step 5 */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-fade-in-up shadow-xl" style={{ animationDelay: '0.8s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-cyan-500/10 p-3 border border-cyan-500/20">
                                        <Server className="h-6 w-6 text-cyan-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Step 5: Backend Services</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Start the API service and analytics engine.
                                </p>
                                <div className="bg-black/50 rounded-lg p-3 mb-4">
                                    <code className="text-green-400 text-sm">
                                        make run-api<br />
                                        make run-analytics
                                    </code>
                                </div>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-cyan-400" />
                                        <span>RESTful API service</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-cyan-400" />
                                        <span>Analytics processing</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Step 6 */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-right shadow-xl" style={{ animationDelay: '1s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-pink-500/10 p-3 border border-pink-500/20">
                                        <Rocket className="h-6 w-6 text-pink-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Step 6: Launch Frontend</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Start the React frontend and access the platform.
                                </p>
                                <div className="bg-black/50 rounded-lg p-3 mb-4">
                                    <code className="text-green-400 text-sm">
                                        make run-frontend<br />
                                        # Access at localhost:5173
                                    </code>
                                </div>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-pink-400" />
                                        <span>React dashboard</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-pink-400" />
                                        <span>Real-time monitoring</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>
                    </div>
                </div>
            </section>
            {/* Core Components */}
            <section className="py-20 bg-black">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16 animate-fade-in-up">
                        <h2 className="text-3xl font-bold text-white lg:text-4xl">
                            Core Components
                        </h2>
                        <p className="mt-4 text-lg text-gray-400 max-w-2xl mx-auto">
                            Microservices architecture with specialized components for each domain
                        </p>
                    </div>

                    <div className="grid grid-cols-1 gap-8 lg:grid-cols-2 xl:grid-cols-3">
                        {/* Ingestion Service */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-left shadow-xl">
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-blue-500/10 p-3 border border-blue-500/20">
                                        <Database className="h-6 w-6 text-blue-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Ingestion Service</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    High-throughput data ingestion from AWS Cost and Usage Reports with
                                    real-time processing capabilities.
                                </p>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-blue-400" />
                                        <span>S3 event-driven processing</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-blue-400" />
                                        <span>Parquet format optimization</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-blue-400" />
                                        <span>Error handling & retry logic</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Analytics Engine */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-fade-in-up shadow-xl" style={{ animationDelay: '0.2s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-green-500/10 p-3 border border-green-500/20">
                                        <TrendingUp className="h-6 w-6 text-green-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Analytics Engine</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Advanced analytics with DuckDB for fast OLAP queries and
                                    PostgreSQL for persistent storage.
                                </p>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-green-400" />
                                        <span>Sub-second query performance</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-green-400" />
                                        <span>Columnar data processing</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-green-400" />
                                        <span>Time-series aggregations</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Recommendations */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-right shadow-xl" style={{ animationDelay: '0.4s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-purple-500/10 p-3 border border-purple-500/20">
                                        <AlertTriangle className="h-6 w-6 text-purple-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Recommendations</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    ML-powered recommendation engine that identifies cost optimization
                                    opportunities and anomalies.
                                </p>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-purple-400" />
                                        <span>Anomaly detection algorithms</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-purple-400" />
                                        <span>Right-sizing recommendations</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-purple-400" />
                                        <span>Cost spike predictions</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Autoscaler */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-left shadow-xl" style={{ animationDelay: '0.6s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-orange-500/10 p-3 border border-orange-500/20">
                                        <Zap className="h-6 w-6 text-orange-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Autoscaler</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Intelligent autoscaling service that optimizes resource allocation
                                    based on cost and performance metrics.
                                </p>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-orange-400" />
                                        <span>Policy-driven scaling</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-orange-400" />
                                        <span>Multi-metric optimization</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-orange-400" />
                                        <span>Safety guardrails</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Observability */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-fade-in-up shadow-xl" style={{ animationDelay: '0.8s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-cyan-500/10 p-3 border border-cyan-500/20">
                                        <Activity className="h-6 w-6 text-cyan-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Observability</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Comprehensive monitoring and alerting with Grafana dashboards
                                    and Prometheus metrics.
                                </p>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-cyan-400" />
                                        <span>Real-time metrics</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-cyan-400" />
                                        <span>Custom alerting rules</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-cyan-400" />
                                        <span>Performance dashboards</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>

                        {/* Forecasting */}
                        <Card className="bg-gray-900/80 border-gray-800 hover:scale-105 transition-all duration-300 animate-slide-in-right shadow-xl" style={{ animationDelay: '1s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-pink-500/10 p-3 border border-pink-500/20">
                                        <TrendingUp className="h-6 w-6 text-pink-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Forecasting</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <p className="text-gray-300 mb-4">
                                    Python-based forecasting engine using advanced time-series models
                                    for cost prediction and budgeting.
                                </p>
                                <ul className="space-y-2 text-sm text-gray-400">
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-pink-400" />
                                        <span>ARIMA & Prophet models</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-pink-400" />
                                        <span>Seasonal adjustments</span>
                                    </li>
                                    <li className="flex items-center space-x-2">
                                        <CheckCircle className="h-4 w-4 text-pink-400" />
                                        <span>Confidence intervals</span>
                                    </li>
                                </ul>
                            </CardContent>
                        </Card>
                    </div>
                </div>
            </section>
            {/* Technology Stack */}
            <section className="py-20 bg-gray-900/30">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16 animate-fade-in-up">
                        <h2 className="text-3xl font-bold text-white lg:text-4xl">
                            Technology Stack
                        </h2>
                        <p className="mt-4 text-lg text-gray-400 max-w-2xl mx-auto">
                            Modern, battle-tested technologies chosen for performance and reliability
                        </p>
                    </div>

                    <div className="grid grid-cols-1 gap-8 lg:grid-cols-3">
                        {/* Backend */}
                        <Card className="bg-gray-900/80 border-gray-800 animate-slide-in-left shadow-xl">
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-blue-500/10 p-3 border border-blue-500/20">
                                        <Server className="h-6 w-6 text-blue-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Backend Services</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <div className="space-y-4">
                                    <div>
                                        <h4 className="font-semibold text-white mb-2">Languages & Frameworks</h4>
                                        <ul className="space-y-1 text-sm text-gray-400">
                                            <li>• Go (Gin framework)</li>
                                            <li>• Python (FastAPI)</li>
                                            <li>• TypeScript (Node.js)</li>
                                        </ul>
                                    </div>
                                    <div>
                                        <h4 className="font-semibold text-white mb-2">Databases</h4>
                                        <ul className="space-y-1 text-sm text-gray-400">
                                            <li>• PostgreSQL (Primary)</li>
                                            <li>• DuckDB (Analytics)</li>
                                            <li>• Redis (Caching)</li>
                                        </ul>
                                    </div>
                                </div>
                            </CardContent>
                        </Card>

                        {/* Frontend */}
                        <Card className="bg-gray-900/80 border-gray-800 animate-fade-in-up shadow-xl" style={{ animationDelay: '0.2s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-green-500/10 p-3 border border-green-500/20">
                                        <GitBranch className="h-6 w-6 text-green-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Frontend & UI</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <div className="space-y-4">
                                    <div>
                                        <h4 className="font-semibold text-white mb-2">Core Technologies</h4>
                                        <ul className="space-y-1 text-sm text-gray-400">
                                            <li>• React 18 + TypeScript</li>
                                            <li>• Vite (Build tool)</li>
                                            <li>• React Router (Navigation)</li>
                                        </ul>
                                    </div>
                                    <div>
                                        <h4 className="font-semibold text-white mb-2">UI & Styling</h4>
                                        <ul className="space-y-1 text-sm text-gray-400">
                                            <li>• Tailwind CSS</li>
                                            <li>• Radix UI Components</li>
                                            <li>• Recharts (Visualization)</li>
                                        </ul>
                                    </div>
                                </div>
                            </CardContent>
                        </Card>

                        {/* Infrastructure */}
                        <Card className="bg-gray-900/80 border-gray-800 animate-slide-in-right shadow-xl" style={{ animationDelay: '0.4s' }}>
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-purple-500/10 p-3 border border-purple-500/20">
                                        <Cloud className="h-6 w-6 text-purple-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Infrastructure</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <div className="space-y-4">
                                    <div>
                                        <h4 className="font-semibold text-white mb-2">Deployment</h4>
                                        <ul className="space-y-1 text-sm text-gray-400">
                                            <li>• Docker containers</li>
                                            <li>• Kubernetes orchestration</li>
                                            <li>• Terraform (IaC)</li>
                                        </ul>
                                    </div>
                                    <div>
                                        <h4 className="font-semibold text-white mb-2">Monitoring</h4>
                                        <ul className="space-y-1 text-sm text-gray-400">
                                            <li>• Grafana dashboards</li>
                                            <li>• Prometheus metrics</li>
                                            <li>• Custom alerting</li>
                                        </ul>
                                    </div>
                                </div>
                            </CardContent>
                        </Card>
                    </div>
                </div>
            </section>

            {/* Quick Start Commands */}
            <section className="py-20 bg-black">
                <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                    <div className="text-center mb-16 animate-fade-in-up">
                        <h2 className="text-3xl font-bold text-white lg:text-4xl">
                            Quick Start Commands
                        </h2>
                        <p className="mt-4 text-lg text-gray-400 max-w-2xl mx-auto">
                            Get CloudCost running in minutes with these simple commands
                        </p>
                    </div>

                    <div className="max-w-4xl mx-auto">
                        <Card className="bg-gray-900/80 border-gray-800 shadow-xl animate-fade-in-up">
                            <CardHeader>
                                <div className="flex items-center space-x-3">
                                    <div className="rounded-lg bg-green-500/10 p-3 border border-green-500/20">
                                        <Terminal className="h-6 w-6 text-green-400" />
                                    </div>
                                    <CardTitle className="text-xl text-white">Complete Setup</CardTitle>
                                </div>
                            </CardHeader>
                            <CardContent>
                                <div className="bg-black/50 rounded-lg p-6">
                                    <pre className="text-green-400 text-sm overflow-x-auto">
                                        {`# Clone and setup
git clone https://github.com/your-org/cloudcost.git
cd cloudcost
cp .env.example .env

# Start infrastructure
make docker-up

# Generate sample data and process
make generate-data
make run-ingestion

# Start services (in separate terminals)
make run-api          # Terminal 1
make run-frontend     # Terminal 2

# Access applications
# Frontend:  http://localhost:5173
# Grafana:   http://localhost:3000 (admin/admin123)
# API:       http://localhost:8080/health`}
                                    </pre>
                                </div>
                                <div className="mt-6 flex flex-col sm:flex-row gap-4">
                                    <Button asChild className="bg-blue-600 hover:bg-blue-700 text-white">
                                        <Link to="/dashboard" className="flex items-center space-x-2">
                                            <Play className="h-4 w-4" />
                                            <span>View Live Demo</span>
                                        </Link>
                                    </Button>
                                    <Button asChild variant="outline" className="border-gray-700 bg-gray-900 text-white hover:bg-gray-800">
                                        <a
                                            href="http://localhost:3000"
                                            target="_blank"
                                            rel="noopener noreferrer"
                                            className="flex items-center space-x-2"
                                        >
                                            <Activity className="h-4 w-4" />
                                            <span>Open Grafana</span>
                                            <ExternalLink className="h-4 w-4" />
                                        </a>
                                    </Button>
                                </div>
                            </CardContent>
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
                                <GitBranch className="h-5 w-5 group-hover:scale-110 transition-transform" />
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
                                <Cloud className="h-5 w-5 group-hover:scale-110 transition-transform" />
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
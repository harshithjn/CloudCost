import { ReactNode } from 'react';
import Header from './Header';
import { Activity, ExternalLink } from 'lucide-react';
import { Button } from '@/components/ui/button';

interface DashboardLayoutProps {
    children: ReactNode;
}

export default function DashboardLayout({ children }: DashboardLayoutProps) {
    return (
        <div className="min-h-screen bg-black">
            <Header showNavigation />
            <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
                <div className="mb-8 animate-fade-in-up">
                    <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between">
                        <div>
                            <h1 className="text-3xl font-bold text-white">
                                <span className="bg-gradient-to-r from-blue-400 to-cyan-400 bg-clip-text text-transparent">
                                    Cost Intelligence
                                </span>
                                <span className="text-white"> Dashboard</span>
                            </h1>
                            <p className="mt-2 text-gray-400">
                                Real-time AWS infrastructure cost monitoring and optimization insights
                            </p>
                        </div>
                        <div className="mt-4 sm:mt-0">
                            <Button asChild variant="outline" className="group border-gray-700 bg-gray-900 text-white hover:bg-gray-800">
                                <a
                                    href="http://localhost:3000"
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="flex items-center space-x-2"
                                >
                                    <Activity className="h-4 w-4" />
                                    <span>View Grafana</span>
                                    <ExternalLink className="h-4 w-4 group-hover:translate-x-1 transition-transform" />
                                </a>
                            </Button>
                        </div>
                    </div>
                </div>
                <div className="animate-fade-in-up" style={{ animationDelay: '0.2s' }}>
                    {children}
                </div>
            </main>
        </div>
    );
}
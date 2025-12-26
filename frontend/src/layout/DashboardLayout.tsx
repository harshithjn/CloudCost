import { ReactNode } from 'react';
import Header from './Header';

interface DashboardLayoutProps {
    children: ReactNode;
}

export default function DashboardLayout({ children }: DashboardLayoutProps) {
    return (
        <div className="min-h-screen bg-slate-50">
            <Header showNavigation />
            <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
                <div className="mb-8">
                    <h1 className="text-3xl font-bold text-slate-900">Dashboard</h1>
                    <p className="mt-2 text-slate-600">
                        Monitor your AWS infrastructure costs and optimization opportunities
                    </p>
                </div>
                {children}
            </main>
        </div>
    );
}
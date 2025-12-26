import { Link } from 'react-router-dom';
import { BarChart3 } from 'lucide-react';

interface HeaderProps {
    showNavigation?: boolean;
}

export default function Header({ showNavigation = false }: HeaderProps) {
    return (
        <header className="border-b border-slate-200 bg-white">
            <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                <div className="flex h-16 items-center justify-between">
                    <div className="flex items-center">
                        <Link to="/" className="flex items-center space-x-2">
                            <BarChart3 className="h-8 w-8 text-blue-600" />
                            <span className="text-xl font-semibold text-slate-900">CloudCost</span>
                        </Link>
                    </div>

                    {showNavigation && (
                        <nav className="flex items-center space-x-8">
                            <Link
                                to="/dashboard"
                                className="text-slate-700 hover:text-slate-900 font-medium"
                            >
                                Dashboard
                            </Link>
                        </nav>
                    )}
                </div>
            </div>
        </header>
    );
}
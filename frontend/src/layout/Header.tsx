import { Link, useLocation } from 'react-router-dom';
import { BarChart3, Cloud, Activity, ExternalLink } from 'lucide-react';
import { Button } from '@/components/ui/button';

interface HeaderProps {
    showNavigation?: boolean;
}

export default function Header({ showNavigation = true }: HeaderProps) {
    const location = useLocation();

    const isActive = (path: string) => {
        return location.pathname === path;
    };

    return (
        <header className="border-b border-gray-800 bg-black/90 backdrop-blur-sm sticky top-0 z-50">
            <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
                <div className="flex h-16 items-center justify-between">
                    <div className="flex items-center">
                        <Link to="/" className="flex items-center space-x-2 group">
                            <div className="p-1 rounded-lg bg-blue-500/10 group-hover:bg-blue-500/20 transition-colors border border-blue-500/20">
                                <Cloud className="h-6 w-6 text-blue-400" />
                            </div>
                            <span className="text-xl font-bold text-white">CloudCost</span>
                        </Link>
                    </div>

                    {showNavigation && (
                        <nav className="hidden md:flex items-center space-x-8">
                            <Link
                                to="/"
                                className={`font-medium transition-colors hover:text-blue-400 ${isActive('/')
                                        ? 'text-blue-400'
                                        : 'text-gray-300'
                                    }`}
                            >
                                Home
                            </Link>
                            <Link
                                to="/architecture"
                                className={`font-medium transition-colors hover:text-blue-400 ${isActive('/architecture')
                                        ? 'text-blue-400'
                                        : 'text-gray-300'
                                    }`}
                            >
                                Architecture
                            </Link>
                            <Link
                                to="/dashboard"
                                className={`font-medium transition-colors hover:text-blue-400 ${isActive('/dashboard')
                                        ? 'text-blue-400'
                                        : 'text-gray-300'
                                    }`}
                            >
                                Dashboard
                            </Link>
                            <Button asChild variant="outline" size="sm" className="group border-gray-700 bg-gray-900 text-white hover:bg-gray-800">
                                <a
                                    href="http://localhost:3000"
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    className="flex items-center space-x-2"
                                >
                                    <Activity className="h-4 w-4" />
                                    <span>Grafana</span>
                                    <ExternalLink className="h-3 w-3 group-hover:translate-x-0.5 transition-transform" />
                                </a>
                            </Button>
                        </nav>
                    )}

                    {/* Mobile menu button - simplified for now */}
                    <div className="md:hidden">
                        <Button asChild variant="outline" size="sm" className="border-gray-700 bg-gray-900 text-white">
                            <Link to="/dashboard">
                                <BarChart3 className="h-4 w-4" />
                            </Link>
                        </Button>
                    </div>
                </div>
            </div>
        </header>
    );
}
import { Outlet, Link, useNavigate } from 'react-router-dom';
import { LayoutDashboard, Users, Activity, Map, Settings, Menu, Server, Network, ListIcon, Sun, Moon, LogOut, AlertCircle } from 'lucide-react';
import { useState, useEffect } from 'react';
import { useAuthStore } from '../store/authStore';

const MainLayout = () => {
  const [sidebarOpen, setSidebarOpen] = useState(true);
  const navigate = useNavigate();
  const { user, logout } = useAuthStore();

  const handleLogout = () => {
    logout();
    navigate('/login');
  };
  
  // Initialize theme from localStorage or default to dark
  const [theme, setTheme] = useState<'light' | 'dark'>(
    (localStorage.getItem('theme') as 'light' | 'dark') || 'dark'
  );

  useEffect(() => {
    const root = document.documentElement;
    if (theme === 'dark') {
      root.classList.add('dark');
    } else {
      root.classList.remove('dark');
    }
    localStorage.setItem('theme', theme);
  }, [theme]);

  const toggleTheme = () => {
    setTheme(theme === 'dark' ? 'light' : 'dark');
  };

  return (
    <div className="flex h-screen overflow-hidden bg-background">
      {/* Sidebar */}
      <aside
        className={`bg-card border-r border-border transition-all duration-300 ${
          sidebarOpen ? 'w-64' : 'w-20'
        }`}
      >
        <div className="h-16 flex items-center justify-between px-4 border-b border-border">
          {sidebarOpen && (
            <span className="font-bold text-xl text-primary flex items-center gap-2">
              <Activity className="text-primary" />
              NOC Monitor
            </span>
          )}
          <button
            onClick={() => setSidebarOpen(!sidebarOpen)}
            className="p-2 rounded-md hover:bg-accent text-muted-foreground"
            title="Toggle Sidebar"
          >
            <Menu size={20} />
          </button>
        </div>

        <nav className="p-4 space-y-2">
          <Link
            to="/"
            className="flex items-center gap-3 px-3 py-2 rounded-md bg-primary/10 text-primary font-medium"
          >
            <LayoutDashboard size={20} />
            {sidebarOpen && <span>Dashboard</span>}
          </Link>
          <Link
            to="/customers"
            className="flex items-center gap-3 px-3 py-2 rounded-md hover:bg-accent text-muted-foreground transition-colors"
          >
            <Users size={20} />
            {sidebarOpen && <span>Customers</span>}
          </Link>
          <Link
            to="/olts"
            className="flex items-center gap-3 px-3 py-2 rounded-md hover:bg-accent text-muted-foreground transition-colors"
          >
            <Server size={20} />
            {sidebarOpen && <span>OLT Monitoring</span>}
          </Link>
          <Link
            to="/pons"
            className="flex items-center gap-3 px-3 py-2 rounded-md hover:bg-accent text-muted-foreground transition-colors"
          >
            <Network size={20} />
            {sidebarOpen && <span>PON Monitoring</span>}
          </Link>
          <Link
            to="/map"
            className="flex items-center gap-3 px-3 py-2 rounded-md hover:bg-accent text-muted-foreground transition-colors"
          >
            <Map size={20} />
            {sidebarOpen && <span>GIS Map</span>}
          </Link>
          <Link
            to="/events"
            className="flex items-center gap-3 px-3 py-2 rounded-md hover:bg-accent text-muted-foreground transition-colors"
          >
            <ListIcon size={20} />
            {sidebarOpen && <span>Event Logs</span>}
          </Link>
          <Link
            to="/alerts"
            className="flex items-center gap-3 px-3 py-2 rounded-md hover:bg-accent text-muted-foreground transition-colors"
          >
            <AlertCircle size={20} />
            {sidebarOpen && <span>Active Alerts</span>}
          </Link>
          <Link
            to="/settings"
            className="flex items-center gap-3 px-3 py-2 rounded-md hover:bg-accent text-muted-foreground transition-colors"
          >
            <Settings size={20} />
            {sidebarOpen && <span>Settings</span>}
          </Link>
        </nav>
      </aside>

      {/* Main Content */}
      <main className="flex-1 flex flex-col h-screen overflow-hidden relative">
        <header className="h-16 border-b border-border bg-card flex items-center justify-between px-6 z-10">
          <h1 className="text-lg font-semibold">Broadband Monitoring</h1>
          <div className="flex items-center gap-4">
            <button
              onClick={toggleTheme}
              className="p-2 rounded-md hover:bg-accent text-muted-foreground transition-colors"
              title={theme === 'dark' ? "Switch to Light Mode" : "Switch to Dark Mode"}
            >
              {theme === 'dark' ? <Sun size={20} /> : <Moon size={20} />}
            </button>
            <span className="text-sm text-muted-foreground px-3 py-1 bg-accent rounded-full animate-pulse flex items-center gap-2">
              <span className="w-2 h-2 rounded-full bg-green-500"></span> Live Monitoring
            </span>
            <div className="flex items-center gap-2 ml-2 border-l border-border pl-4">
              <div className="w-8 h-8 rounded-full bg-primary/20 flex items-center justify-center text-primary font-bold uppercase" title={user?.name}>
                {user?.name?.charAt(0) || user?.username?.charAt(0) || 'A'}
              </div>
              <button
                onClick={handleLogout}
                className="p-2 rounded-md hover:bg-destructive/10 text-muted-foreground hover:text-destructive transition-colors"
                title="Logout"
              >
                <LogOut size={20} />
              </button>
            </div>
          </div>
        </header>
        <div className="flex-1 overflow-auto p-6">
          <Outlet />
        </div>
      </main>
    </div>
  );
};

export default MainLayout;

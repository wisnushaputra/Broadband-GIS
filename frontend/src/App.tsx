import { Suspense, lazy } from 'react';
import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Loader2 } from 'lucide-react';
import MainLayout from './layouts/MainLayout';
import ErrorBoundary from './components/ErrorBoundary';

import ProtectedRoute from './components/ProtectedRoute';

const DashboardPage = lazy(() => import('./pages/Dashboard'));
const CustomersPage = lazy(() => import('./pages/Customers'));
const GISMap = lazy(() => import('./pages/GISMap'));
const OLTMonitoringPage = lazy(() => import('./pages/OLTMonitoring'));
const PONMonitoringPage = lazy(() => import('./pages/PONMonitoring'));
const EventsPage = lazy(() => import('./pages/Events'));
const AlertsPage = lazy(() => import('./pages/Alerts'));
const SettingsPage = lazy(() => import('./pages/Settings'));
const LoginPage = lazy(() => import('./pages/Login'));

const queryClient = new QueryClient();

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <Router>
        <ErrorBoundary>
          <Suspense fallback={
            <div className="h-screen w-screen flex items-center justify-center bg-background text-foreground">
              <Loader2 className="w-8 h-8 animate-spin text-primary" />
              <span className="ml-3 font-medium">Loading app...</span>
            </div>
          }>
            <Routes>
              <Route path="/login" element={<LoginPage />} />
              <Route path="/" element={<ProtectedRoute><MainLayout /></ProtectedRoute>}>
                <Route index element={<DashboardPage />} />
                <Route path="customers" element={<CustomersPage />} />
                <Route path="map" element={<GISMap />} />
                <Route path="olts" element={<OLTMonitoringPage />} />
                <Route path="pons" element={<PONMonitoringPage />} />
                <Route path="events" element={<EventsPage />} />
                <Route path="alerts" element={<AlertsPage />} />
                <Route path="settings" element={<SettingsPage />} />
                {/* Other routes will be added in future phases */}
              </Route>
            </Routes>
          </Suspense>
        </ErrorBoundary>
      </Router>
    </QueryClientProvider>
  );
}

export default App;

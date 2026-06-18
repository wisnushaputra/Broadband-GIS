import { BrowserRouter as Router, Routes, Route } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import MainLayout from './layouts/MainLayout';
import ErrorBoundary from './components/ErrorBoundary';
import ProtectedRoute from './components/ProtectedRoute';
import DashboardPage from './pages/Dashboard';
import CustomersPage from './pages/Customers';
import GISMap from './pages/GISMap';
import OLTMonitoringPage from './pages/OLTMonitoring';
import PONMonitoringPage from './pages/PONMonitoring';
import EventsPage from './pages/Events';
import AlertsPage from './pages/Alerts';
import SettingsPage from './pages/Settings';
import LoginPage from './pages/Login';

const queryClient = new QueryClient();

function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <Router>
        <ErrorBoundary>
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
            </Route>
          </Routes>
        </ErrorBoundary>
      </Router>
    </QueryClientProvider>
  );
}

export default App;

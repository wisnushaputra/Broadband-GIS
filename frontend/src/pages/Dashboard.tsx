import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Users, Server, Zap, AlertTriangle, WifiOff, Activity } from 'lucide-react';
import api from '@/lib/api';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import { PieChart, Pie, Cell, ResponsiveContainer, Tooltip as RechartsTooltip, Legend } from 'recharts';
import { useWebSocketEvent } from '@/hooks/useWebSocket';

interface DashboardSummary {
  total_customers: number;
  total_olts: number;
  total_pons: number;
  online: number;
  offline: number;
  los: number;
  dying_gasp: number;
}

interface EventLog {
  customer_id: string;
  customer_name: string;
  old_status: string;
  new_status: string;
  created_at: string;
}

interface ActiveAlert {
  id: number;
  alert_level: string;
  olt: string;
  pon: string;
  affected_count: number;
  affected_percentage: number;
  status: string;
  message: string;
  created_at: string;
}

const fetchSummary = async (): Promise<DashboardSummary> => {
  const { data } = await api.get('/dashboard/summary');
  return data;
};

const fetchEvents = async (): Promise<EventLog[]> => {
  const { data } = await api.get('/dashboard/events');
  return data;
};

const fetchActiveAlerts = async (): Promise<ActiveAlert[]> => {
  const { data } = await api.get('/alerts/active');
  return data.data; // Now wrapped in { success: true, data: [...] }
};

const DashboardPage = () => {
  const queryClient = useQueryClient();

  const { data: summary, isLoading: loadingSummary } = useQuery({
    queryKey: ['dashboard-summary'],
    queryFn: fetchSummary,
    refetchInterval: false, // We rely on WebSockets now instead of polling
  });

  const { data: events, isLoading: loadingEvents } = useQuery({
    queryKey: ['dashboard-events'],
    queryFn: fetchEvents,
    refetchInterval: false, // Rely on WS
  });

  const { data: activeAlerts } = useQuery({
    queryKey: ['active-alerts'],
    queryFn: fetchActiveAlerts,
    refetchInterval: false,
  });

  // WebSocket Integration
  useWebSocketEvent('dashboard.updated', () => {
    queryClient.invalidateQueries({ queryKey: ['dashboard-summary'] });
  });

  useWebSocketEvent('event.created', () => {
    queryClient.invalidateQueries({ queryKey: ['dashboard-events'] });
  });

  useWebSocketEvent('alert.created', () => {
    queryClient.invalidateQueries({ queryKey: ['active-alerts'] });
  });

  useWebSocketEvent('alert.updated', () => {
    queryClient.invalidateQueries({ queryKey: ['active-alerts'] });
  });

  useWebSocketEvent('alert.resolved', () => {
    queryClient.invalidateQueries({ queryKey: ['active-alerts'] });
  });

  if (loadingSummary) {
    return (
      <div className="space-y-6 animate-pulse">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
          {[1, 2, 3, 4].map(i => (
            <Card key={i} className="border-border">
              <CardContent className="p-6 h-[104px] bg-muted/50 rounded-xl" />
            </Card>
          ))}
        </div>
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <Card className="col-span-1 h-[400px] bg-muted/50 border-border" />
          <Card className="col-span-2 h-[400px] bg-muted/50 border-border" />
        </div>
      </div>
    );
  }

  const chartData = [
    { name: 'Online', value: summary?.online || 0, color: 'hsl(var(--primary))' },
    { name: 'Offline', value: summary?.offline || 0, color: 'hsl(var(--muted-foreground))' },
    { name: 'LOS', value: summary?.los || 0, color: 'hsl(var(--destructive))' },
    { name: 'Dying Gasp', value: summary?.dying_gasp || 0, color: '#f59e0b' },
  ];

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'ONLINE': return <span className="px-2 py-1 text-xs font-medium rounded-full bg-primary/20 text-primary">ONLINE</span>;
      case 'LOS': return <span className="px-2 py-1 text-xs font-medium rounded-full bg-destructive/20 text-destructive animate-pulse">LOS</span>;
      case 'DYING_GASP': return <span className="px-2 py-1 text-xs font-medium rounded-full bg-amber-500/20 text-amber-500">DYING GASP</span>;
      case 'OLT_DISCONNECT': return <span className="px-2 py-1 text-xs font-medium rounded-full bg-purple-500/20 text-purple-500">OLT DISCONNECT</span>;
      default: return <span className="px-2 py-1 text-xs font-medium rounded-full bg-muted text-muted-foreground">OFFLINE</span>;
    }
  };

  return (
    <div className="space-y-6 animate-in fade-in duration-500">
      
      {/* Active Alerts Widget */}
      {activeAlerts && activeAlerts.length > 0 && (
        <div className="space-y-4">
          {activeAlerts.map(alert => (
            <div key={alert.id} className="bg-destructive/15 border-l-4 border-destructive p-4 rounded-r-md flex items-start gap-4 shadow-sm animate-in slide-in-from-top-2">
              <AlertTriangle className="w-6 h-6 text-destructive flex-shrink-0 mt-0.5" />
              <div className="flex-1">
                <h3 className="font-semibold text-destructive text-lg">
                  Mass Outage Detected!
                </h3>
                <p className="text-sm text-foreground/90 mt-1">
                  {alert.message}. <strong>{alert.affected_percentage.toFixed(1)}%</strong> of ONUs are offline/LOS on <strong>{alert.olt}</strong> port <strong>{alert.pon}</strong> ({alert.affected_count} affected).
                </p>
                <div className="mt-2 text-xs text-muted-foreground">
                  Detected at: {new Date(alert.created_at).toLocaleString()}
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Overview Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <Card className="hover:border-primary/50 transition-colors">
          <CardContent className="p-6 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-muted-foreground mb-1">Total Customers</p>
              <h2 className="text-3xl font-bold">{summary?.total_customers.toLocaleString() || 0}</h2>
            </div>
            <div className="w-12 h-12 rounded-full bg-primary/10 flex items-center justify-center text-primary">
              <Users size={24} />
            </div>
          </CardContent>
        </Card>
        
        <Card className="hover:border-primary/50 transition-colors">
          <CardContent className="p-6 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-muted-foreground mb-1">Total OLTs</p>
              <h2 className="text-3xl font-bold">{summary?.total_olts || 0}</h2>
            </div>
            <div className="w-12 h-12 rounded-full bg-primary/10 flex items-center justify-center text-primary">
              <Server size={24} />
            </div>
          </CardContent>
        </Card>

        <Card className="hover:border-destructive/50 transition-colors">
          <CardContent className="p-6 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-muted-foreground mb-1">Total LOS</p>
              <h2 className="text-3xl font-bold text-destructive">{summary?.los || 0}</h2>
            </div>
            <div className="w-12 h-12 rounded-full bg-destructive/10 flex items-center justify-center text-destructive">
              <WifiOff size={24} />
            </div>
          </CardContent>
        </Card>

        <Card className="hover:border-amber-500/50 transition-colors">
          <CardContent className="p-6 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium text-muted-foreground mb-1">Dying Gasp</p>
              <h2 className="text-3xl font-bold text-amber-500">{summary?.dying_gasp || 0}</h2>
            </div>
            <div className="w-12 h-12 rounded-full bg-amber-500/10 flex items-center justify-center text-amber-500">
              <Zap size={24} />
            </div>
          </CardContent>
        </Card>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        
        {/* ONU Status Chart */}
        <Card className="col-span-1 border-border bg-card/50 backdrop-blur">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Activity className="w-5 h-5 text-primary" /> 
              ONU Status Overview
            </CardTitle>
            <CardDescription>Real-time status of all provisioned ONUs</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="h-[300px] w-full">
              <ResponsiveContainer width="100%" height="100%">
                <PieChart>
                  <Pie
                    data={chartData}
                    cx="50%"
                    cy="50%"
                    innerRadius={70}
                    outerRadius={100}
                    paddingAngle={2}
                    dataKey="value"
                  >
                    {chartData.map((entry, index) => (
                      <Cell key={`cell-${index}`} fill={entry.color} stroke="rgba(0,0,0,0)" />
                    ))}
                  </Pie>
                  <RechartsTooltip 
                    contentStyle={{ backgroundColor: 'hsl(var(--card))', borderColor: 'hsl(var(--border))', borderRadius: '8px' }}
                    itemStyle={{ color: 'hsl(var(--foreground))' }}
                  />
                  <Legend />
                </PieChart>
              </ResponsiveContainer>
            </div>
          </CardContent>
        </Card>

        {/* Recent Events List */}
        <Card className="col-span-1 lg:col-span-2 border-border bg-card/50 backdrop-blur">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <AlertTriangle className="w-5 h-5 text-amber-500" />
              Recent Network Events
            </CardTitle>
            <CardDescription>Latest status changes across the network</CardDescription>
          </CardHeader>
          <CardContent>
            {loadingEvents ? (
              <div className="space-y-4">
                {[1, 2, 3, 4, 5].map(i => (
                  <div key={i} className="w-full h-12 bg-muted/50 rounded-md animate-pulse"></div>
                ))}
              </div>
            ) : events?.length === 0 ? (
              <div className="text-center py-10 text-muted-foreground">
                No recent events found.
              </div>
            ) : (
              <div className="space-y-3">
                {events?.map((event, i) => (
                  <div key={i} className="flex items-center justify-between p-3 rounded-lg bg-background border border-border/50 hover:border-border transition-colors">
                    <div className="flex flex-col">
                      <span className="font-medium">{event.customer_name}</span>
                      <span className="text-xs text-muted-foreground font-mono">{event.customer_id}</span>
                    </div>
                    <div className="flex items-center gap-3">
                      {getStatusBadge(event.old_status)}
                      <span className="text-muted-foreground text-xs">→</span>
                      {getStatusBadge(event.new_status)}
                      <span className="text-xs text-muted-foreground ml-4 min-w-[120px] text-right">
                        {new Date(event.created_at).toLocaleString()}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

      </div>
    </div>
  );
};

export default DashboardPage;

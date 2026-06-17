import { useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import api from '@/lib/api';
import { useWebSocketEvent } from '@/hooks/useWebSocket';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { Button } from '@/components/ui/button';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogDescription } from '@/components/ui/dialog';
import { Badge } from '@/components/ui/badge';
import { ShieldAlert, AlertTriangle, Info, CheckCircle2 } from 'lucide-react';
import { format } from 'date-fns';

interface AlertLog {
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

interface AlertsResponse {
  success: boolean;
  data: AlertLog[];
}

const getStatusBadge = (status: string) => {
  switch (status) {
    case 'OPEN': return <Badge variant="outline" className="bg-destructive/10 text-destructive border-destructive/20">OPEN</Badge>;
    case 'RESOLVED': return <Badge variant="outline" className="bg-green-500/10 text-green-500 border-green-500/20">RESOLVED</Badge>;
    default: return <Badge variant="outline">{status}</Badge>;
  }
};

const AlertsPage = () => {
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<string>('ALL');
  const [selectedAlert, setSelectedAlert] = useState<AlertLog | null>(null);

  const fetchAlerts = async (): Promise<AlertLog[]> => {
    const params = new URLSearchParams();
    if (status && status !== 'ALL') params.append('status', status);

    const { data } = await api.get<AlertsResponse>(`/alerts?${params.toString()}`);
    return data.data;
  };

  const { data: alerts = [], isLoading } = useQuery({
    queryKey: ['alerts', status],
    queryFn: fetchAlerts,
  });

  useWebSocketEvent('alert.created', () => {
    queryClient.invalidateQueries({ queryKey: ['alerts'] });
  });

  useWebSocketEvent('alert.resolved', () => {
    queryClient.invalidateQueries({ queryKey: ['alerts'] });
  });

  return (
    <div className="space-y-6 animate-in fade-in duration-500">
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold tracking-tight flex items-center gap-2">
            <ShieldAlert className="text-destructive w-8 h-8" />
            Mass Outage Alerts
          </h1>
          <p className="text-muted-foreground mt-1">
            Monitor and manage mass outage events across the network.
          </p>
        </div>
      </div>

      {/* Filters */}
      <div className="flex gap-4">
        <Select value={status} onValueChange={(val) => setStatus(val || 'ALL')}>
          <SelectTrigger className="w-[180px] bg-card border-border">
            <SelectValue placeholder="Filter by Status" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="ALL">All Status</SelectItem>
            <SelectItem value="OPEN">Open</SelectItem>
            <SelectItem value="RESOLVED">Resolved</SelectItem>
          </SelectContent>
        </Select>
      </div>

      {/* Alerts Table */}
      <div className="rounded-md border border-border overflow-hidden bg-card/50 backdrop-blur">
        <Table>
          <TableHeader className="bg-muted/50">
            <TableRow>
              <TableHead>Time</TableHead>
              <TableHead>OLT</TableHead>
              <TableHead>PON</TableHead>
              <TableHead>Affected ONUs</TableHead>
              <TableHead>Status</TableHead>
              <TableHead className="text-right">Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <TableRow>
                <TableCell colSpan={6} className="h-24 text-center text-muted-foreground">
                  Loading alerts...
                </TableCell>
              </TableRow>
            ) : alerts.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} className="h-24 text-center text-muted-foreground">
                  <CheckCircle2 className="w-8 h-8 mx-auto mb-2 text-green-500/50" />
                  No mass outage alerts found
                </TableCell>
              </TableRow>
            ) : (
              alerts.map((alert) => (
                <TableRow key={alert.id} className="hover:bg-muted/50 transition-colors">
                  <TableCell className="text-xs text-muted-foreground whitespace-nowrap">
                    {format(new Date(alert.created_at), 'yyyy-MM-dd HH:mm:ss')}
                  </TableCell>
                  <TableCell className="font-medium text-foreground">{alert.olt}</TableCell>
                  <TableCell className="font-mono text-primary text-sm">{alert.pon}</TableCell>
                  <TableCell>
                    <div className="flex items-center gap-2">
                      <span className="font-bold text-destructive">{alert.affected_count}</span>
                      <span className="text-xs text-muted-foreground">({alert.affected_percentage}%)</span>
                    </div>
                  </TableCell>
                  <TableCell>{getStatusBadge(alert.status)}</TableCell>
                  <TableCell className="text-right">
                    <Button
                      variant="ghost"
                      size="sm"
                      className="text-muted-foreground hover:text-primary"
                      onClick={() => setSelectedAlert(alert)}
                    >
                      <Info className="w-4 h-4 mr-2" />
                      Details
                    </Button>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      {/* Alert Detail Dialog */}
      <Dialog open={!!selectedAlert} onOpenChange={() => setSelectedAlert(null)}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <AlertTriangle className="text-orange-500 w-5 h-5" />
              Alert Details
            </DialogTitle>
            <DialogDescription>
              Detailed information about this mass outage event.
            </DialogDescription>
          </DialogHeader>

          {selectedAlert && (
            <div className="space-y-4 py-4">
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <h4 className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1">Status</h4>
                  {getStatusBadge(selectedAlert.status)}
                </div>
                <div>
                  <h4 className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1">Created At</h4>
                  <p className="text-sm font-medium">{format(new Date(selectedAlert.created_at), 'PPpp')}</p>
                </div>
                <div>
                  <h4 className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1">OLT</h4>
                  <p className="text-sm font-medium">{selectedAlert.olt}</p>
                </div>
                <div>
                  <h4 className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1">PON Port</h4>
                  <p className="text-sm font-medium font-mono text-primary">{selectedAlert.pon}</p>
                </div>
                <div>
                  <h4 className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1">Affected ONUs</h4>
                  <p className="text-sm font-medium text-destructive">{selectedAlert.affected_count}</p>
                </div>
                <div>
                  <h4 className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1">Impact</h4>
                  <p className="text-sm font-medium text-orange-500">{selectedAlert.affected_percentage}% Offline/LOS</p>
                </div>
                <div className="col-span-2">
                  <h4 className="text-xs font-semibold text-muted-foreground uppercase tracking-wider mb-1">Message</h4>
                  <div className="p-3 bg-muted/30 border border-border rounded-md text-sm text-foreground">
                    {selectedAlert.message}
                  </div>
                </div>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default AlertsPage;

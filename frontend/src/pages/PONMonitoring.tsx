import { useMemo, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';
import { Network, Users, AlertCircle, Loader2, ChevronDown, ChevronRight, Server, RefreshCw, Wifi, WifiOff, Eye } from 'lucide-react';
import api from '../lib/api';
import { useWebSocketEvent } from '@/hooks/useWebSocket';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';

interface PONStats {
  id: number;
  olt_id: number;
  olt_name: string;
  pon_name: string;
  total_onu: number;
  online: number;
  offline: number;
  los: number;
  dying_gasp: number;
  olt_disconnected: number;
}

interface PONStatsResponse {
  success: boolean;
  data: PONStats[];
}

interface OLTGroup {
  olt_id: number;
  olt_name: string;
  pons: PONStats[];
  total_onu: number;
  online: number;
  offline: number;
  los: number;
  dying_gasp: number;
  olt_disconnected: number;
}

const fetchPONStats = async (): Promise<PONStatsResponse> => {
  const { data } = await api.get('/pons');
  return data;
};

const PONMonitoringPage = () => {
  const queryClient = useQueryClient();
  const [expandedOLTs, setExpandedOLTs] = useState<Set<number>>(new Set());
  const [selectedPON, setSelectedPON] = useState<{ id: number; name: string } | null>(null);

  const { data, isLoading, error, isFetching } = useQuery({
    queryKey: ['pon_stats'],
    queryFn: fetchPONStats,
    refetchInterval: 30000, // Auto-refresh every 30 seconds
  });

  useWebSocketEvent('pon.updated', () => {
    queryClient.invalidateQueries({ queryKey: ['pon_stats'] });
  });

  useWebSocketEvent('dashboard.updated', () => {
    queryClient.invalidateQueries({ queryKey: ['pon_stats'] });
  });

  const stats = data?.data || [];

  // Group PON stats by OLT
  const oltGroups: OLTGroup[] = useMemo(() => {
    const groupMap = new Map<number, OLTGroup>();

    stats.forEach((pon) => {
      if (!groupMap.has(pon.olt_id)) {
        groupMap.set(pon.olt_id, {
          olt_id: pon.olt_id,
          olt_name: pon.olt_name,
          pons: [],
          total_onu: 0,
          online: 0,
          offline: 0,
          los: 0,
          dying_gasp: 0,
          olt_disconnected: 0,
        });
      }
      const group = groupMap.get(pon.olt_id)!;
      group.pons.push(pon);
      group.total_onu += pon.total_onu;
      group.online += pon.online;
      group.offline += pon.offline;
      group.los += pon.los;
      group.dying_gasp += pon.dying_gasp;
      group.olt_disconnected += (pon.olt_disconnected || 0);
    });

    return Array.from(groupMap.values()).sort((a, b) => a.olt_name.localeCompare(b.olt_name));
  }, [stats]);

  // Aggregate stats globally
  const totalPONs = stats.length;
  const totalONU = stats.reduce((acc, curr) => acc + curr.total_onu, 0);
  const totalOnline = stats.reduce((acc, curr) => acc + curr.online, 0);
  const totalLOS = stats.reduce((acc, curr) => acc + curr.los + curr.dying_gasp, 0);
  const totalOffline = stats.reduce((acc, curr) => acc + curr.offline, 0);

  const toggleOLT = (oltId: number) => {
    setExpandedOLTs((prev) => {
      const next = new Set(prev);
      if (next.has(oltId)) {
        next.delete(oltId);
      } else {
        next.add(oltId);
      }
      return next;
    });
  };

  const expandAll = () => {
    setExpandedOLTs(new Set(oltGroups.map((g) => g.olt_id)));
  };

  const collapseAll = () => {
    setExpandedOLTs(new Set());
  };

  const handleRefresh = () => {
    queryClient.invalidateQueries({ queryKey: ['pon_stats'] });
  };

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        <Loader2 className="w-8 h-8 animate-spin text-primary" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex h-full items-center justify-center text-destructive">
        <p>Error loading PON statistics.</p>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Overview Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-4">
        <Card className="bg-card border-border hover:border-primary/50 transition-colors">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Total PON Ports</CardTitle>
            <Network className="text-primary w-5 h-5" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{totalPONs}</div>
            <p className="text-xs text-muted-foreground mt-1">{oltGroups.length} OLT Device(s)</p>
          </CardContent>
        </Card>

        <Card className="bg-card border-border hover:border-blue-500/50 transition-colors">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Total ONUs</CardTitle>
            <Users className="text-blue-500 w-5 h-5" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-blue-500">{totalONU}</div>
            <p className="text-xs text-muted-foreground mt-1">Provisioned</p>
          </CardContent>
        </Card>

        <Card className="bg-card border-border hover:border-green-500/50 transition-colors">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Online</CardTitle>
            <Wifi className="text-green-500 w-5 h-5" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-green-500">{totalOnline}</div>
            <p className="text-xs text-muted-foreground mt-1">
              {totalONU > 0 ? ((totalOnline / totalONU) * 100).toFixed(1) : 0}% uptime
            </p>
          </CardContent>
        </Card>

        <Card className="bg-card border-border hover:border-orange-500/50 transition-colors">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Offline</CardTitle>
            <WifiOff className="text-orange-500 w-5 h-5" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-orange-500">{totalOffline}</div>
            <p className="text-xs text-muted-foreground mt-1">Disconnected</p>
          </CardContent>
        </Card>

        <Card className="bg-card border-border hover:border-destructive/50 transition-colors">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">LOS / Dying Gasp</CardTitle>
            <AlertCircle className="text-destructive w-5 h-5" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-destructive">{totalLOS}</div>
            <p className="text-xs text-muted-foreground mt-1">Needs attention</p>
          </CardContent>
        </Card>
      </div>

      {/* PON Table Grouped by OLT */}
      <Card className="bg-card border-border">
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle className="text-xl">PON Port Statistics per OLT Interface</CardTitle>
          <div className="flex items-center gap-2">
            {isFetching && <Loader2 className="w-4 h-4 animate-spin text-muted-foreground" />}
            <button
              onClick={expandAll}
              className="px-3 py-1.5 text-xs rounded-md bg-muted hover:bg-muted/80 text-muted-foreground transition-colors"
            >
              Expand All
            </button>
            <button
              onClick={collapseAll}
              className="px-3 py-1.5 text-xs rounded-md bg-muted hover:bg-muted/80 text-muted-foreground transition-colors"
            >
              Collapse All
            </button>
            <button
              onClick={handleRefresh}
              disabled={isFetching}
              className="px-3 py-1.5 text-xs rounded-md bg-primary/10 hover:bg-primary/20 text-primary transition-colors flex items-center gap-1.5 disabled:opacity-50"
            >
              <RefreshCw className={`w-3.5 h-3.5 ${isFetching ? 'animate-spin' : ''}`} />
              Refresh
            </button>
          </div>
        </CardHeader>
        <CardContent>
          {oltGroups.length === 0 ? (
            <div className="text-center py-12 text-muted-foreground">
              <Network className="w-12 h-12 mx-auto mb-3 opacity-50" />
              <p className="text-lg font-medium">No PON ports found</p>
              <p className="text-sm mt-1">PON ports will appear here when customers are imported and linked to OLT devices.</p>
            </div>
          ) : (
            <div className="space-y-3">
              {oltGroups.map((group) => {
                const isExpanded = expandedOLTs.has(group.olt_id);
                const healthPercent = group.total_onu > 0
                  ? Math.round((group.online / group.total_onu) * 100)
                  : 0;

                return (
                  <div key={group.olt_id} className="border border-border rounded-lg overflow-hidden">
                    {/* OLT Header - Clickable */}
                    <button
                      onClick={() => toggleOLT(group.olt_id)}
                      className="w-full flex items-center justify-between px-5 py-4 bg-muted/30 hover:bg-muted/50 transition-colors text-left"
                    >
                      <div className="flex items-center gap-3">
                        {isExpanded ? (
                          <ChevronDown className="w-5 h-5 text-muted-foreground" />
                        ) : (
                          <ChevronRight className="w-5 h-5 text-muted-foreground" />
                        )}
                        <Server className="w-5 h-5 text-primary" />
                        <div>
                          <span className="font-semibold text-foreground text-base">{group.olt_name}</span>
                          <span className="ml-3 text-xs text-muted-foreground">
                            {group.pons.length} PON Port(s)
                          </span>
                        </div>
                      </div>

                      {/* OLT Summary Stats */}
                      <div className="flex items-center gap-6 text-sm">
                        <div className="flex items-center gap-1.5">
                          <span className="text-muted-foreground">ONU:</span>
                          <span className="font-semibold">{group.total_onu}</span>
                        </div>
                        {group.total_onu > 0 && group.olt_disconnected >= group.total_onu ? (
                          <div className="flex items-center gap-2 px-3 py-1 bg-destructive/10 border border-destructive/20 rounded-full">
                            <WifiOff className="w-4 h-4 text-destructive" />
                            <span className="font-semibold text-destructive">OLT Disconnected</span>
                          </div>
                        ) : (
                          <>
                            <div className="flex items-center gap-1.5">
                              <span className="w-2 h-2 rounded-full bg-green-500"></span>
                              <span className="font-medium text-green-500">{group.online}</span>
                            </div>
                            <div className="flex items-center gap-1.5">
                              <span className="w-2 h-2 rounded-full bg-orange-500"></span>
                              <span className="font-medium text-orange-500">{group.offline}</span>
                            </div>
                            <div className="flex items-center gap-1.5">
                              <span className="w-2 h-2 rounded-full bg-destructive"></span>
                              <span className="font-medium text-destructive">{group.los + group.dying_gasp}</span>
                            </div>
                            <div className="flex items-center gap-1.5">
                              <span className="w-2 h-2 rounded-full bg-purple-500"></span>
                              <span className="font-medium text-purple-500">{group.olt_disconnected}</span>
                            </div>
                            {/* Health bar */}
                            <div className="hidden md:flex items-center gap-2 min-w-[120px]">
                              <div className="w-20 h-2 rounded-full bg-muted overflow-hidden">
                                <div
                                  className={`h-full rounded-full transition-all ${
                                    healthPercent >= 90 ? 'bg-green-500' :
                                    healthPercent >= 70 ? 'bg-yellow-500' :
                                    healthPercent >= 50 ? 'bg-orange-500' : 'bg-destructive'
                                  }`}
                                  style={{ width: `${healthPercent}%` }}
                                />
                              </div>
                              <span className="text-xs text-muted-foreground font-mono">{healthPercent}%</span>
                            </div>
                          </>
                        )}
                      </div>
                    </button>

                    {/* PON Ports Table - Expanded */}
                    {isExpanded && (
                      <div className="overflow-x-auto">
                        {group.total_onu > 0 && group.olt_disconnected >= group.total_onu ? (
                          <div className="flex flex-col items-center justify-center py-12 px-4 border-t border-border bg-muted/10">
                            <WifiOff className="w-12 h-12 text-destructive/50 mb-3" />
                            <h3 className="text-lg font-medium text-foreground">OLT is Disconnected</h3>
                            <p className="text-sm text-muted-foreground mt-1 max-w-sm text-center">
                              Cannot display PON statistics because connection to this OLT device is currently lost.
                            </p>
                          </div>
                        ) : (
                          <table className="w-full text-sm text-left">
                          <thead className="text-xs text-muted-foreground uppercase bg-muted/20">
                            <tr>
                              <th className="px-6 py-3">PON Port</th>
                              <th className="px-6 py-3 text-center">Total ONU</th>
                              <th className="px-6 py-3 text-center">Online</th>
                              <th className="px-6 py-3 text-center">Offline</th>
                              <th className="px-6 py-3 text-center">LOS</th>
                              <th className="px-6 py-3 text-center">Dying Gasp</th>
                              <th className="px-6 py-3 text-center">OLT Disconnect</th>
                              <th className="px-6 py-3 text-center">Health</th>
                              <th className="px-6 py-3 text-center">Actions</th>
                            </tr>
                          </thead>
                          <tbody>
                            {group.pons.map((pon) => {
                              const ponHealth = pon.total_onu > 0
                                ? Math.round((pon.online / pon.total_onu) * 100)
                                : 0;

                              return (
                                <tr key={pon.id} className="border-t border-border hover:bg-muted/20 transition-colors">
                                  <td className="px-6 py-3 font-mono text-primary font-medium">{pon.pon_name}</td>
                                  <td className="px-6 py-3 text-center font-medium">{pon.total_onu}</td>
                                  <td className="px-6 py-3 text-center">
                                    <span className="inline-flex items-center gap-1.5 text-green-500 font-medium">
                                      <span className="w-1.5 h-1.5 rounded-full bg-green-500"></span>
                                      {pon.online}
                                    </span>
                                  </td>
                                  <td className="px-6 py-3 text-center">
                                    <span className={`font-medium ${pon.offline > 0 ? 'text-orange-500' : 'text-muted-foreground'}`}>
                                      {pon.offline}
                                    </span>
                                  </td>
                                  <td className="px-6 py-3 text-center">
                                    <span className={`font-medium ${pon.los > 0 ? 'text-destructive' : 'text-muted-foreground'}`}>
                                      {pon.los}
                                    </span>
                                  </td>
                                  <td className="px-6 py-3 text-center">
                                    <span className={`font-medium ${pon.dying_gasp > 0 ? 'text-destructive' : 'text-muted-foreground'}`}>
                                      {pon.dying_gasp}
                                    </span>
                                  </td>
                                  <td className="px-6 py-3 text-center">
                                    <span className={`font-medium ${pon.olt_disconnected > 0 ? 'text-purple-500' : 'text-muted-foreground'}`}>
                                      {pon.olt_disconnected}
                                    </span>
                                  </td>
                                  <td className="px-6 py-3 text-center">
                                    <div className="flex items-center justify-center gap-2">
                                      <div className="w-16 h-1.5 rounded-full bg-muted overflow-hidden">
                                        <div
                                          className={`h-full rounded-full ${
                                            ponHealth >= 90 ? 'bg-green-500' :
                                            ponHealth >= 70 ? 'bg-yellow-500' :
                                            ponHealth >= 50 ? 'bg-orange-500' : 'bg-destructive'
                                          }`}
                                          style={{ width: `${ponHealth}%` }}
                                        />
                                      </div>
                                      <span className="text-xs text-muted-foreground font-mono w-8">{ponHealth}%</span>
                                    </div>
                                  </td>
                                  <td className="px-6 py-3 text-center">
                                    <Button
                                      variant="outline"
                                      size="sm"
                                      className="h-8 gap-1.5"
                                      onClick={() => setSelectedPON({ id: pon.id, name: pon.pon_name })}
                                    >
                                      <Eye className="w-3.5 h-3.5" />
                                      View ONUs
                                    </Button>
                                  </td>
                                </tr>
                              );
                            })}
                          </tbody>
                        </table>
                        )}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          )}

          {/* Auto-refresh indicator */}
          <div className="flex items-center justify-end mt-4 text-xs text-muted-foreground">
            <RefreshCw className="w-3 h-3 mr-1.5" />
            Auto-refresh every 30 seconds
          </div>
        </CardContent>
      </Card>

      {/* PON ONU List Modal */}
      <PONONUListModal
        ponId={selectedPON?.id || null}
        ponName={selectedPON?.name || ''}
        isOpen={!!selectedPON}
        onClose={() => setSelectedPON(null)}
      />
    </div>
  );
};

interface ONUListModalProps {
  ponId: number | null;
  ponName: string;
  isOpen: boolean;
  onClose: () => void;
}

const PONONUListModal = ({ ponId, ponName, isOpen, onClose }: ONUListModalProps) => {
  const queryClient = useQueryClient();
  const { data, isLoading, isFetching } = useQuery({
    queryKey: ['customers', 'pon', ponId],
    queryFn: async () => {
      if (!ponId) return null;
      const res = await api.get(`/customers`, {
        params: {
          pon_id: ponId,
          page: 1,
          page_size: 1000,
        },
      });
      return res.data;
    },
    enabled: !!ponId && isOpen,
    refetchInterval: 15000, // Auto-refresh every 15 seconds
  });

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'ONLINE': return 'bg-green-500/10 text-green-500 border-green-500/20';
      case 'LOS': return 'bg-red-500/10 text-red-500 border-red-500/20';
      case 'DYING_GASP': return 'bg-orange-500/10 text-orange-500 border-orange-500/20';
      case 'OLT_DISCONNECT': return 'bg-purple-500/10 text-purple-500 border-purple-500/20';
      case 'OFFLINE': return 'bg-neutral-500/10 text-neutral-500 border-neutral-500/20';
      default: return 'bg-neutral-500/10 text-neutral-500 border-neutral-500/20';
    }
  };

  const handleRefresh = () => {
    queryClient.invalidateQueries({ queryKey: ['customers', 'pon', ponId] });
  };

  return (
    <Dialog open={isOpen} onOpenChange={(open) => !open && onClose()}>
      <DialogContent className="max-w-4xl max-h-[80vh] overflow-hidden flex flex-col">
        <DialogHeader className="flex flex-row items-center justify-between">
          <DialogTitle>ONUs on PON {ponName}</DialogTitle>
          <div className="flex items-center text-xs text-muted-foreground mr-4">
            <button
              onClick={handleRefresh}
              disabled={isFetching}
              className="px-2 py-1 rounded-md bg-muted hover:bg-muted/80 transition-colors flex items-center gap-1 disabled:opacity-50"
            >
              <RefreshCw className={`w-3.5 h-3.5 ${isFetching ? 'animate-spin' : ''}`} />
              Refresh
            </button>
          </div>
        </DialogHeader>

        <div className="flex-1 overflow-auto mt-4">
          {isLoading ? (
            <div className="flex items-center justify-center py-12">
              <Loader2 className="w-8 h-8 animate-spin text-primary" />
            </div>
          ) : data?.data && data.data.length > 0 ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>ONU ID (Customer ID)</TableHead>
                  <TableHead>Name</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Signals (Rx / Tx)</TableHead>
                  <TableHead>Last Seen</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.data.map((c: any) => (
                  <TableRow key={c.id}>
                    <TableCell className="font-mono text-primary font-medium">{c.customer_id}</TableCell>
                    <TableCell>{c.name || <span className="text-muted-foreground italic">Unknown</span>}</TableCell>
                    <TableCell>
                      <Badge variant="outline" className={getStatusColor(c.status)}>
                        {c.status || 'OFFLINE'}
                      </Badge>
                    </TableCell>
                    <TableCell className="font-mono text-sm">
                      {c.signal_rx ? (
                        <span className={c.signal_rx < -27 ? 'text-red-500 font-medium' : ''}>
                          {c.signal_rx.toFixed(2)} dBm
                        </span>
                      ) : '-'}
                      <span className="text-muted-foreground mx-1">/</span>
                      <span>{c.signal_tx ? `${c.signal_tx.toFixed(2)} dBm` : '-'}</span>
                    </TableCell>
                    <TableCell className="text-muted-foreground text-sm">
                      {c.last_seen_at ? new Date(c.last_seen_at).toLocaleString() : '-'}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <div className="text-center py-8 text-muted-foreground">
              No ONUs found on this interface.
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
};

export default PONMonitoringPage;

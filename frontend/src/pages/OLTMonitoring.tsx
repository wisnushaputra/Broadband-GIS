import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardContent, CardHeader, CardTitle } from '../components/ui/card';
import { Button } from '../components/ui/button';
import { Input } from '../components/ui/input';
import {
  Dialog, DialogContent, DialogHeader, DialogTitle,
  DialogDescription, DialogFooter, DialogTrigger,
} from '../components/ui/dialog';
import {
  Select, SelectContent, SelectItem, SelectTrigger, SelectValue,
} from '../components/ui/select';
import { Badge } from '../components/ui/badge';
import {
  Server, Activity, WifiOff, Users, Loader2,
  Plus, Pencil, Trash2, Wifi, AlertTriangle,
} from 'lucide-react';
import api from '../lib/api';
import { useWebSocketEvent } from '../hooks/useWebSocket';

/* ─── Types ─────────────────────────────────────────────── */

interface OLTDevice {
  id: number;
  name: string;
  vendor: string;
  ip_address: string;
  username: string;
  is_active: boolean;
  last_connected_at: string;
  created_at: string;
  updated_at: string;
}

interface OLTStats {
  id: number;
  name: string;
  vendor: string;
  ip_address: string;
  status: string;
  last_connected_at: string;
  total_onu: number;
  online: number;
  offline: number;
  los: number;
  dying_gasp: number;
}

interface OLTFormData {
  name: string;
  vendor: string;
  ip_address: string;
  username: string;
  password: string;
}

const emptyForm: OLTFormData = {
  name: '', vendor: 'ZTE_C320', ip_address: '', username: '', password: '',
};

/* ─── API helpers ───────────────────────────────────────── */

const fetchOLTs = async () => {
  const { data } = await api.get('/olts');
  return data;
};

const fetchOLTStats = async () => {
  const { data } = await api.get('/olts/stats');
  return data;
};

/* ─── Component ─────────────────────────────────────────── */

const OLTMonitoringPage = () => {
  const queryClient = useQueryClient();

  /* State */
  const [createOpen, setCreateOpen] = useState(false);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [selectedOLT, setSelectedOLT] = useState<OLTDevice | null>(null);
  const [form, setForm] = useState<OLTFormData>(emptyForm);
  const [testResults, setTestResults] = useState<Record<number, { status: string; message?: string; loading: boolean }>>({});

  /* Queries */
  const { data: oltData, isLoading: oltsLoading } = useQuery({
    queryKey: ['olts'],
    queryFn: fetchOLTs,
    refetchInterval: false,
  });

  const { data: statsData, isLoading: statsLoading } = useQuery({
    queryKey: ['olt_stats'],
    queryFn: fetchOLTStats,
    refetchInterval: false,
  });

  /* WebSocket refresh */
  useWebSocketEvent('olt.status.changed', () => {
    queryClient.invalidateQueries({ queryKey: ['olts'] });
    queryClient.invalidateQueries({ queryKey: ['olt_stats'] });
  });
  useWebSocketEvent('dashboard.updated', () => {
    queryClient.invalidateQueries({ queryKey: ['olt_stats'] });
  });

  /* Mutations */
  const createMutation = useMutation({
    mutationFn: (payload: OLTFormData) => api.post('/olts', payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['olts'] });
      queryClient.invalidateQueries({ queryKey: ['olt_stats'] });
      setCreateOpen(false);
      setForm(emptyForm);
    },
    onError: (error: any) => {
      alert(`Error creating OLT: ${error?.response?.data?.message || error.message}`);
    }
  });

  const updateMutation = useMutation({
    mutationFn: ({ id, payload }: { id: number; payload: Partial<OLTFormData> }) =>
      api.put(`/olts/${id}`, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['olts'] });
      queryClient.invalidateQueries({ queryKey: ['olt_stats'] });
      setEditOpen(false);
      setSelectedOLT(null);
      setForm(emptyForm);
    },
    onError: (error: any) => {
      alert(`Error updating OLT: ${error?.response?.data?.message || error.message}`);
    }
  });

  const deleteMutation = useMutation({
    mutationFn: (id: number) => api.delete(`/olts/${id}`),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['olts'] });
      queryClient.invalidateQueries({ queryKey: ['olt_stats'] });
      setDeleteOpen(false);
      setSelectedOLT(null);
    },
  });

  /* Handlers */
  const handleCreate = (e: React.FormEvent) => {
    e.preventDefault();
    createMutation.mutate(form);
  };

  const handleUpdate = (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedOLT) return;
    const payload: Record<string, string> = {};
    if (form.name) payload.name = form.name;
    if (form.vendor) payload.vendor = form.vendor;
    if (form.ip_address) payload.ip_address = form.ip_address;
    if (form.username) payload.username = form.username;
    if (form.password) payload.password = form.password;
    updateMutation.mutate({ id: selectedOLT.id, payload });
  };

  const handleTestConnection = async (id: number) => {
    setTestResults(prev => ({ ...prev, [id]: { status: 'TESTING', loading: true } }));
    try {
      const { data } = await api.post(`/olts/${id}/test`);
      setTestResults(prev => ({
        ...prev,
        [id]: { status: data.status || (data.success ? 'CONNECTED' : 'OFFLINE'), message: data.message, loading: false },
      }));
    } catch {
      setTestResults(prev => ({
        ...prev,
        [id]: { status: 'ERROR', message: 'Connection test failed', loading: false },
      }));
    }
  };

  const openEditDialog = (olt: OLTDevice) => {
    setSelectedOLT(olt);
    setForm({
      name: olt.name,
      vendor: olt.vendor,
      ip_address: olt.ip_address,
      username: olt.username,
      password: '',
    });
    setEditOpen(true);
  };

  const openDeleteDialog = (olt: OLTDevice) => {
    setSelectedOLT(olt);
    setDeleteOpen(true);
  };

  /* Derived data */
  const olts: OLTDevice[] = oltData?.data || [];
  const stats: OLTStats[] = statsData?.data || [];
  const totalOLT = stats.length;
  const connectedOLT = stats.filter(s => s.status === 'CONNECTED').length;
  const disconnectedOLT = totalOLT - connectedOLT;
  const globalTotalONU = stats.reduce((acc, curr) => acc + curr.total_onu, 0);

  const isLoading = oltsLoading || statsLoading;

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center">
        <Loader2 className="w-8 h-8 animate-spin text-primary" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* ── Overview Cards ─────────────────────────────── */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <Card className="bg-card border-border hover:border-primary/50 transition-colors">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Total OLT</CardTitle>
            <Server className="text-primary w-5 h-5" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{totalOLT}</div>
          </CardContent>
        </Card>

        <Card className="bg-card border-border hover:border-green-500/50 transition-colors">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Connected</CardTitle>
            <Activity className="text-green-500 w-5 h-5" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-green-500">{connectedOLT}</div>
          </CardContent>
        </Card>

        <Card className="bg-card border-border hover:border-destructive/50 transition-colors">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Disconnected</CardTitle>
            <WifiOff className="text-destructive w-5 h-5" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-destructive">{disconnectedOLT}</div>
          </CardContent>
        </Card>

        <Card className="bg-card border-border hover:border-blue-500/50 transition-colors">
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">Total ONU</CardTitle>
            <Users className="text-blue-500 w-5 h-5" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold text-blue-500">{globalTotalONU}</div>
          </CardContent>
        </Card>
      </div>

      {/* ── OLT Table + Create Button ──────────────────── */}
      <Card className="bg-card border-border">
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle className="text-xl">OLT Devices</CardTitle>

          {/* ── Create Dialog ── */}
          <Dialog open={createOpen} onOpenChange={setCreateOpen}>
            <DialogTrigger render={
              <Button size="sm" onClick={() => { setForm(emptyForm); setCreateOpen(true); }}>
                <Plus className="w-4 h-4 mr-1" /> Add OLT
              </Button>
            } />
            <DialogContent className="sm:max-w-md">
              <DialogHeader>
                <DialogTitle>Add New OLT</DialogTitle>
                <DialogDescription>Fill in the OLT device details below.</DialogDescription>
              </DialogHeader>
              <form onSubmit={handleCreate} className="space-y-4">
                <div className="space-y-2">
                  <label className="text-sm font-medium text-foreground">Name</label>
                  <Input
                    id="olt-create-name"
                    placeholder="e.g. OLT-Area-1"
                    value={form.name}
                    onChange={e => setForm(p => ({ ...p, name: e.target.value }))}
                    required
                  />
                </div>
                <div className="space-y-2">
                  <label className="text-sm font-medium text-foreground">Vendor</label>
                  <Select
                    value={form.vendor}
                    onValueChange={(val: any) => setForm(p => ({ ...p, vendor: val || 'ZTE_C320' }))}
                  >
                    <SelectTrigger className="w-full bg-card border-border">
                      <SelectValue placeholder="Select vendor" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="ZTE_C320">ZTE C320</SelectItem>
                      <SelectItem value="ZTE_C300">ZTE C300</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
                <div className="space-y-2">
                  <label className="text-sm font-medium text-foreground">IP Address</label>
                  <Input
                    id="olt-create-ip"
                    placeholder="192.168.1.1"
                    value={form.ip_address}
                    onChange={e => setForm(p => ({ ...p, ip_address: e.target.value }))}
                    required
                  />
                </div>
                <div className="space-y-2">
                  <label className="text-sm font-medium text-foreground">Username</label>
                  <Input
                    id="olt-create-user"
                    placeholder="admin"
                    value={form.username}
                    onChange={e => setForm(p => ({ ...p, username: e.target.value }))}
                    required
                  />
                </div>
                <div className="space-y-2">
                  <label className="text-sm font-medium text-foreground">Password</label>
                  <Input
                    id="olt-create-pass"
                    type="password"
                    placeholder="••••••••"
                    value={form.password}
                    onChange={e => setForm(p => ({ ...p, password: e.target.value }))}
                    required
                  />
                </div>
                <DialogFooter>
                  <Button type="submit" disabled={createMutation.isPending}>
                    {createMutation.isPending ? <Loader2 className="w-4 h-4 mr-1 animate-spin" /> : <Plus className="w-4 h-4 mr-1" />}
                    Create OLT
                  </Button>
                </DialogFooter>
              </form>
            </DialogContent>
          </Dialog>
        </CardHeader>

        <CardContent>
          <div className="overflow-x-auto">
            <table className="w-full text-sm text-left">
              <thead className="text-xs text-muted-foreground uppercase bg-muted/50">
                <tr>
                  <th className="px-4 py-3 rounded-tl-lg">Name</th>
                  <th className="px-4 py-3">Vendor</th>
                  <th className="px-4 py-3">IP Address</th>
                  <th className="px-4 py-3">Status</th>
                  <th className="px-4 py-3">Total ONU</th>
                  <th className="px-4 py-3">Online</th>
                  <th className="px-4 py-3">Offline</th>
                  <th className="px-4 py-3">LOS</th>
                  <th className="px-4 py-3">Last Poll</th>
                  <th className="px-4 py-3 rounded-tr-lg text-right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {olts.map((olt) => {
                  const oltStat = stats.find(s => s.id === olt.id);
                  const test = testResults[olt.id];
                  return (
                    <tr key={olt.id} className="border-b border-border hover:bg-muted/50 transition-colors">
                      <td className="px-4 py-4 font-medium text-foreground">{olt.name}</td>
                      <td className="px-4 py-4">{olt.vendor.replace('_', ' ')}</td>
                      <td className="px-4 py-4 font-mono text-xs">{olt.ip_address}</td>
                      <td className="px-4 py-4">
                        <Badge
                          className={
                            olt.is_active
                              ? 'bg-green-500/10 text-green-500 border-green-500/20'
                              : 'bg-destructive/10 text-destructive border-destructive/20'
                          }
                        >
                          {olt.is_active ? 'CONNECTED' : 'DISCONNECTED'}
                        </Badge>
                        {test && !test.loading && (
                          <span className={`ml-2 text-xs ${test.status === 'CONNECTED' ? 'text-green-500' : 'text-destructive'}`}>
                            {test.status === 'CONNECTED' ? '✓ Reachable' : `✗ ${test.message || 'Unreachable'}`}
                          </span>
                        )}
                      </td>
                      <td className="px-4 py-4 font-medium text-blue-500">
                        {oltStat?.total_onu ?? '-'}
                      </td>
                      <td className="px-4 py-4 font-medium text-green-500">
                        {oltStat?.online ?? '-'}
                      </td>
                      <td className="px-4 py-4 font-medium text-gray-500">
                        {oltStat?.offline ?? '-'}
                      </td>
                      <td className="px-4 py-4 font-medium text-destructive">
                        {oltStat?.los ?? '-'}
                      </td>
                      <td className="px-4 py-4 text-xs text-muted-foreground">
                        {olt.last_connected_at
                          ? new Date(olt.last_connected_at).toLocaleString()
                          : '-'}
                      </td>
                      <td className="px-4 py-4 text-right">
                        <div className="flex items-center justify-end gap-1">
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            title="Test Connection"
                            onClick={() => handleTestConnection(olt.id)}
                            disabled={test?.loading}
                          >
                            {test?.loading
                              ? <Loader2 className="w-4 h-4 animate-spin" />
                              : <Wifi className="w-4 h-4" />}
                          </Button>
                          <Button
                            variant="ghost"
                            size="icon-sm"
                            title="Edit OLT"
                            onClick={() => openEditDialog(olt)}
                          >
                            <Pencil className="w-4 h-4" />
                          </Button>
                          <Button
                            variant="destructive"
                            size="icon-sm"
                            title="Delete OLT"
                            onClick={() => openDeleteDialog(olt)}
                          >
                            <Trash2 className="w-4 h-4" />
                          </Button>
                        </div>
                      </td>
                    </tr>
                  );
                })}
                {olts.length === 0 && (
                  <tr>
                    <td colSpan={7} className="px-6 py-12 text-center text-muted-foreground">
                      <Server className="w-10 h-10 mx-auto mb-3 opacity-30" />
                      <p className="font-medium">No OLT devices found</p>
                      <p className="text-xs mt-1">Click "Add OLT" to register your first device.</p>
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>

      {/* ── Edit Dialog ──────────────────────────────────── */}
      <Dialog open={editOpen} onOpenChange={setEditOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Edit OLT</DialogTitle>
            <DialogDescription>
              Update details for <strong>{selectedOLT?.name}</strong>. Leave password blank to keep unchanged.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleUpdate} className="space-y-4">
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">Name</label>
              <Input
                id="olt-edit-name"
                value={form.name}
                onChange={e => setForm(p => ({ ...p, name: e.target.value }))}
              />
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">Vendor</label>
              <Select
                value={form.vendor}
                onValueChange={(val: any) => setForm(p => ({ ...p, vendor: val || form.vendor }))}
              >
                <SelectTrigger className="w-full bg-card border-border">
                  <SelectValue placeholder="Select vendor" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ZTE_C320">ZTE C320</SelectItem>
                  <SelectItem value="ZTE_C300">ZTE C300</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">IP Address</label>
              <Input
                id="olt-edit-ip"
                value={form.ip_address}
                onChange={e => setForm(p => ({ ...p, ip_address: e.target.value }))}
              />
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">Username</label>
              <Input
                id="olt-edit-user"
                value={form.username}
                onChange={e => setForm(p => ({ ...p, username: e.target.value }))}
              />
            </div>
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">Password</label>
              <Input
                id="olt-edit-pass"
                type="password"
                placeholder="Leave blank to keep unchanged"
                value={form.password}
                onChange={e => setForm(p => ({ ...p, password: e.target.value }))}
              />
            </div>
            <DialogFooter>
              <Button type="submit" disabled={updateMutation.isPending}>
                {updateMutation.isPending ? <Loader2 className="w-4 h-4 mr-1 animate-spin" /> : <Pencil className="w-4 h-4 mr-1" />}
                Save Changes
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* ── Delete Confirmation Dialog ────────────────────── */}
      <Dialog open={deleteOpen} onOpenChange={setDeleteOpen}>
        <DialogContent className="sm:max-w-sm">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <AlertTriangle className="w-5 h-5 text-destructive" />
              Delete OLT
            </DialogTitle>
            <DialogDescription>
              Are you sure you want to delete <strong>{selectedOLT?.name}</strong>?
              This action cannot be undone.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteOpen(false)}>
              Cancel
            </Button>
            <Button
              variant="destructive"
              disabled={deleteMutation.isPending}
              onClick={() => selectedOLT && deleteMutation.mutate(selectedOLT.id)}
            >
              {deleteMutation.isPending ? <Loader2 className="w-4 h-4 mr-1 animate-spin" /> : <Trash2 className="w-4 h-4 mr-1" />}
              Delete
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default OLTMonitoringPage;

import { useState, useEffect } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Search, Loader2, MapPin, Router, Activity, Info, Download } from 'lucide-react';
import api from '@/lib/api';
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card';
import { useWebSocketEvent } from '@/hooks/useWebSocket';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';

interface Customer {
  id: number;
  customer_id: string;
  name: string;
  address: string;
  latitude: number;
  longitude: number;
  olt_id: number;
  pon_id: number;
  onu_id: string;
  onu_serial_number: string;
  status?: string;
  signal_rx?: number;
  signal_tx?: number;
  last_online_at?: string;
  last_offline_at?: string;
}

interface CustomersResponse {
  data: Customer[];
  meta: {
    total: number;
    page: number;
    page_size: number;
  };
}

const getStatusBadgeClass = (status?: string) => {
  switch (status) {
    case 'ONLINE':
      return 'bg-green-500/10 text-green-500';
    case 'LOS':
      return 'bg-red-500/10 text-red-500 animate-pulse';
    case 'DYING_GASP':
      return 'bg-orange-500/10 text-orange-500';
    case 'OFFLINE':
    default:
      return 'bg-neutral-500/10 text-neutral-500';
  }
};

const getStatusLabel = (status?: string) => {
  switch (status) {
    case 'DYING_GASP':
      return 'Dying Gasp';
    case 'ONLINE':
    case 'LOS':
    case 'OFFLINE':
      return status;
    default:
      return 'OFFLINE';
  }
};

const fetchCustomers = async (search: string, status: string, oltId: string): Promise<CustomersResponse> => {
  try {
    const { data } = await api.get('/customers', {
      params: { search, status, olt_id: oltId, page_size: 1000, page: 1 }
    });
    return data;
  } catch (error) {
    console.error('[Customers] Failed to fetch customers:', error);
    throw error;
  }
};

const fetchCustomer = async (id: number): Promise<Customer> => {
  try {
    const { data } = await api.get(`/customers/${id}`);
    return data.data;
  } catch (error) {
    console.error('[Customers] Failed to fetch customer detail:', error);
    throw error;
  }
};

const fetchOLTs = async () => {
  try {
    const { data } = await api.get('/olts');
    console.log('[Customers] Fetched OLTs:', data);
    // Backend returns { success: true, data: [...] }
    return Array.isArray(data?.data) ? data.data : [];
  } catch (error) {
    console.error('[Customers] Failed to fetch OLTs:', error);
    return [];
  }
};

const CustomersPage = () => {
  const queryClient = useQueryClient();
  const [searchTerm, setSearchTerm] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [oltFilter, setOltFilter] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');

  // Dialog state
  const [selectedCustomerId, setSelectedCustomerId] = useState<number | null>(null);
  const [detailOpen, setDetailOpen] = useState(false);

  // Log when component mounts
  useEffect(() => {
    console.log('[Customers] Component mounted');
    return () => {
      console.log('[Customers] Component unmounted');
    };
  }, []);


  // WebSocket Integration
  useWebSocketEvent('customer.status.changed', () => {
    queryClient.invalidateQueries({ queryKey: ['customers'] });
    if (selectedCustomerId) {
      queryClient.invalidateQueries({ queryKey: ['customer', selectedCustomerId] });
    }
  });

  // Simple debounce
  useEffect(() => {
    const handler = setTimeout(() => {
      setDebouncedSearch(searchTerm);
    }, 500);
    return () => clearTimeout(handler);
  }, [searchTerm]);

  const { data: olts, isLoading: isLoadingOLTs } = useQuery({
    queryKey: ['olts'],
    queryFn: fetchOLTs,
  });

  const { data, isLoading, error } = useQuery({
    queryKey: ['customers', debouncedSearch, statusFilter, oltFilter],
    queryFn: () => fetchCustomers(debouncedSearch, statusFilter, oltFilter),
  });

  const { data: customerDetail, isLoading: isLoadingDetail } = useQuery({
    queryKey: ['customer', selectedCustomerId],
    queryFn: () => fetchCustomer(selectedCustomerId!),
    enabled: !!selectedCustomerId && detailOpen,
  });

  const customers = data?.data ?? [];
  const totalCustomers = data?.meta?.total ?? 0;

  const handleOpenDetail = (id: number) => {
    setSelectedCustomerId(id);
    setDetailOpen(true);
  };

  const handleExportCSV = () => {
    if (customers.length === 0) {
      alert('No data to export');
      return;
    }

    const headers = ['Customer ID', 'Name', 'Address', 'Latitude', 'Longitude', 'OLT ID', 'PON ID', 'ONU SN', 'Status'];
    const csvContent = [
      headers.join(','),
      ...customers.map((c) =>
        `"${c.customer_id}","${c.name}","${c.address}",${c.latitude},${c.longitude},${c.olt_id},${c.pon_id},"${c.onu_serial_number}","${c.status || 'UNKNOWN'}"`
      )
    ].join('\n');

    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
    const link = document.createElement('a');
    const url = URL.createObjectURL(blob);

    link.setAttribute('href', url);
    link.setAttribute('download', `customers_export_${new Date().toISOString().split('T')[0]}.csv`);
    link.style.visibility = 'hidden';
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };


  return (
    <div className="space-y-6 animate-in fade-in duration-500 h-full flex flex-col">
      <Card className="border-border bg-card/50 backdrop-blur shrink-0">
        <CardHeader className="pb-4">
          <CardTitle className="text-2xl">Customer Database</CardTitle>
        </CardHeader>
        <CardContent>
          <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_220px_220px_auto]">
            <div className="relative">
              <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground w-5 h-5" />
              <input
                type="text"
                placeholder="Search customers by name, ID, or ONU SN..."
                value={searchTerm}
                onChange={(e) => setSearchTerm(e.target.value)}
                className="w-full pl-10 pr-4 py-3 bg-background border border-border rounded-lg text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-primary transition-all"
              />
            </div>
            <select
              value={oltFilter}
              onChange={(e) => setOltFilter(e.target.value)}
              className="px-4 py-3 bg-background border border-border rounded-lg text-foreground focus:outline-none focus:ring-2 focus:ring-primary min-w-0 disabled:opacity-50"
              disabled={isLoadingOLTs}
            >
              <option value="">
                {isLoadingOLTs ? 'Loading OLTs...' : 'All OLTs'}
              </option>
              {Array.isArray(olts) && olts.length > 0
                ? olts
                    .filter((olt: any) => olt && typeof olt === 'object' && olt.id && olt.name)
                    .map((olt: any) => (
                      <option key={olt.id} value={olt.id}>
                        {olt.name} ({olt.ip_address || 'N/A'})
                      </option>
                    ))
                : null}
            </select>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className="px-4 py-3 bg-background border border-border rounded-lg text-foreground focus:outline-none focus:ring-2 focus:ring-primary min-w-0"
            >
              <option value="">All Statuses</option>
              <option value="ONLINE">Online</option>
              <option value="OFFLINE">Offline</option>
              <option value="LOS">LOS</option>
              <option value="DYING_GASP">Dying Gasp</option>
            </select>
            <div className="flex gap-2">
              <Button variant="outline" className="h-12 border-border cursor-pointer whitespace-nowrap" onClick={handleExportCSV}>
                <Download className="w-5 h-5 mr-2" />
                Export CSV
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card className="flex-1 border-border bg-card/50 backdrop-blur overflow-hidden flex flex-col">
        <div className="overflow-auto flex-1">
          <table className="w-full text-sm text-left">
            <thead className="text-xs text-muted-foreground uppercase bg-muted sticky top-0 z-10 shadow-sm">
              <tr>
                <th className="px-6 py-4 font-medium">Customer ID</th>
                <th className="px-6 py-4 font-medium">Name</th>
                <th className="px-6 py-4 font-medium">Address</th>
                <th className="px-6 py-4 font-medium">ONU SN</th>
                <th className="px-6 py-4 font-medium">Status</th>
                <th className="px-6 py-4 font-medium text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {isLoading ? (
                <tr>
                  <td colSpan={6} className="px-6 py-10 text-center text-muted-foreground">
                    <div className="flex flex-col items-center justify-center gap-2">
                      <Loader2 className="w-6 h-6 animate-spin text-primary" />
                      <span>Loading customers...</span>
                    </div>
                  </td>
                </tr>
              ) : error ? (
                <tr>
                  <td colSpan={6} className="px-6 py-10 text-center text-destructive">
                    Failed to load customers.
                  </td>
                </tr>
              ) : customers.length === 0 ? (
                <tr>
                  <td colSpan={6} className="px-6 py-10 text-center text-muted-foreground">
                    {debouncedSearch ? `No customers found matching "${debouncedSearch}"` : 'No realtime customers found on connected OLTs'}
                  </td>
                </tr>
              ) : (
                customers.map((customer) => (
                  <tr key={customer.id} className="hover:bg-accent/50 transition-colors">
                    <td className="px-6 py-4 font-mono font-medium text-primary">
                      {customer.customer_id}
                    </td>
                    <td className="px-6 py-4 font-medium">{customer.name}</td>
                    <td className="px-6 py-4 text-muted-foreground truncate max-w-xs" title={customer.address}>
                      {customer.address}
                    </td>
                    <td className="px-6 py-4 font-mono text-xs">{customer.onu_serial_number || '-'}</td>
                    <td className="px-6 py-4">
                      <span className={`px-2 py-1 text-xs font-medium rounded-full ${getStatusBadgeClass(customer.status)}`}>
                        {getStatusLabel(customer.status)}
                      </span>
                    </td>
                    <td className="px-6 py-4 text-right">
                      <button
                        className="text-xs font-medium text-primary hover:underline px-3 py-1 bg-primary/10 rounded-md transition-colors"
                        onClick={() => handleOpenDetail(customer.id)}
                      >
                        View Details
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>
        <div className="p-4 border-t border-border flex justify-between items-center bg-card text-sm text-muted-foreground">
          <span>Showing {customers.length} of {totalCustomers} customers</span>
        </div>
      </Card>

      {/* Customer Detail Dialog */}
      <Dialog open={detailOpen} onOpenChange={setDetailOpen}>
        <DialogContent className="sm:max-w-xl">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <Info className="w-5 h-5 text-primary" />
              Customer Details
            </DialogTitle>
            <DialogDescription>
              Detailed information about the customer and their network connection.
            </DialogDescription>
          </DialogHeader>

          {isLoadingDetail ? (
            <div className="flex items-center justify-center py-8">
              <Loader2 className="w-8 h-8 animate-spin text-primary" />
            </div>
          ) : customerDetail ? (
            <div className="space-y-6">
              <div className="grid grid-cols-2 gap-4 border border-border p-4 rounded-lg bg-card/50">
                <div>
                  <div className="text-xs text-muted-foreground uppercase mb-1">Customer ID</div>
                  <div className="font-mono font-medium text-primary">{customerDetail.customer_id}</div>
                </div>
                <div>
                  <div className="text-xs text-muted-foreground uppercase mb-1">Name</div>
                  <div className="font-medium text-foreground">{customerDetail.name}</div>
                </div>
                <div className="col-span-2">
                  <div className="text-xs text-muted-foreground uppercase mb-1">Address</div>
                  <div className="text-sm text-foreground flex items-start gap-1">
                    <MapPin className="w-4 h-4 text-muted-foreground shrink-0 mt-0.5" />
                    <span>{customerDetail.address}</span>
                  </div>
                  {(customerDetail.latitude || customerDetail.longitude) && (
                    <div className="text-xs text-muted-foreground mt-1 ml-5 font-mono">
                      {customerDetail.latitude}, {customerDetail.longitude}
                    </div>
                  )}
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4 border border-border p-4 rounded-lg bg-card/50">
                <div>
                  <div className="text-xs text-muted-foreground uppercase mb-1">Status</div>
                  <span className={`inline-block px-2 py-1 text-xs font-medium rounded-full ${getStatusBadgeClass(customerDetail.status)}`}>
                    {getStatusLabel(customerDetail.status)}
                  </span>
                </div>
                <div>
                  <div className="text-xs text-muted-foreground uppercase mb-1">ONU SN</div>
                  <div className="font-mono text-sm">{customerDetail.onu_serial_number || '-'}</div>
                </div>
                <div>
                  <div className="text-xs text-muted-foreground uppercase mb-1">ONU Index</div>
                  <div className="font-mono text-sm">{customerDetail.onu_id || '-'}</div>
                </div>
                <div>
                  <div className="text-xs text-muted-foreground uppercase mb-1">Signals (Rx / Tx)</div>
                  <div className="font-mono text-sm flex items-center gap-2">
                    <Activity className="w-3 h-3 text-muted-foreground" />
                    <span className={customerDetail.signal_rx && customerDetail.signal_rx < -27 ? 'text-red-500' : ''}>
                      {customerDetail.signal_rx ? `${customerDetail.signal_rx.toFixed(2)} dBm` : '-'}
                    </span>
                    <span className="text-muted-foreground">/</span>
                    <span>{customerDetail.signal_tx ? `${customerDetail.signal_tx.toFixed(2)} dBm` : '-'}</span>
                  </div>
                </div>
                <div className="col-span-2 flex items-center gap-2 text-sm text-muted-foreground">
                  <Router className="w-4 h-4" />
                  <span>OLT ID: {customerDetail.olt_id}</span>
                  <span>•</span>
                  <span>PON ID: {customerDetail.pon_id}</span>
                </div>
              </div>
            </div>
          ) : (
            <div className="text-center py-8 text-destructive">Failed to load details.</div>
          )}
        </DialogContent>
      </Dialog>
    </div>
  );
};

export default CustomersPage;

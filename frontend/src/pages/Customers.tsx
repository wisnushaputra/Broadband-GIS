import { useState, useEffect, useRef } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Search, Loader2 } from 'lucide-react';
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
import { Badge } from '@/components/ui/badge';
import { MapPin, Router, Activity, Info, Upload, Download } from 'lucide-react';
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
  total: number;
  page: number;
  limit: number;
}

const fetchCustomers = async (search: string, status: string, oltId: string): Promise<CustomersResponse> => {
  const { data } = await api.get('/customers', {
    params: { search, status, olt_id: oltId, page_size: 1000, page: 1 }
  });
  return data;
};

const fetchCustomer = async (id: number): Promise<Customer> => {
  const { data } = await api.get(`/customers/${id}`);
  return data.data;
};

const fetchOLTs = async () => {
  const { data } = await api.get('/olts');
  return data.data;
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
  const [isUploading, setIsUploading] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);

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

  const { data: olts } = useQuery({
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

  const handleOpenDetail = (id: number) => {
    setSelectedCustomerId(id);
    setDetailOpen(true);
  };

  const handleFileUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    setIsUploading(true);
    const formData = new FormData();
    formData.append('file', file);

    try {
      await api.post('/customers/import', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      });
      queryClient.invalidateQueries({ queryKey: ['customers'] });
      alert('CSV uploaded successfully!');
    } catch (err: any) {
      console.error('Upload failed:', err);
      alert(err.response?.data?.message || 'Failed to upload CSV');
    } finally {
      setIsUploading(false);
      e.target.value = '';
    }
  };

  const handleDownloadFormat = () => {
    const header = "customer_id,name,address,latitude,longitude,olt,pon,onu_id,onu_sn\n";
    const example = "CUST001,John Doe,123 Main St,-6.200000,106.816666,1,1,1,ZTEGC0000001\n";
    const csvContent = header + example;
    
    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
    const link = document.createElement('a');
    const url = URL.createObjectURL(blob);
    
    link.setAttribute('href', url);
    link.setAttribute('download', 'customer_import_format.csv');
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
          <div className="flex flex-col md:flex-row gap-4">
            <div className="relative flex-1">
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
              className="px-4 py-3 bg-background border border-border rounded-lg text-foreground focus:outline-none focus:ring-2 focus:ring-primary min-w-[200px]"
            >
              <option value="">All OLTs</option>
              {olts?.map((olt: any) => (
                <option key={olt.id} value={olt.id}>
                  {olt.name} ({olt.ip_address})
                </option>
              ))}
            </select>
            <select
              value={statusFilter}
              onChange={(e) => setStatusFilter(e.target.value)}
              className="px-4 py-3 bg-background border border-border rounded-lg text-foreground focus:outline-none focus:ring-2 focus:ring-primary min-w-[200px]"
            >
              <option value="">All Statuses</option>
              <option value="ONLINE">Online</option>
              <option value="OFFLINE">Offline</option>
              <option value="LOS">LOS</option>
              <option value="DYING_GASP">Dying Gasp</option>
              <option value="OLT_DISCONNECT">OLT Disconnect</option>
            </select>
            <div className="flex gap-2">
              <Button variant="outline" className="h-12 border-border cursor-pointer whitespace-nowrap" onClick={handleDownloadFormat}>
                <Download className="w-5 h-5 mr-2" />
                Format CSV
              </Button>
              <input type="file" accept=".csv" className="hidden" ref={fileInputRef} onChange={handleFileUpload} />
              <Button variant="outline" className="h-12 border-border cursor-pointer whitespace-nowrap" onClick={() => fileInputRef.current?.click()}>
                {isUploading ? <Loader2 className="w-5 h-5 mr-2 animate-spin" /> : <Upload className="w-5 h-5 mr-2" />}
                Import CSV
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card className="flex-1 border-border bg-card/50 backdrop-blur overflow-hidden flex flex-col">
        <div className="overflow-auto flex-1 p-0">
          {oltFilter !== 'ALL' && data?.data && data.data.length > 0 && data.data.every(c => c.status === 'OLT_DISCONNECT') ? (
            <div className="flex flex-col items-center justify-center h-full min-h-[400px] text-center">
              <div className="w-16 h-16 rounded-full bg-destructive/10 flex items-center justify-center mb-4">
                <Activity className="w-8 h-8 text-destructive opacity-50" />
              </div>
              <h2 className="text-2xl font-bold text-foreground">OLT Disconnected</h2>
              <p className="text-muted-foreground mt-2 max-w-md">
                Cannot display customer data because the connection to this OLT device is currently lost.
              </p>
            </div>
          ) : (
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
                  <td colSpan={5} className="px-6 py-10 text-center text-muted-foreground">
                    <div className="flex flex-col items-center justify-center gap-2">
                      <Loader2 className="w-6 h-6 animate-spin text-primary" />
                      <span>Loading customers...</span>
                    </div>
                  </td>
                </tr>
              ) : error ? (
                <tr>
                  <td colSpan={5} className="px-6 py-10 text-center text-destructive">
                    Failed to load customers.
                  </td>
                </tr>
              ) : (data?.data?.filter(c => statusFilter === 'OLT_DISCONNECT' || c.status !== 'OLT_DISCONNECT')?.length === 0) ? (
                <tr>
                  <td colSpan={6} className="px-6 py-10 text-center text-muted-foreground">
                    No customers found matching "{debouncedSearch}"
                  </td>
                </tr>
              ) : (
                data?.data?.filter(c => statusFilter === 'OLT_DISCONNECT' || c.status !== 'OLT_DISCONNECT')?.map((customer) => (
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
                      {customer.status === 'ONLINE' && <span className="px-2 py-1 text-xs font-medium rounded-full bg-green-500/10 text-green-500">ONLINE</span>}
                      {customer.status === 'LOS' && <span className="px-2 py-1 text-xs font-medium rounded-full bg-red-500/10 text-red-500 animate-pulse">LOS</span>}
                      {customer.status === 'DYING_GASP' && <span className="px-2 py-1 text-xs font-medium rounded-full bg-orange-500/10 text-orange-500">DYING GASP</span>}
                      {customer.status === 'OLT_DISCONNECT' && <span className="px-2 py-1 text-xs font-medium rounded-full bg-purple-500/10 text-purple-500">OLT DISCONNECT</span>}
                      {(!customer.status || customer.status === 'OFFLINE') && <span className="px-2 py-1 text-xs font-medium rounded-full bg-neutral-500/10 text-neutral-500">OFFLINE</span>}
                    </td>
                    <td className="px-6 py-4 text-right">
                      <button 
                        className="text-xs font-medium text-primary hover:underline px-3 py-1 bg-primary/10 rounded-md"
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
          )}
        </div>
        <div className="p-4 border-t border-border flex justify-between items-center bg-card text-sm text-muted-foreground">
          <span>Showing {data?.data?.length || 0} of {data?.total || 0} customers</span>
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
                  <Badge className={
                    customerDetail.status === 'ONLINE' ? 'bg-green-500/10 text-green-500' :
                    customerDetail.status === 'LOS' ? 'bg-red-500/10 text-red-500' :
                    customerDetail.status === 'DYING_GASP' ? 'bg-orange-500/10 text-orange-500' :
                    'bg-gray-500/10 text-gray-500'
                  }>
                    {customerDetail.status || 'OFFLINE'}
                  </Badge>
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

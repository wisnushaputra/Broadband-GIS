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
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Badge } from '@/components/ui/badge';
import { Search, ChevronLeft, ChevronRight, FileText } from 'lucide-react';
import { format } from 'date-fns';

interface EventLog {
  id: number;
  customer_id: string;
  customer_name: string;
  old_status: string;
  new_status: string;
  message: string;
  created_at: string;
}

interface EventsResponse {
  data: EventLog[];
  total: number;
  page: number;
  limit: number;
}

const getStatusBadge = (status: string) => {
  switch (status) {
    case 'ONLINE': return <Badge variant="outline" className="bg-green-500/10 text-green-500 border-green-500/20">ONLINE</Badge>;
    case 'LOS': return <Badge variant="outline" className="bg-red-500/10 text-red-500 border-red-500/20">LOS</Badge>;
    case 'DYING_GASP': return <Badge variant="outline" className="bg-orange-500/10 text-orange-500 border-orange-500/20">DYING GASP</Badge>;
    case 'OLT_DISCONNECT': return <Badge variant="outline" className="bg-purple-500/10 text-purple-500 border-purple-500/20">OLT DISCONNECT</Badge>;
    case 'OFFLINE': return <Badge variant="outline" className="bg-neutral-500/10 text-neutral-500 border-neutral-500/20">OFFLINE</Badge>;
    default: return <Badge variant="outline">{status}</Badge>;
  }
};

const EventsPage = () => {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState<string>('ALL');
  const [search, setSearch] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [selectedEvent, setSelectedEvent] = useState<EventLog | null>(null);

  const fetchEvents = async (): Promise<EventsResponse> => {
    const params = new URLSearchParams({
      page: page.toString(),
      limit: '20',
    });
    if (status && status !== 'ALL') params.append('status', status);
    if (search) params.append('customer_id', search);

    const { data } = await api.get(`/events?${params.toString()}`);
    return data;
  };

  const { data, isLoading } = useQuery({
    queryKey: ['events', page, status, search],
    queryFn: fetchEvents,
  });

  useWebSocketEvent('event.created', () => {
    // Only invalidate page 1 to jump to newest
    queryClient.invalidateQueries({ queryKey: ['events'] });
  });

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault();
    setSearch(searchInput);
    setPage(1);
  };

  const totalPages = data ? Math.ceil(data.total / data.limit) : 1;

  return (
    <div className="space-y-6 animate-in fade-in duration-500">
      <div className="flex justify-between items-end">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Event Logs</h1>
          <p className="text-muted-foreground mt-1">
            Realtime history of ONU status changes.
          </p>
        </div>
      </div>

      {/* Filters */}
      <div className="flex flex-col sm:flex-row gap-4">
        <form onSubmit={handleSearch} className="flex-1 flex gap-2">
          <div className="relative flex-1 max-w-sm">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
            <Input 
              placeholder="Search message..." 
              className="pl-9 bg-card border-border"
              value={searchInput}
              onChange={(e: React.ChangeEvent<HTMLInputElement>) => setSearchInput(e.target.value)}
            />
          </div>
          <Button type="submit" variant="secondary">Search</Button>
        </form>

        <div className="flex items-center gap-2">
          <Select value={status} onValueChange={(val: any) => { setStatus(val); setPage(1); }}>
            <SelectTrigger className="w-[180px] bg-card border-border">
              <SelectValue placeholder="Filter Status" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="ALL">All Statuses</SelectItem>
              <SelectItem value="ONLINE">ONLINE</SelectItem>
              <SelectItem value="LOS">LOS</SelectItem>
              <SelectItem value="DYING_GASP">DYING GASP</SelectItem>
              <SelectItem value="OFFLINE">OFFLINE</SelectItem>
              <SelectItem value="OLT_DISCONNECT">OLT DISCONNECT</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>

      {/* Table */}
      <div className="border border-border rounded-lg bg-card overflow-hidden shadow-sm">
        <Table>
          <TableHeader>
            <TableRow className="hover:bg-transparent border-border">
              <TableHead>Time</TableHead>
              <TableHead>Customer</TableHead>
              <TableHead>Event</TableHead>
              <TableHead>Message</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <TableRow>
                <TableCell colSpan={4} className="text-center h-32 text-muted-foreground">
                  Loading events...
                </TableCell>
              </TableRow>
            ) : data?.data && data.data.length > 0 ? (
              data.data.map((event) => (
                <TableRow 
                  key={event.id} 
                  className="border-border hover:bg-muted/50 transition-colors cursor-pointer"
                  onClick={() => setSelectedEvent(event)}
                >
                  <TableCell className="whitespace-nowrap font-medium text-foreground/80">
                    {format(new Date(event.created_at), 'dd MMM yyyy HH:mm:ss')}
                  </TableCell>
                  <TableCell>
                    <div className="font-medium text-foreground">{event.customer_name}</div>
                    <div className="text-xs text-muted-foreground">{event.customer_id}</div>
                  </TableCell>
                  <TableCell>
                    <div className="flex items-center gap-2">
                      {getStatusBadge(event.old_status)}
                      <ChevronRight className="w-4 h-4 text-muted-foreground" />
                      {getStatusBadge(event.new_status)}
                    </div>
                  </TableCell>
                  <TableCell className="text-muted-foreground max-w-xs truncate">
                    {event.message}
                  </TableCell>
                </TableRow>
              ))
            ) : (
              <TableRow>
                <TableCell colSpan={4} className="text-center h-32 text-muted-foreground">
                  No events found.
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>

      {/* Pagination */}
      {data && data.total > 0 && (
        <div className="flex items-center justify-between px-2">
          <div className="text-sm text-muted-foreground">
            Showing <span className="font-medium text-foreground">{((page - 1) * data.limit) + 1}</span> to{' '}
            <span className="font-medium text-foreground">{Math.min(page * data.limit, data.total)}</span> of{' '}
            <span className="font-medium text-foreground">{data.total}</span> events
          </div>
          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={() => setPage((p) => Math.max(1, p - 1))}
              disabled={page === 1}
              className="border-border"
            >
              <ChevronLeft className="w-4 h-4 mr-1" /> Previous
            </Button>
            <Button
              variant="outline"
              size="sm"
              onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
              disabled={page === totalPages}
              className="border-border"
            >
              Next <ChevronRight className="w-4 h-4 ml-1" />
            </Button>
          </div>
        </div>
      )}

      {/* Event Details Dialog */}
      <Dialog open={selectedEvent !== null} onOpenChange={(open: boolean) => !open && setSelectedEvent(null)}>
        <DialogContent className="sm:max-w-[500px]">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2 text-xl">
              <FileText className="w-5 h-5 text-primary" />
              Event Details
            </DialogTitle>
          </DialogHeader>
          
          {selectedEvent && (
            <div className="space-y-6 pt-4">
              <div className="grid grid-cols-2 gap-4 bg-muted/30 p-4 rounded-lg border border-border">
                <div>
                  <div className="text-sm text-muted-foreground mb-1">Time</div>
                  <div className="font-medium text-foreground">
                    {format(new Date(selectedEvent.created_at), 'dd MMM yyyy')}
                    <br />
                    {format(new Date(selectedEvent.created_at), 'HH:mm:ss')}
                  </div>
                </div>
                <div>
                  <div className="text-sm text-muted-foreground mb-1">Customer</div>
                  <div className="font-medium text-foreground">{selectedEvent.customer_name}</div>
                  <div className="text-sm text-muted-foreground">{selectedEvent.customer_id}</div>
                </div>
              </div>

              <div className="space-y-3">
                <h4 className="text-sm font-medium text-muted-foreground uppercase tracking-wider">Status Transition</h4>
                <div className="flex items-center gap-4 bg-card border border-border p-4 rounded-lg shadow-sm">
                  <div className="flex-1 text-center">
                    <div className="text-xs text-muted-foreground mb-2">Previous Status</div>
                    {getStatusBadge(selectedEvent.old_status)}
                  </div>
                  <ChevronRight className="w-6 h-6 text-muted-foreground/50 flex-shrink-0" />
                  <div className="flex-1 text-center">
                    <div className="text-xs text-muted-foreground mb-2">New Status</div>
                    {getStatusBadge(selectedEvent.new_status)}
                  </div>
                </div>
              </div>

              <div className="space-y-2">
                <h4 className="text-sm font-medium text-muted-foreground uppercase tracking-wider">Message</h4>
                <div className="bg-card border border-border p-4 rounded-lg shadow-sm text-sm text-foreground/90">
                  {selectedEvent.message}
                </div>
              </div>
            </div>
          )}
        </DialogContent>
      </Dialog>

    </div>
  );
};

export default EventsPage;

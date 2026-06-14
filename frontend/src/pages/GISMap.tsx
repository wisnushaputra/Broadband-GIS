import { useQuery, useQueryClient } from '@tanstack/react-query';
import { MapContainer, TileLayer, Marker, Popup } from 'react-leaflet';
import MarkerClusterGroup from 'react-leaflet-cluster';
import L from 'leaflet';
import 'leaflet/dist/leaflet.css';
import api from '@/lib/api';
import { Card } from '@/components/ui/card';
import { useWebSocketEvent } from '@/hooks/useWebSocket';

// Fix Leaflet's default icon paths
delete (L.Icon.Default.prototype as any)._getIconUrl;
L.Icon.Default.mergeOptions({
  iconRetinaUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon-2x.png',
  iconUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-icon.png',
  shadowUrl: 'https://unpkg.com/leaflet@1.9.4/dist/images/marker-shadow.png',
});

interface MapCustomer {
  customer_id: string;
  name: string;
  latitude: number;
  longitude: number;
  status: string;
  olt: string;
  pon: string;
  onu_id: string;
}

const fetchMapCustomers = async (): Promise<MapCustomer[]> => {
  const { data } = await api.get('/map/customers');
  return data;
};

// Create custom icons based on status
const createStatusIcon = (status: string) => {
  let color = '#64748b'; // OFFLINE (slate-500)
  if (status === 'ONLINE') color = '#22c55e'; // GREEN (green-500)
  if (status === 'LOS') color = '#ef4444'; // RED (red-500)
  if (status === 'DYING_GASP') color = '#f59e0b'; // ORANGE (amber-500)

  const markerHtml = `
    <div style="
      background-color: ${color};
      width: 16px;
      height: 16px;
      display: block;
      left: -8px;
      top: -8px;
      position: relative;
      border-radius: 50%;
      border: 2px solid #1e293b;
      box-shadow: 0 0 10px ${color};
    "></div>
  `;

  return L.divIcon({
    className: 'custom-div-icon',
    html: markerHtml,
    iconSize: [16, 16],
    iconAnchor: [8, 8],
    popupAnchor: [0, -8],
  });
};

// Custom cluster icon matching Dark Theme
const createClusterCustomIcon = function (cluster: any) {
  return L.divIcon({
    html: `<div class="flex items-center justify-center w-10 h-10 bg-primary/20 text-primary border-2 border-primary rounded-full font-bold shadow-lg shadow-primary/20"><span>${cluster.getChildCount()}</span></div>`,
    className: 'custom-marker-cluster',
    iconSize: L.point(40, 40, true),
  });
};

const GISMap = () => {
  const queryClient = useQueryClient();

  const { data: customers, isLoading } = useQuery({
    queryKey: ['map-customers'],
    queryFn: fetchMapCustomers,
    refetchInterval: false,
  });

  useWebSocketEvent('customer.status.changed', () => {
    queryClient.invalidateQueries({ queryKey: ['map-customers'] });
  });

  const defaultCenter: [number, number] = [-6.874639, 109.059651];

  if (isLoading) {
    return <div className="flex items-center justify-center h-full animate-pulse text-muted-foreground">Loading Map Data...</div>;
  }

  return (
    <Card className="h-full overflow-hidden border-border bg-card">
      <MapContainer 
        center={defaultCenter} 
        zoom={13} 
        style={{ height: '100%', width: '100%' }}
        zoomControl={false}
      >
        {/* Dark Mode Tile Layer (CartoDB Dark Matter) */}
        <TileLayer
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors &copy; <a href="https://carto.com/attributions">CARTO</a>'
          url="https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png"
        />

        <MarkerClusterGroup
          chunkedLoading
          iconCreateFunction={createClusterCustomIcon}
          maxClusterRadius={50}
        >
          {customers?.map((customer) => (
            <Marker
              key={customer.customer_id}
              position={[customer.latitude, customer.longitude]}
              icon={createStatusIcon(customer.status)}
            >
              <Popup className="dark-popup">
                <div className="p-1">
                  <h3 className="font-bold text-sm mb-1">{customer.name}</h3>
                  <div className="grid grid-cols-2 gap-x-4 gap-y-1 text-xs text-muted-foreground">
                    <span>ID:</span> <span className="font-mono text-foreground">{customer.customer_id}</span>
                    <span>Status:</span> 
                    <span className={`font-bold ${
                      customer.status === 'ONLINE' ? 'text-green-500' :
                      customer.status === 'LOS' ? 'text-red-500' :
                      customer.status === 'DYING_GASP' ? 'text-amber-500' : 'text-slate-500'
                    }`}>
                      {customer.status}
                    </span>
                    <span>OLT:</span> <span className="text-foreground">{customer.olt}</span>
                    <span>PON:</span> <span className="text-foreground">{customer.pon}</span>
                    <span>ONU ID:</span> <span className="text-foreground">{customer.onu_id}</span>
                  </div>
                </div>
              </Popup>
            </Marker>
          ))}
        </MarkerClusterGroup>
      </MapContainer>
    </Card>
  );
};

export default GISMap;

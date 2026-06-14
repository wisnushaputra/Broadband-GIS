import { useState, useEffect } from 'react';
import { useQuery, useMutation } from '@tanstack/react-query';
import api from '@/lib/api';
import { Save, AlertTriangle, Settings2, Clock, ShieldAlert } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

interface SettingsData {
  polling_interval: number;
  mass_outage_threshold: number;
  event_retention_days: number;
}

const SettingsPage = () => {
  const [formData, setFormData] = useState<SettingsData>({
    polling_interval: 60,
    mass_outage_threshold: 30,
    event_retention_days: 30,
  });

  const { data, isLoading } = useQuery({
    queryKey: ['settings'],
    queryFn: async () => {
      const { data } = await api.get<SettingsData>('/settings');
      return data;
    },
  });

  useEffect(() => {
    if (data) {
      setFormData(data);
    }
  }, [data]);

  const mutation = useMutation({
    mutationFn: async (newSettings: SettingsData) => {
      const { data } = await api.put('/settings', newSettings);
      return data;
    },
    onSuccess: () => {
      alert("Settings updated successfully! Changes to Polling Interval and Threshold will take effect immediately.");
    },
    onError: () => {
      alert("Failed to update settings. Please check your inputs.");
    }
  });

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: parseInt(value) || 0,
    }));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (formData.polling_interval < 5) {
      alert("Polling interval cannot be less than 5 seconds.");
      return;
    }
    mutation.mutate(formData);
  };

  if (isLoading) {
    return <div className="p-8 text-center text-muted-foreground animate-pulse">Loading settings...</div>;
  }

  return (
    <div className="max-w-4xl mx-auto space-y-6 animate-in fade-in duration-500">
      <div className="flex justify-between items-end mb-8">
        <div>
          <h1 className="text-3xl font-bold tracking-tight flex items-center gap-2">
            <Settings2 className="w-8 h-8 text-primary" />
            System Settings
          </h1>
          <p className="text-muted-foreground mt-1">
            Configure application thresholds and background engine behaviors.
          </p>
        </div>
      </div>

      <form onSubmit={handleSubmit} className="space-y-6">
        <Card className="border-border">
          <CardHeader>
            <CardTitle className="text-xl flex items-center gap-2">
              <Clock className="w-5 h-5 text-blue-500" />
              Polling Engine
            </CardTitle>
            <CardDescription>
              Control how often the backend queries OLT devices for status updates.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">
                Polling Interval (Seconds)
              </label>
              <Input
                type="number"
                name="polling_interval"
                value={formData.polling_interval}
                onChange={handleChange}
                min={5}
                max={3600}
                className="max-w-xs"
              />
              <p className="text-xs text-muted-foreground">
                Minimum 5 seconds. Too low values might overload OLT CPU.
              </p>
            </div>
          </CardContent>
        </Card>

        <Card className="border-border border-l-4 border-l-orange-500">
          <CardHeader>
            <CardTitle className="text-xl flex items-center gap-2">
              <AlertTriangle className="w-5 h-5 text-orange-500" />
              Mass Outage Detection
            </CardTitle>
            <CardDescription>
              Configure the threshold required to trigger a Mass Outage Alert on the dashboard.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">
                Outage Threshold (%)
              </label>
              <Input
                type="number"
                name="mass_outage_threshold"
                value={formData.mass_outage_threshold}
                onChange={handleChange}
                min={1}
                max={100}
                className="max-w-xs"
              />
              <p className="text-xs text-muted-foreground">
                Percentage of ONUs on a single PON that must go offline to trigger an alert.
              </p>
            </div>
          </CardContent>
        </Card>

        <Card className="border-border">
          <CardHeader>
            <CardTitle className="text-xl flex items-center gap-2">
              <ShieldAlert className="w-5 h-5 text-green-500" />
              Data Retention
            </CardTitle>
            <CardDescription>
              Manage how long historical logs are kept in the database.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="space-y-2">
              <label className="text-sm font-medium text-foreground">
                Event Log Retention (Days)
              </label>
              <Input
                type="number"
                name="event_retention_days"
                value={formData.event_retention_days}
                onChange={handleChange}
                min={1}
                className="max-w-xs"
              />
              <p className="text-xs text-muted-foreground">
                Event logs older than this will be permanently purged (Feature placeholder).
              </p>
            </div>
          </CardContent>
        </Card>

        <div className="flex justify-end gap-4">
          <Button
            type="button"
            variant="outline"
            onClick={() => setFormData(data || formData)}
            disabled={mutation.isPending}
          >
            Reset
          </Button>
          <Button type="submit" disabled={mutation.isPending}>
            {mutation.isPending ? "Saving..." : "Save Settings"}
            <Save className="w-4 h-4 ml-2" />
          </Button>
        </div>
      </form>
    </div>
  );
};

export default SettingsPage;

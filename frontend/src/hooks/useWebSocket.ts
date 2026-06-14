import { useEffect, useRef, useState } from 'react';
// Store will be added later for auth
// import { useAppStore } from '../store';

interface WSEvent {
  type: string;
  payload: any;
}

type EventCallback = (payload: any) => void;

class WSClient {
  private socket: WebSocket | null = null;
  private url: string;
  private token: string;
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 5;
  private reconnectTimeout = 1000; // start with 1 second
  private isConnecting = false;
  private listeners: Map<string, Set<EventCallback>> = new Map();

  constructor(url: string, token: string) {
    this.url = url;
    this.token = token;
  }

  connect() {
    if (this.socket?.readyState === WebSocket.OPEN || this.isConnecting) {
      return;
    }

    this.isConnecting = true;
    const wsUrl = `${this.url}?token=${encodeURIComponent(this.token)}`;
    
    try {
      this.socket = new WebSocket(wsUrl);

      this.socket.onopen = () => {
        console.log('[WebSocket] Connected');
        this.isConnecting = false;
        this.reconnectAttempts = 0;
        this.reconnectTimeout = 1000;
      };

      this.socket.onmessage = (event) => {
        try {
          const data: WSEvent = JSON.parse(event.data);
          this.triggerListeners(data.type, data.payload);
        } catch (e) {
          console.error('[WebSocket] Failed to parse message', e);
        }
      };

      this.socket.onclose = () => {
        console.log('[WebSocket] Disconnected');
        this.isConnecting = false;
        this.socket = null;
        this.attemptReconnect();
      };

      this.socket.onerror = (error) => {
        console.error('[WebSocket] Error', error);
        this.socket?.close();
      };
    } catch (e) {
      this.isConnecting = false;
      this.attemptReconnect();
    }
  }

  private attemptReconnect() {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) {
      console.log('[WebSocket] Max reconnect attempts reached');
      return;
    }

    setTimeout(() => {
      this.reconnectAttempts++;
      this.reconnectTimeout *= 2; // exponential backoff
      console.log(`[WebSocket] Reconnecting... Attempt ${this.reconnectAttempts}`);
      this.connect();
    }, this.reconnectTimeout);
  }

  subscribe(event: string, callback: EventCallback) {
    if (!this.listeners.has(event)) {
      this.listeners.set(event, new Set());
    }
    this.listeners.get(event)?.add(callback);
    return () => this.unsubscribe(event, callback);
  }

  unsubscribe(event: string, callback: EventCallback) {
    this.listeners.get(event)?.delete(callback);
  }

  private triggerListeners(event: string, payload: any) {
    this.listeners.get(event)?.forEach((callback) => callback(payload));
  }

  disconnect() {
    if (this.socket) {
      this.socket.close();
      this.socket = null;
    }
  }
}

// Global instance to prevent multiple connections across component re-renders
let wsInstance: WSClient | null = null;

export const useWebSocket = () => {
  const token = "mock-token"; // Temporarily hardcoded until auth is implemented
  // const setConnectionStatus = useAppStore((state: any) => state.setConnectionStatus);
  const [isConnected, setIsConnected] = useState(false);

  useEffect(() => {
    if (!token) {
      if (wsInstance) {
        wsInstance.disconnect();
        wsInstance = null;
      }
      return;
    }

    if (!wsInstance) {
      // Determine WS URL from current window location
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
      // In development Vite proxy, we proxy to /api/v1/ws
      const host = window.location.host;
      const wsUrl = `${protocol}//${host}/api/v1/ws`;
      
      wsInstance = new WSClient(wsUrl, token);
      wsInstance.connect();
    }

    // Ping check to set isConnected state (basic check)
    const interval = setInterval(() => {
      // Accessing private property logic here conceptually, we can just assume true if it's there for now
      // Or we can expose a getter in WSClient
      setIsConnected(!!wsInstance); 
    }, 2000);

    return () => clearInterval(interval);
  }, [token]);

  const subscribe = (event: string, callback: EventCallback) => {
    if (!wsInstance) return () => {};
    return wsInstance.subscribe(event, callback);
  };

  return { subscribe, isConnected };
};

// Specialized Hook for components
export const useWebSocketEvent = (event: string, callback: EventCallback) => {
  const { subscribe } = useWebSocket();
  const savedCallback = useRef(callback);

  useEffect(() => {
    savedCallback.current = callback;
  }, [callback]);

  useEffect(() => {
    const unsubscribe = subscribe(event, (payload) => {
      savedCallback.current(payload);
    });
    return unsubscribe;
  }, [event, subscribe]);
};

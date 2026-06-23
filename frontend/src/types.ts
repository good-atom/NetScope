export type TrafficPoint = {
  at: string;
  download: number;
  upload: number;
};

export type Device = {
  id: string;
  name: string;
  ip: string;
  mac: string;
  interface: string;
  type: "device" | "router" | "server" | string;
  online: boolean;
  lastSeen: string;
};

export type Snapshot = {
  timestamp: string;
  system: {
    hostname: string;
    interface: string;
    localIp: string;
    gatewayIp: string;
  };
  traffic: {
    downloadMbps: number;
    uploadMbps: number;
    totalRxBytes: number;
    totalTxBytes: number;
    latencyMs: number;
    internetUp: boolean;
  };
  history: TrafficPoint[];
  devices: Device[];
  router: {
    name: string;
    ip: string;
    mac: string;
    online: boolean;
    latencyMs: number;
  };
  collection: {
    mode: string;
    message?: string;
    generation: number;
  };
};

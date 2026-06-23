import type { Snapshot } from "./types";

const now = Date.now();
const history = Array.from({ length: 42 }, (_, index) => {
  const wave = Math.sin(index / 4) * 18;
  const burst = index === 27 || index === 28 ? 32 : 0;
  return {
    at: new Date(now - (41 - index) * 3000).toISOString(),
    download: Math.max(1, 31 + wave + burst + (index % 4) * 2.3),
    upload: Math.max(0.4, 6 + Math.cos(index / 3) * 3 + (index % 3) * 0.7)
  };
});

export const demoSnapshot: Snapshot = {
  timestamp: new Date(now).toISOString(),
  system: {
    hostname: "netscope-hub",
    interface: "en0",
    localIp: "192.168.1.10",
    gatewayIp: "192.168.1.1"
  },
  traffic: {
    downloadMbps: 74.82,
    uploadMbps: 12.46,
    totalRxBytes: 488_621_310_312,
    totalTxBytes: 64_729_992_116,
    latencyMs: 8.4,
    internetUp: true
  },
  history,
  devices: [
    {
      id: "1",
      name: "Main router",
      ip: "192.168.1.1",
      mac: "a4:91:b1:73:2f:10",
      interface: "en0",
      type: "router",
      online: true,
      lastSeen: new Date(now).toISOString()
    },
    {
      id: "2",
      name: "netscope-hub",
      ip: "192.168.1.10",
      mac: "2c:f0:5d:1b:90:7a",
      interface: "en0",
      type: "server",
      online: true,
      lastSeen: new Date(now).toISOString()
    },
    {
      id: "3",
      name: "Living room TV",
      ip: "192.168.1.24",
      mac: "7c:45:2d:91:0e:22",
      interface: "wlan0",
      type: "device",
      online: true,
      lastSeen: new Date(now - 8000).toISOString()
    },
    {
      id: "4",
      name: "Workstation",
      ip: "192.168.1.36",
      mac: "90:09:d0:51:87:31",
      interface: "wlan0",
      type: "device",
      online: true,
      lastSeen: new Date(now - 12000).toISOString()
    },
    {
      id: "5",
      name: "ESP32 climate",
      ip: "192.168.1.51",
      mac: "30:ae:a4:12:77:09",
      interface: "wlan0",
      type: "device",
      online: true,
      lastSeen: new Date(now - 4000).toISOString()
    },
    {
      id: "6",
      name: "Garage camera",
      ip: "192.168.1.68",
      mac: "d8:3a:dd:0f:11:8a",
      interface: "wlan0",
      type: "device",
      online: false,
      lastSeen: new Date(now - 1000 * 60 * 18).toISOString()
    },
    {
      id: "7",
      name: "Old tablet",
      ip: "192.168.1.72",
      mac: "c0:ee:fb:84:10:da",
      interface: "wlan0",
      type: "device",
      online: false,
      lastSeen: new Date(now - 1000 * 60 * 47).toISOString()
    }
  ],
  router: {
    name: "Main router",
    ip: "192.168.1.1",
    mac: "a4:91:b1:73:2f:10",
    online: true,
    latencyMs: 1.7
  },
  collection: {
    mode: "demo",
    message: "Preview data",
    generation: 42
  }
};

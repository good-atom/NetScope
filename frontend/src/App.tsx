import { useCallback, useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import {
  Activity,
  ArrowDown,
  ArrowUp,
  CircleGauge,
  Clock3,
  Cpu,
  Database,
  Gauge,
  HardDrive,
  Laptop,
  Network,
  Radio,
  RefreshCw,
  Router,
  Search,
  Server,
  Settings2,
  ShieldCheck,
  Wifi,
  WifiOff
} from "lucide-react";
import { demoSnapshot } from "./mock";
import type { Device, Snapshot, TrafficPoint } from "./types";

type DeviceFilter = "all" | "online" | "offline";

const navigation = [
  { id: "overview", label: "Overview", icon: CircleGauge },
  { id: "traffic", label: "Traffic", icon: Activity },
  { id: "devices", label: "Devices", icon: Laptop },
  { id: "router", label: "Router", icon: Router }
];

function App() {
  const [snapshot, setSnapshot] = useState<Snapshot>(demoSnapshot);
  const [usingDemo, setUsingDemo] = useState(true);
  const [loading, setLoading] = useState(false);
  const [filter, setFilter] = useState<DeviceFilter>("all");
  const [query, setQuery] = useState("");

  const loadSnapshot = useCallback(async () => {
    setLoading(true);
    try {
      const response = await fetch("/api/v1/snapshot", { cache: "no-store" });
      if (!response.ok) throw new Error(`API returned ${response.status}`);
      const payload = (await response.json()) as Snapshot;
      setSnapshot(payload);
      setUsingDemo(false);
    } catch {
      setUsingDemo(true);
      setSnapshot((current) => ({
        ...current,
        timestamp: new Date().toISOString()
      }));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadSnapshot();
    const timer = window.setInterval(loadSnapshot, 3000);
    return () => window.clearInterval(timer);
  }, [loadSnapshot]);

  const onlineDevices = snapshot.devices.filter((device) => device.online).length;
  const offlineDevices = snapshot.devices.length - onlineDevices;
  const filteredDevices = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return snapshot.devices.filter((device) => {
      const matchesStatus =
        filter === "all" ||
        (filter === "online" && device.online) ||
        (filter === "offline" && !device.online);
      const matchesQuery =
        !normalized ||
        `${device.name} ${device.ip} ${device.mac} ${device.type}`
          .toLowerCase()
          .includes(normalized);
      return matchesStatus && matchesQuery;
    });
  }, [filter, query, snapshot.devices]);

  const chartData = snapshot.history.map((point) => ({
    ...point,
    label: new Date(point.at).toLocaleTimeString([], {
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit"
    })
  }));

  const scrollTo = (id: string) => {
    document.getElementById(id)?.scrollIntoView({ behavior: "smooth", block: "start" });
  };

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <button className="brand" onClick={() => scrollTo("overview")} aria-label="NetScope home">
          <span className="brand-mark">
            <Radio size={20} />
          </span>
          <span>
            <strong>NetScope</strong>
            <small>LAN observatory</small>
          </span>
        </button>

        <nav className="nav-list" aria-label="Dashboard sections">
          {navigation.map(({ id, label, icon: Icon }, index) => (
            <button
              key={id}
              className={index === 0 ? "nav-item active" : "nav-item"}
              onClick={() => scrollTo(id)}
            >
              <Icon size={17} />
              <span>{label}</span>
            </button>
          ))}
        </nav>

        <div className="sidebar-network">
          <div className="sidebar-network-head">
            <span className={`status-dot ${snapshot.traffic.internetUp ? "online" : "offline"}`} />
            <span>{snapshot.traffic.internetUp ? "Internet online" : "Internet offline"}</span>
          </div>
          <strong>{snapshot.system.localIp || "Detecting address"}</strong>
          <small>{snapshot.system.interface || "network interface"}</small>
        </div>

        <div className="sidebar-footer">
          <ShieldCheck size={16} />
          <span>Local-only telemetry</span>
        </div>
      </aside>

      <main className="main-content">
        <header className="topbar" id="overview">
          <div>
            <div className="eyebrow">Network operations</div>
            <h1>Local network overview</h1>
          </div>
          <div className="topbar-actions">
            {usingDemo && <span className="demo-badge">Preview data</span>}
            <span className="last-update">
              <Clock3 size={14} />
              {formatTime(snapshot.timestamp)}
            </span>
            <button
              className="icon-button"
              onClick={() => void loadSnapshot()}
              title="Refresh network data"
              aria-label="Refresh network data"
            >
              <RefreshCw size={17} className={loading ? "spin" : ""} />
            </button>
          </div>
        </header>

        <section className="metrics-grid" aria-label="Current network metrics">
          <MetricCard
            icon={ArrowDown}
            tone="cyan"
            label="Download"
            value={formatRate(snapshot.traffic.downloadMbps)}
            detail={formatBytes(snapshot.traffic.totalRxBytes)}
          />
          <MetricCard
            icon={ArrowUp}
            tone="violet"
            label="Upload"
            value={formatRate(snapshot.traffic.uploadMbps)}
            detail={formatBytes(snapshot.traffic.totalTxBytes)}
          />
          <MetricCard
            icon={Gauge}
            tone="amber"
            label="Internet latency"
            value={snapshot.traffic.internetUp ? `${snapshot.traffic.latencyMs.toFixed(1)} ms` : "Offline"}
            detail={latencyQuality(snapshot.traffic.latencyMs, snapshot.traffic.internetUp)}
          />
          <MetricCard
            icon={Laptop}
            tone="green"
            label="Active devices"
            value={`${onlineDevices}`}
            detail={`${offlineDevices} inactive`}
          />
        </section>

        <section className="dashboard-grid" id="traffic">
          <article className="panel traffic-panel">
            <PanelHeader
              title="Traffic throughput"
              subtitle={`Live interface · ${snapshot.system.interface || "detecting"}`}
              icon={Activity}
            >
              <div className="chart-legend">
                <span><i className="legend-line download" />Download</span>
                <span><i className="legend-line upload" />Upload</span>
              </div>
            </PanelHeader>
            <div className="chart-wrap">
              <TrafficChart data={chartData} />
            </div>
          </article>

          <article className="panel health-panel">
            <PanelHeader title="Network health" subtitle="Current service quality" icon={ShieldCheck} />
            <div className="health-score">
              <div className="health-ring">
                <span>{healthScore(snapshot)}</span>
                <small>score</small>
              </div>
              <div>
                <strong>{healthLabel(snapshot)}</strong>
                <p>Gateway and internet checks are responding normally.</p>
              </div>
            </div>
            <div className="health-bars">
              <HealthBar label="Internet" value={snapshot.traffic.internetUp ? 100 : 0} tone="green" />
              <HealthBar
                label="Latency"
                value={snapshot.traffic.internetUp ? Math.max(20, 100 - snapshot.traffic.latencyMs * 2) : 0}
                tone="cyan"
              />
              <HealthBar
                label="Device availability"
                value={snapshot.devices.length ? (onlineDevices / snapshot.devices.length) * 100 : 0}
                tone="violet"
              />
            </div>
            <div className="health-meta">
              <span>Collector</span>
              <strong>{snapshot.collection.mode}</strong>
              <span>Sample</span>
              <strong>#{snapshot.collection.generation}</strong>
            </div>
          </article>
        </section>

        <section className="panel devices-panel" id="devices">
          <PanelHeader
            title="Network devices"
            subtitle={`${snapshot.devices.length} discovered · ${onlineDevices} active`}
            icon={Network}
          >
            <div className="device-tools">
              <div className="status-legend" aria-label="Device status legend">
                <span><i className="status-dot online" />Active</span>
                <span><i className="status-dot offline" />Inactive</span>
              </div>
              <div className="segmented" role="group" aria-label="Filter devices by status">
                {(["all", "online", "offline"] as DeviceFilter[]).map((item) => (
                  <button
                    key={item}
                    className={filter === item ? "selected" : ""}
                    onClick={() => setFilter(item)}
                  >
                    {item}
                  </button>
                ))}
              </div>
              <label className="search-box">
                <Search size={15} />
                <input
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  placeholder="Search devices"
                  aria-label="Search devices"
                />
              </label>
            </div>
          </PanelHeader>

          <div className="table-wrap">
            <table>
              <thead>
                <tr>
                  <th>Status</th>
                  <th>Device</th>
                  <th>IP address</th>
                  <th>MAC address</th>
                  <th>Interface</th>
                  <th>Last seen</th>
                </tr>
              </thead>
              <tbody>
                {filteredDevices.map((device) => (
                  <DeviceRow key={device.id} device={device} />
                ))}
              </tbody>
            </table>
            {filteredDevices.length === 0 && (
              <div className="empty-state">
                <WifiOff size={21} />
                <span>No devices match this filter</span>
              </div>
            )}
          </div>
        </section>

        <section className="bottom-grid" id="router">
          <article className="panel router-panel">
            <PanelHeader title="Primary router" subtitle="Default network gateway" icon={Router} />
            <div className="router-main">
              <div className="router-icon">
                <Router size={28} />
                <span className={`status-dot ${snapshot.router.online ? "online" : "offline"}`} />
              </div>
              <div className="router-title">
                <strong>{snapshot.router.name}</strong>
                <span>{snapshot.router.ip || "Not detected"}</span>
              </div>
              <span className={`status-pill ${snapshot.router.online ? "online" : "offline"}`}>
                {snapshot.router.online ? "Online" : "Offline"}
              </span>
            </div>
            <div className="router-stats">
              <InfoCell label="Gateway" value={snapshot.system.gatewayIp || "—"} icon={Network} />
              <InfoCell label="Latency" value={`${snapshot.router.latencyMs.toFixed(1)} ms`} icon={Gauge} />
              <InfoCell label="MAC" value={snapshot.router.mac || "Not resolved"} icon={Cpu} />
            </div>
          </article>

          <article className="panel system-panel">
            <PanelHeader title="Collector node" subtitle="NetScope runtime" icon={Server} />
            <div className="system-list">
              <InfoRow icon={Server} label="Hostname" value={snapshot.system.hostname || "—"} />
              <InfoRow icon={Wifi} label="Interface" value={snapshot.system.interface || "—"} />
              <InfoRow icon={Network} label="Local IP" value={snapshot.system.localIp || "—"} />
              <InfoRow icon={Database} label="Telemetry" value="In-memory · 120 samples" />
              <InfoRow icon={Settings2} label="Refresh" value="Every 3 seconds" />
            </div>
          </article>
        </section>
      </main>
    </div>
  );
}

type IconType = typeof Activity;
type ChartPoint = TrafficPoint & { label: string };

function MetricCard({
  icon: Icon,
  tone,
  label,
  value,
  detail
}: {
  icon: IconType;
  tone: string;
  label: string;
  value: string;
  detail: string;
}) {
  return (
    <article className="metric-card">
      <div className={`metric-icon ${tone}`}><Icon size={18} /></div>
      <div className="metric-copy">
        <span>{label}</span>
        <strong>{value}</strong>
        <small>{detail}</small>
      </div>
    </article>
  );
}

function PanelHeader({
  title,
  subtitle,
  icon: Icon,
  children
}: {
  title: string;
  subtitle: string;
  icon: IconType;
  children?: ReactNode;
}) {
  return (
    <div className="panel-header">
      <div className="panel-heading">
        <span className="panel-heading-icon"><Icon size={17} /></span>
        <div>
          <h2>{title}</h2>
          <p>{subtitle}</p>
        </div>
      </div>
      {children}
    </div>
  );
}

function HealthBar({ label, value, tone }: { label: string; value: number; tone: string }) {
  const normalized = Math.max(0, Math.min(100, value));
  return (
    <div className="health-bar-row">
      <div><span>{label}</span><strong>{Math.round(normalized)}%</strong></div>
      <div className="health-track">
        <span className={tone} style={{ width: `${normalized}%` }} />
      </div>
    </div>
  );
}

function TrafficChart({ data }: { data: ChartPoint[] }) {
  const width = 900;
  const height = 280;
  const padding = { top: 18, right: 22, bottom: 34, left: 44 };
  const plotWidth = width - padding.left - padding.right;
  const plotHeight = height - padding.top - padding.bottom;
  const maxValue = Math.max(1, ...data.map((point) => Math.max(point.download, point.upload)));
  const yMax = Math.ceil(maxValue * 1.18);

  const x = (index: number) =>
    padding.left + (data.length <= 1 ? 0 : (index / (data.length - 1)) * plotWidth);
  const y = (value: number) => padding.top + plotHeight - (value / yMax) * plotHeight;
  const line = (key: "download" | "upload") =>
    data.map((point, index) => `${x(index)},${y(point[key])}`).join(" ");
  const area = (key: "download" | "upload") => {
    if (!data.length) return "";
    return `${padding.left},${padding.top + plotHeight} ${line(key)} ${padding.left + plotWidth},${padding.top + plotHeight}`;
  };

  const grid = [0, 0.25, 0.5, 0.75, 1].map((ratio) => ({
    y: padding.top + plotHeight - ratio * plotHeight,
    label: Math.round(ratio * yMax)
  }));
  const ticks = data.filter((_, index) => index % Math.max(1, Math.floor(data.length / 5)) === 0);
  const last = data[data.length - 1];

  return (
    <svg className="traffic-svg" viewBox={`0 0 ${width} ${height}`} role="img" aria-label="Traffic chart">
      <defs>
        <linearGradient id="downloadFill" x1="0" x2="0" y1="0" y2="1">
          <stop offset="0%" stopColor="#38d9e6" stopOpacity="0.22" />
          <stop offset="100%" stopColor="#38d9e6" stopOpacity="0.02" />
        </linearGradient>
        <linearGradient id="uploadFill" x1="0" x2="0" y1="0" y2="1">
          <stop offset="0%" stopColor="#a78bfa" stopOpacity="0.18" />
          <stop offset="100%" stopColor="#a78bfa" stopOpacity="0.01" />
        </linearGradient>
      </defs>

      {grid.map((item) => (
        <g key={item.label}>
          <line x1={padding.left} x2={width - padding.right} y1={item.y} y2={item.y} />
          <text x={padding.left - 9} y={item.y + 4} textAnchor="end">{item.label}</text>
        </g>
      ))}

      <polygon className="area download" points={area("download")} />
      <polygon className="area upload" points={area("upload")} />
      <polyline className="line download" points={line("download")} />
      <polyline className="line upload" points={line("upload")} />

      {ticks.map((point, index) => (
        <text
          key={`${point.at}-${index}`}
          x={x(data.indexOf(point))}
          y={height - 10}
          textAnchor="middle"
        >
          {point.label}
        </text>
      ))}

      {last && (
        <g className="chart-current">
          <circle cx={x(data.length - 1)} cy={y(last.download)} r="4" />
          <circle cx={x(data.length - 1)} cy={y(last.upload)} r="4" />
        </g>
      )}
    </svg>
  );
}

function DeviceRow({ device }: { device: Device }) {
  const Icon = device.type === "router" ? Router : device.type === "server" ? Server : HardDrive;
  return (
    <tr>
      <td>
        <span className="device-status">
          <span className={`status-dot ${device.online ? "online" : "offline"}`} />
          {device.online ? "Active" : "Inactive"}
        </span>
      </td>
      <td>
        <div className="device-name">
          <span className="device-icon"><Icon size={16} /></span>
          <div><strong>{device.name}</strong><small>{device.type}</small></div>
        </div>
      </td>
      <td className="mono">{device.ip || "—"}</td>
      <td className="mono muted">{device.mac || "Unknown"}</td>
      <td><span className="interface-tag">{device.interface || "—"}</span></td>
      <td className="muted">{formatLastSeen(device.lastSeen)}</td>
    </tr>
  );
}

function InfoCell({ label, value, icon: Icon }: { label: string; value: string; icon: IconType }) {
  return (
    <div className="info-cell">
      <Icon size={15} />
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

function InfoRow({ label, value, icon: Icon }: { label: string; value: string; icon: IconType }) {
  return (
    <div className="info-row">
      <span className="info-row-label"><Icon size={15} />{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

function formatRate(value: number) {
  if (value >= 1000) return `${(value / 1000).toFixed(2)} Gbps`;
  return `${value.toFixed(value >= 100 ? 0 : 2)} Mbps`;
}

function formatBytes(value: number) {
  const units = ["B", "KB", "MB", "GB", "TB"];
  let current = value;
  let unit = 0;
  while (current >= 1000 && unit < units.length - 1) {
    current /= 1000;
    unit++;
  }
  return `${current.toFixed(unit > 2 ? 1 : 0)} ${units[unit]} total`;
}

function formatTime(value: string) {
  return new Date(value).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit"
  });
}

function formatLastSeen(value: string) {
  const seconds = Math.max(0, Math.round((Date.now() - new Date(value).getTime()) / 1000));
  if (seconds < 10) return "Just now";
  if (seconds < 60) return `${seconds}s ago`;
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  return `${Math.floor(minutes / 60)}h ago`;
}

function latencyQuality(latency: number, online: boolean) {
  if (!online) return "No connection";
  if (latency < 20) return "Excellent";
  if (latency < 50) return "Good";
  if (latency < 100) return "Moderate";
  return "High latency";
}

function healthScore(snapshot: Snapshot) {
  if (!snapshot.traffic.internetUp) return 38;
  const latencyPenalty = Math.min(35, snapshot.traffic.latencyMs / 3);
  const devices = snapshot.devices.length;
  const availability = devices
    ? snapshot.devices.filter((device) => device.online).length / devices
    : 1;
  return Math.max(0, Math.round(100 - latencyPenalty - (1 - availability) * 20));
}

function healthLabel(snapshot: Snapshot) {
  const score = healthScore(snapshot);
  if (score >= 90) return "Excellent";
  if (score >= 75) return "Healthy";
  if (score >= 55) return "Degraded";
  return "Attention required";
}

export default App;

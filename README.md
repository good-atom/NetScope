# NetScope
<img width="3420" height="1496" alt="image" src="https://github.com/user-attachments/assets/a60bc1b7-ccc7-42c0-b10e-2ddf10650018" />

NetScope is a local-first dashboard for current interface traffic, internet
latency, gateway health, routers, and devices visible in the host neighbor
table.

## Stack

- Backend: Go standard library
- Frontend: TypeScript, React, Vite, Lucide, custom SVG charts
- Deployment: one Docker container or a native Go binary with a static frontend

Taiga UI is an Angular library and cannot be used safely inside React. The
frontend therefore uses a Taiga-inspired compact control system implemented for
React: restrained panels, segmented filters, dense tables, and explicit states.

## What is measured

- Download/upload throughput from the host network interface byte counters
- Internet reachability and TCP connection latency
- Default gateway and gateway latency
- Devices already visible in the OS ARP/neighbor table
- Active/inactive state with configurable retention

NetScope does not perform an internet bandwidth benchmark. The speed values are
the current traffic passing through the monitored host interface. For
whole-network traffic, deploy NetScope on the router, gateway, or a mirrored
switch port.

## Local development

Requirements:

- Go 1.23+
- Node.js 20+
- npm 10+

```bash
cd frontend
npm install
npm run dev
```

In another terminal:

```bash
go run ./cmd/netscope
```

Vite opens on `http://localhost:5173` and proxies `/api` to the Go service on
port `8080`.

## Build and run on the LAN

```bash
cd frontend
npm install
npm run build
cd ..
go build -o bin/netscope ./cmd/netscope
NETSCOPE_WEB_DIR=./frontend/dist ./bin/netscope
```

Or run the LAN mode directly during development:

```bash
make lan
```

If port `8080` is already busy, choose another port:

```bash
make lan PORT=8081
```

On startup NetScope prints exact addresses:

```text
Open locally: http://127.0.0.1:8080
Open from LAN (recommended, en0): http://192.168.1.50:8080
Open from LAN (extra interface, utun4): http://10.8.0.2:8080
```

Open the `Open from LAN (recommended, ...)` address from any phone, laptop, or
tablet connected to the same Wi-Fi/Ethernet network:

```text
http://SERVER_LAN_IP:8080
```

The `192.168.x.x` address is assigned by your router to the machine running
NetScope. If `.140` is already used by another device, do not hardcode it: run
NetScope and use the `Open from LAN` address printed in the terminal. The server
listens on all interfaces by default. Allow inbound TCP `8080` or your selected
port only from trusted local subnets. On macOS, approve incoming network
connections if the firewall prompts you.

## Docker on a Linux gateway

Host networking is required so the container can read the host network
neighbors and interface counters:

```bash
docker compose up --build -d
```

Open `http://GATEWAY_IP:8080`.

Docker Desktop on macOS runs containers inside a VM, so host networking does not
represent the physical Mac LAN accurately. On macOS, run the native binary for
correct interface and ARP data.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `NETSCOPE_ADDR` | `:8080` | HTTP listen address. Use `0.0.0.0:8080` for explicit LAN mode or `127.0.0.1:8080` for local-only mode. |
| `NETSCOPE_WEB_DIR` | `./frontend/dist` | Static frontend directory |
| `NETSCOPE_INTERVAL` | `3s` | Collection interval |
| `NETSCOPE_OFFLINE_AFTER` | `90s` | Delay before a missing device turns red |
| `NETSCOPE_RETENTION` | `10m` | Time to retain inactive devices |
| `NETSCOPE_CORS_ORIGINS` | empty | Optional comma-separated allowlist for cross-origin browser access. Wildcard CORS is intentionally disabled. |

## API

```text
GET /healthz
GET /api/v1/snapshot
```

The snapshot includes system metadata, current throughput, chart history,
devices, router health, and collector state.

## Security boundary

NetScope is intentionally passive. It reads local interface counters and the
host ARP/neighbor table. Use it only on networks you own or administer.

The API is intended for same-origin use through the bundled frontend. Cross-
origin browser access is disabled by default because snapshots can reveal local
device names, MAC addresses, IP addresses, gateway state, and traffic metadata.

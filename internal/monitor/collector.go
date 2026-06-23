package monitor

import (
	"context"
	"fmt"
	"hash/fnv"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Interval      time.Duration
	OfflineAfter  time.Duration
	Retention     time.Duration
	HistoryPoints int
}

type byteCounters struct {
	rx uint64
	tx uint64
}

type Collector struct {
	cfg Config

	mu         sync.RWMutex
	snapshot   Snapshot
	devices    map[string]Device
	previous   byteCounters
	previousAt time.Time
	generation uint64
}

func NewCollector(cfg Config) *Collector {
	if cfg.Interval <= 0 {
		cfg.Interval = 3 * time.Second
	}
	if cfg.OfflineAfter <= 0 {
		cfg.OfflineAfter = 90 * time.Second
	}
	if cfg.Retention <= 0 {
		cfg.Retention = 10 * time.Minute
	}
	if cfg.HistoryPoints <= 0 {
		cfg.HistoryPoints = 120
	}

	hostname, _ := os.Hostname()
	return &Collector{
		cfg:     cfg,
		devices: make(map[string]Device),
		snapshot: Snapshot{
			Timestamp: time.Now(),
			System:    SystemInfo{Hostname: hostname},
			History:   make([]TrafficPoint, 0, cfg.HistoryPoints),
			Devices:   []Device{},
			Collection: CollectionInfo{
				Mode:    "initializing",
				Message: "Waiting for the first network sample",
			},
		},
	}
}

func (c *Collector) Run(ctx context.Context) {
	c.collect(ctx)
	ticker := time.NewTicker(c.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.collect(ctx)
		}
	}
}

func (c *Collector) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return cloneSnapshot(c.snapshot)
}

func (c *Collector) collect(ctx context.Context) {
	now := time.Now()
	system := discoverSystem()
	counters, counterErr := readCounters(system.Interface)
	neighbors := discoverNeighbors(system.Interface)

	traffic := c.calculateTraffic(now, counters)
	internetLatency, internetUp := tcpLatency(ctx, "1.1.1.1:443", 1200*time.Millisecond)
	traffic.LatencyMs = internetLatency
	traffic.InternetUp = internetUp

	routerLatency, routerUp := gatewayLatency(ctx, system.GatewayIP)
	router := Router{
		Name:      "Network gateway",
		IP:        system.GatewayIP,
		Online:    routerUp || system.GatewayIP != "",
		LatencyMs: routerLatency,
	}

	seen := make(map[string]bool, len(neighbors)+2)
	for _, neighbor := range neighbors {
		device := Device{
			ID:        stableID(neighbor.MAC, neighbor.IP),
			Name:      deviceName(neighbor),
			IP:        neighbor.IP,
			MAC:       neighbor.MAC,
			Interface: neighbor.Interface,
			Type:      "device",
			Online:    neighbor.Online,
			LastSeen:  now,
		}
		if neighbor.IP == system.GatewayIP {
			device.Name = "Main router"
			device.Type = "router"
			router.MAC = neighbor.MAC
			router.Online = neighbor.Online || routerUp
		}
		key := deviceKey(device)
		seen[key] = true
		c.devices[key] = device
	}

	if system.LocalIP != "" {
		local := Device{
			ID:        stableID("", system.LocalIP),
			Name:      system.Hostname,
			IP:        system.LocalIP,
			Interface: system.Interface,
			Type:      "server",
			Online:    true,
			LastSeen:  now,
		}
		key := deviceKey(local)
		seen[key] = true
		c.devices[key] = local
	}

	for key, device := range c.devices {
		if !seen[key] && now.Sub(device.LastSeen) >= c.cfg.OfflineAfter {
			device.Online = false
			c.devices[key] = device
		}
		if !device.Online && now.Sub(device.LastSeen) >= c.cfg.Retention {
			delete(c.devices, key)
		}
	}

	devices := make([]Device, 0, len(c.devices))
	for _, device := range c.devices {
		devices = append(devices, device)
	}
	sort.Slice(devices, func(i, j int) bool {
		if devices[i].Online != devices[j].Online {
			return devices[i].Online
		}
		if devices[i].Type != devices[j].Type {
			return devices[i].Type < devices[j].Type
		}
		return devices[i].IP < devices[j].IP
	})

	mode := "live"
	message := ""
	if counterErr != nil {
		mode = "limited"
		message = counterErr.Error()
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.generation++
	history := append(c.snapshot.History, TrafficPoint{
		At:       now,
		Download: traffic.DownloadMbps,
		Upload:   traffic.UploadMbps,
	})
	if len(history) > c.cfg.HistoryPoints {
		history = history[len(history)-c.cfg.HistoryPoints:]
	}
	c.snapshot = Snapshot{
		Timestamp: now,
		System:    system,
		Traffic:   traffic,
		History:   history,
		Devices:   devices,
		Router:    router,
		Collection: CollectionInfo{
			Mode:       mode,
			Message:    message,
			Generation: c.generation,
		},
	}
}

func (c *Collector) calculateTraffic(now time.Time, counters byteCounters) Traffic {
	traffic := Traffic{
		TotalRxBytes: counters.rx,
		TotalTxBytes: counters.tx,
	}
	if c.previousAt.IsZero() || counters.rx < c.previous.rx || counters.tx < c.previous.tx {
		c.previous = counters
		c.previousAt = now
		return traffic
	}

	elapsed := now.Sub(c.previousAt).Seconds()
	if elapsed > 0 {
		traffic.DownloadMbps = float64(counters.rx-c.previous.rx) * 8 / elapsed / 1_000_000
		traffic.UploadMbps = float64(counters.tx-c.previous.tx) * 8 / elapsed / 1_000_000
	}
	c.previous = counters
	c.previousAt = now
	return traffic
}

func stableID(mac, ip string) string {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(strings.ToLower(mac + "|" + ip)))
	return fmt.Sprintf("%x", hash.Sum64())
}

func deviceKey(device Device) string {
	if device.MAC != "" {
		return strings.ToLower(device.MAC)
	}
	return device.IP
}

func deviceName(neighbor neighbor) string {
	if neighbor.Hostname != "" && neighbor.Hostname != "?" {
		return strings.TrimSuffix(neighbor.Hostname, ".")
	}
	if neighbor.IP != "" {
		return "Device " + neighbor.IP
	}
	return "Unknown device"
}

func cloneSnapshot(source Snapshot) Snapshot {
	source.History = append([]TrafficPoint(nil), source.History...)
	source.Devices = append([]Device(nil), source.Devices...)
	return source
}

func firstIPv4(iface *net.Interface) string {
	addresses, err := iface.Addrs()
	if err != nil {
		return ""
	}
	for _, address := range addresses {
		ip, _, err := net.ParseCIDR(address.String())
		if err == nil && ip.To4() != nil && !ip.IsLoopback() {
			return ip.String()
		}
	}
	return ""
}

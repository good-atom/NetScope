package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"netscope/internal/monitor"
	"netscope/internal/server"
)

func main() {
	cfg := server.Config{
		Address:            env("NETSCOPE_ADDR", ":8080"),
		WebDir:             env("NETSCOPE_WEB_DIR", "./frontend/dist"),
		CORSAllowedOrigins: csvEnv("NETSCOPE_CORS_ORIGINS"),
	}

	collector := monitor.NewCollector(monitor.Config{
		Interval:      durationEnv("NETSCOPE_INTERVAL", 3*time.Second),
		OfflineAfter:  durationEnv("NETSCOPE_OFFLINE_AFTER", 90*time.Second),
		Retention:     durationEnv("NETSCOPE_RETENTION", 10*time.Minute),
		HistoryPoints: 120,
	})

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go collector.Run(ctx)

	httpServer := &http.Server{
		Addr:              cfg.Address,
		Handler:           server.New(cfg, collector),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logListenAddresses(cfg.Address)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown failed: %v", err)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		log.Printf("invalid %s=%q, using %s", key, value, fallback)
		return fallback
	}
	return parsed
}

func csvEnv(key string) []string {
	value := os.Getenv(key)
	if value == "" {
		return nil
	}
	var result []string
	for _, part := range strings.Split(value, ",") {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" || trimmed == "*" {
			continue
		}
		result = append(result, trimmed)
	}
	return result
}

func logListenAddresses(address string) {
	host, port := splitListenAddress(address)
	if port == "" {
		log.Printf("NetScope listening on %s", address)
		return
	}

	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		log.Printf("NetScope listening on all interfaces at port %s", port)
		log.Printf("Open locally: http://127.0.0.1:%s", port)
		for _, address := range lanAddresses(port, monitor.DiscoverSystem()) {
			if address.Recommended {
				log.Printf("Open from LAN (recommended, %s): %s", address.Interface, address.URL)
				continue
			}
			log.Printf("Open from LAN (extra interface, %s): %s", address.Interface, address.URL)
		}
		return
	}

	log.Printf("NetScope listening on http://%s", net.JoinHostPort(host, port))
	if host == "127.0.0.1" || strings.EqualFold(host, "localhost") || host == "::1" {
		log.Printf("LAN access is disabled because NETSCOPE_ADDR is bound to %s", host)
	}
}

func splitListenAddress(address string) (string, string) {
	if strings.HasPrefix(address, ":") {
		return "", strings.TrimPrefix(address, ":")
	}
	host, port, err := net.SplitHostPort(address)
	if err == nil {
		return strings.Trim(host, "[]"), port
	}
	return "", ""
}

type lanAddress struct {
	URL         string
	Interface   string
	Recommended bool
}

func lanAddresses(port string, system monitor.SystemInfo) []lanAddress {
	var addresses []lanAddress
	seen := make(map[string]bool)
	interfaces, err := net.Interfaces()
	if err != nil {
		log.Printf("cannot list LAN interfaces: %v", err)
		return addresses
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		interfaceAddresses, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, address := range interfaceAddresses {
			ipNet, ok := address.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			url := "http://" + net.JoinHostPort(ip.String(), port)
			if seen[url] {
				continue
			}
			seen[url] = true
			addresses = append(addresses, lanAddress{
				URL:         url,
				Interface:   iface.Name,
				Recommended: ip.String() == system.LocalIP && iface.Name == system.Interface,
			})
		}
	}

	sort.Slice(addresses, func(i, j int) bool {
		if addresses[i].Recommended != addresses[j].Recommended {
			return addresses[i].Recommended
		}
		if addresses[i].Interface != addresses[j].Interface {
			return addresses[i].Interface < addresses[j].Interface
		}
		return addresses[i].URL < addresses[j].URL
	})
	return addresses
}

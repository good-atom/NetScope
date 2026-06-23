package monitor

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type neighbor struct {
	Hostname  string
	IP        string
	MAC       string
	Interface string
	Online    bool
}

var (
	arpPattern     = regexp.MustCompile(`^(\S+)\s+\(([^)]+)\)\s+at\s+([0-9a-fA-F:]+|\(incomplete\)).*\son\s+(\S+)`)
	ipNeighPattern = regexp.MustCompile(`^(\S+)\s+dev\s+(\S+)(?:\s+lladdr\s+([0-9a-fA-F:]+))?.*\s(INCOMPLETE|FAILED|STALE|DELAY|PROBE|REACHABLE|PERMANENT|NOARP)$`)
)

func DiscoverSystem() SystemInfo {
	return discoverSystem()
}

func discoverSystem() SystemInfo {
	hostname, _ := os.Hostname()
	ifaceName, gateway := defaultRoute()

	var selected *net.Interface
	if ifaceName != "" {
		selected, _ = net.InterfaceByName(ifaceName)
	}
	if selected == nil {
		interfaces, _ := net.Interfaces()
		for i := range interfaces {
			if interfaces[i].Flags&net.FlagUp == 0 || interfaces[i].Flags&net.FlagLoopback != 0 {
				continue
			}
			if firstIPv4(&interfaces[i]) != "" {
				selected = &interfaces[i]
				break
			}
		}
	}

	system := SystemInfo{Hostname: hostname, GatewayIP: gateway}
	if selected != nil {
		system.Interface = selected.Name
		system.LocalIP = firstIPv4(selected)
	}
	return system
}

func defaultRoute() (string, string) {
	if runtime.GOOS == "linux" {
		output, err := exec.Command("ip", "route", "show", "default").Output()
		if err == nil {
			fields := strings.Fields(string(output))
			var gateway, iface string
			for i, field := range fields {
				if field == "via" && i+1 < len(fields) {
					gateway = fields[i+1]
				}
				if field == "dev" && i+1 < len(fields) {
					iface = fields[i+1]
				}
			}
			if iface != "" {
				return iface, gateway
			}
		}
		return linuxRouteFromProc()
	}

	output, err := exec.Command("route", "-n", "get", "default").Output()
	if err != nil {
		return "", ""
	}
	var gateway, iface string
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "gateway:") {
			gateway = strings.TrimSpace(strings.TrimPrefix(line, "gateway:"))
		}
		if strings.HasPrefix(line, "interface:") {
			iface = strings.TrimSpace(strings.TrimPrefix(line, "interface:"))
		}
	}
	return iface, gateway
}

func linuxRouteFromProc() (string, string) {
	file, err := os.Open("/proc/net/route")
	if err != nil {
		return "", ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	_ = scanner.Scan()
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 || fields[1] != "00000000" {
			continue
		}
		raw, err := strconv.ParseUint(fields[2], 16, 32)
		if err != nil {
			continue
		}
		buffer := make([]byte, 4)
		binary.LittleEndian.PutUint32(buffer, uint32(raw))
		return fields[0], net.IP(buffer).String()
	}
	return "", ""
}

func readCounters(iface string) (byteCounters, error) {
	if iface == "" {
		return byteCounters{}, errors.New("network interface was not detected")
	}
	if runtime.GOOS == "linux" {
		rx, err := readUint(filepath.Join("/sys/class/net", iface, "statistics/rx_bytes"))
		if err != nil {
			return byteCounters{}, err
		}
		tx, err := readUint(filepath.Join("/sys/class/net", iface, "statistics/tx_bytes"))
		if err != nil {
			return byteCounters{}, err
		}
		return byteCounters{rx: rx, tx: tx}, nil
	}

	output, err := exec.Command("netstat", "-bI", iface).Output()
	if err != nil {
		return byteCounters{}, fmt.Errorf("read interface counters: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) < 2 {
		return byteCounters{}, errors.New("netstat returned no interface counters")
	}
	header := strings.Fields(lines[0])
	var ibytesIndex, obytesIndex int = -1, -1
	for index, field := range header {
		switch field {
		case "Ibytes":
			ibytesIndex = index
		case "Obytes":
			obytesIndex = index
		}
	}
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) <= ibytesIndex || len(fields) <= obytesIndex || fields[0] != iface {
			continue
		}
		rx, rxErr := strconv.ParseUint(fields[ibytesIndex], 10, 64)
		tx, txErr := strconv.ParseUint(fields[obytesIndex], 10, 64)
		if rxErr == nil && txErr == nil {
			return byteCounters{rx: rx, tx: tx}, nil
		}
	}
	return byteCounters{}, errors.New("unable to parse netstat counters")
}

func readUint(path string) (uint64, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", path, err)
	}
	value, err := strconv.ParseUint(strings.TrimSpace(string(content)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", path, err)
	}
	return value, nil
}

func discoverNeighbors(iface string) []neighbor {
	if runtime.GOOS == "linux" {
		output, err := exec.Command("ip", "neigh", "show").Output()
		if err == nil {
			return parseIPNeighbors(string(output), iface)
		}
	}
	output, err := exec.Command("arp", "-an").Output()
	if err != nil {
		return nil
	}
	return parseARP(string(output), iface)
}

func parseIPNeighbors(output, selectedInterface string) []neighbor {
	var result []neighbor
	for _, line := range strings.Split(output, "\n") {
		match := ipNeighPattern.FindStringSubmatch(strings.TrimSpace(line))
		if len(match) != 5 || (selectedInterface != "" && match[2] != selectedInterface) {
			continue
		}
		result = append(result, neighbor{
			IP:        match[1],
			MAC:       strings.ToLower(match[3]),
			Interface: match[2],
			Online:    match[4] != "FAILED" && match[4] != "INCOMPLETE",
		})
	}
	return result
}

func parseARP(output, selectedInterface string) []neighbor {
	var result []neighbor
	for _, line := range strings.Split(output, "\n") {
		match := arpPattern.FindStringSubmatch(strings.TrimSpace(line))
		if len(match) != 5 || (selectedInterface != "" && match[4] != selectedInterface) {
			continue
		}
		result = append(result, neighbor{
			Hostname:  match[1],
			IP:        match[2],
			MAC:       strings.ToLower(match[3]),
			Interface: match[4],
			Online:    match[3] != "(incomplete)",
		})
	}
	return result
}

func tcpLatency(ctx context.Context, address string, timeout time.Duration) (float64, bool) {
	start := time.Now()
	dialer := net.Dialer{Timeout: timeout}
	connection, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return 0, false
	}
	_ = connection.Close()
	return float64(time.Since(start).Microseconds()) / 1000, true
}

func gatewayLatency(ctx context.Context, gateway string) (float64, bool) {
	if gateway == "" {
		return 0, false
	}
	args := []string{"-c", "1", "-W", "1000", gateway}
	if runtime.GOOS == "darwin" {
		args = []string{"-c", "1", "-W", "1000", gateway}
	}
	start := time.Now()
	command := exec.CommandContext(ctx, "ping", args...)
	if err := command.Run(); err != nil {
		return 0, false
	}
	return float64(time.Since(start).Microseconds()) / 1000, true
}

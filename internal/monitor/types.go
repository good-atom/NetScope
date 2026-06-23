package monitor

import "time"

type Snapshot struct {
	Timestamp  time.Time      `json:"timestamp"`
	System     SystemInfo     `json:"system"`
	Traffic    Traffic        `json:"traffic"`
	History    []TrafficPoint `json:"history"`
	Devices    []Device       `json:"devices"`
	Router     Router         `json:"router"`
	Collection CollectionInfo `json:"collection"`
}

type SystemInfo struct {
	Hostname  string `json:"hostname"`
	Interface string `json:"interface"`
	LocalIP   string `json:"localIp"`
	GatewayIP string `json:"gatewayIp"`
}

type Traffic struct {
	DownloadMbps float64 `json:"downloadMbps"`
	UploadMbps   float64 `json:"uploadMbps"`
	TotalRxBytes uint64  `json:"totalRxBytes"`
	TotalTxBytes uint64  `json:"totalTxBytes"`
	LatencyMs    float64 `json:"latencyMs"`
	InternetUp   bool    `json:"internetUp"`
}

type TrafficPoint struct {
	At       time.Time `json:"at"`
	Download float64   `json:"download"`
	Upload   float64   `json:"upload"`
}

type Device struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	IP        string    `json:"ip"`
	MAC       string    `json:"mac"`
	Interface string    `json:"interface"`
	Type      string    `json:"type"`
	Online    bool      `json:"online"`
	LastSeen  time.Time `json:"lastSeen"`
}

type Router struct {
	Name      string  `json:"name"`
	IP        string  `json:"ip"`
	MAC       string  `json:"mac"`
	Online    bool    `json:"online"`
	LatencyMs float64 `json:"latencyMs"`
}

type CollectionInfo struct {
	Mode       string `json:"mode"`
	Message    string `json:"message,omitempty"`
	Generation uint64 `json:"generation"`
}

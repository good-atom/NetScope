package server

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"netscope/internal/monitor"
)

type Config struct {
	Address string
	WebDir  string
}

type snapshotProvider interface {
	Snapshot() monitor.Snapshot
}

func New(cfg Config, provider snapshotProvider) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(writer http.ResponseWriter, _ *http.Request) {
		writeJSON(writer, http.StatusOK, map[string]any{
			"status": "ok",
			"time":   time.Now(),
		})
	})
	mux.HandleFunc("GET /api/v1/snapshot", func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Cache-Control", "no-store")
		writeJSON(writer, http.StatusOK, provider.Snapshot())
	})

	if info, err := os.Stat(cfg.WebDir); err == nil && info.IsDir() {
		staticFS := http.FileServer(http.Dir(cfg.WebDir))
		mux.HandleFunc("/", func(writer http.ResponseWriter, request *http.Request) {
			path := filepath.Join(cfg.WebDir, filepath.Clean(request.URL.Path))
			if request.URL.Path != "/" {
				if info, err := os.Stat(path); err == nil && !info.IsDir() {
					staticFS.ServeHTTP(writer, request)
					return
				}
			}
			http.ServeFile(writer, request, filepath.Join(cfg.WebDir, "index.html"))
		})
	} else {
		mux.HandleFunc("/", func(writer http.ResponseWriter, _ *http.Request) {
			writeJSON(writer, http.StatusServiceUnavailable, map[string]string{
				"error": "frontend build not found",
				"hint":  "run the frontend build or set NETSCOPE_WEB_DIR",
			})
		})
	}

	return withMiddleware(mux)
}

func withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		start := time.Now()
		writer.Header().Set("X-Content-Type-Options", "nosniff")
		writer.Header().Set("X-Frame-Options", "DENY")
		writer.Header().Set("Referrer-Policy", "no-referrer")
		writer.Header().Set("Access-Control-Allow-Origin", "*")
		writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		writer.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		if request.Method == http.MethodOptions {
			writer.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(writer, request)
		if !strings.HasPrefix(request.URL.Path, "/assets/") {
			log.Printf("%s %s %s", request.Method, request.URL.Path, time.Since(start).Round(time.Millisecond))
		}
	})
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		log.Printf("encode response: %v", err)
	}
}

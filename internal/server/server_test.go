package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"netscope/internal/monitor"
)

type fakeProvider struct{}

func (fakeProvider) Snapshot() monitor.Snapshot {
	return monitor.Snapshot{Timestamp: time.Unix(123, 0)}
}

func TestSnapshotEndpoint(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/snapshot", nil)
	recorder := httptest.NewRecorder()

	New(Config{WebDir: t.TempDir()}, fakeProvider{}).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
		t.Fatalf("unexpected content type %q", contentType)
	}
}

func TestCORSDisabledByDefault(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/snapshot", nil)
	request.Header.Set("Origin", "https://example.com")
	recorder := httptest.NewRecorder()

	New(Config{WebDir: t.TempDir()}, fakeProvider{}).ServeHTTP(recorder, request)

	if origin := recorder.Header().Get("Access-Control-Allow-Origin"); origin != "" {
		t.Fatalf("unexpected CORS origin %q", origin)
	}
}

func TestCORSAllowlist(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/snapshot", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	recorder := httptest.NewRecorder()

	New(Config{
		WebDir:             t.TempDir(),
		CORSAllowedOrigins: []string{"http://localhost:5173"},
	}, fakeProvider{}).ServeHTTP(recorder, request)

	if origin := recorder.Header().Get("Access-Control-Allow-Origin"); origin != "http://localhost:5173" {
		t.Fatalf("unexpected CORS origin %q", origin)
	}
}

func TestStaticPathTraversalFallsBackToIndex(t *testing.T) {
	root := t.TempDir()
	webDir := filepath.Join(root, "web")
	if err := os.Mkdir(webDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "outside.txt"), []byte("classified-network-data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("index"), 0o644); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodGet, "/../outside.txt", nil)
	recorder := httptest.NewRecorder()

	New(Config{WebDir: webDir}, fakeProvider{}).ServeHTTP(recorder, request)

	if body := recorder.Body.String(); strings.Contains(body, "classified-network-data") {
		t.Fatalf("path traversal leaked outside web root: %q", body)
	}
}

func TestStaticAssetServedFromWebRoot(t *testing.T) {
	webDir := t.TempDir()
	assetsDir := filepath.Join(webDir, "assets")
	if err := os.Mkdir(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsDir, "app.js"), []byte("console.log('ok')"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(webDir, "index.html"), []byte("index"), 0o644); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
	recorder := httptest.NewRecorder()

	New(Config{WebDir: webDir}, fakeProvider{}).ServeHTTP(recorder, request)

	if body := recorder.Body.String(); body != "console.log('ok')" {
		t.Fatalf("expected asset body, got %q", body)
	}
}

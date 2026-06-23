package server

import (
	"net/http"
	"net/http/httptest"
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

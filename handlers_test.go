package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newHandlers(deviceIDs []string) *Handlers {
	return &Handlers{store: NewStore(deviceIDs)}
}

func TestHeartbeat_UnknownDevice(t *testing.T) {
	h := newHandlers([]string{"known"})
	body, _ := json.Marshal(HeartbeatRequest{SentAt: time.Now()})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.SetPathValue("device_id", "unknown")
	w := httptest.NewRecorder()

	h.heartbeat(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestHeartbeat_KnownDevice(t *testing.T) {
	h := newHandlers([]string{"device-1"})
	body, _ := json.Marshal(HeartbeatRequest{SentAt: time.Now()})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.SetPathValue("device_id", "device-1")
	w := httptest.NewRecorder()

	h.heartbeat(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}

func TestHeartbeat_MalformedBody(t *testing.T) {
	h := newHandlers([]string{"device-1"})
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`not json`))
	req.SetPathValue("device_id", "device-1")
	w := httptest.NewRecorder()

	h.heartbeat(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestPostStats_UnknownDevice(t *testing.T) {
	h := newHandlers([]string{"known"})
	body, _ := json.Marshal(UploadStatsRequest{SentAt: time.Now(), UploadTime: 1000})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.SetPathValue("device_id", "unknown")
	w := httptest.NewRecorder()

	h.postStats(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestPostStats_KnownDevice(t *testing.T) {
	h := newHandlers([]string{"device-1"})
	body, _ := json.Marshal(UploadStatsRequest{SentAt: time.Now(), UploadTime: 1000})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.SetPathValue("device_id", "device-1")
	w := httptest.NewRecorder()

	h.postStats(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}

func TestPostStats_MalformedBody(t *testing.T) {
	h := newHandlers([]string{"device-1"})
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`not json`))
	req.SetPathValue("device_id", "device-1")
	w := httptest.NewRecorder()

	h.postStats(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestGetStats_UnknownDevice(t *testing.T) {
	h := newHandlers([]string{"known"})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.SetPathValue("device_id", "unknown")
	w := httptest.NewRecorder()

	h.getStats(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestGetStats_KnownDevice(t *testing.T) {
	h := newHandlers([]string{"device-1"})
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	// 5 unique slots (0,2,3,4,5) over a 5-minute window → 100% uptime
	for _, offset := range []time.Duration{0, 2, 3, 4, 5} {
		body, _ := json.Marshal(HeartbeatRequest{SentAt: base.Add(offset * time.Minute)})
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		req.SetPathValue("device_id", "device-1")
		h.heartbeat(httptest.NewRecorder(), req)
	}

	// Send one upload stat of 2 minutes
	body, _ := json.Marshal(UploadStatsRequest{SentAt: base, UploadTime: int64(2 * time.Minute)})
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	req.SetPathValue("device_id", "device-1")
	h.postStats(httptest.NewRecorder(), req)

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	req.SetPathValue("device_id", "device-1")
	w := httptest.NewRecorder()
	h.getStats(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp DeviceStatsResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Uptime != 100.0 {
		t.Errorf("expected uptime 100.0, got %v", resp.Uptime)
	}
	if resp.AvgUploadTime != "2m0s" {
		t.Errorf("expected avg_upload_time 2m0s, got %v", resp.AvgUploadTime)
	}
}

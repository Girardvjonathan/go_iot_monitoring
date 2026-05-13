package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

const maxBodyBytes = 1 << 20 // 1 MB

type Handlers struct {
	store *Store
}

func (h *Handlers) heartbeat(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	deviceID := r.PathValue("device_id")
	var req HeartbeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Msg: err.Error()})
		return
	}
	if err := h.store.AddHeartbeat(deviceID, req.SentAt); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) postStats(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	deviceID := r.PathValue("device_id")
	var req UploadStatsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Msg: err.Error()})
		return
	}
	if err := h.store.AddUploadTime(deviceID, req.UploadTime); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) getStats(w http.ResponseWriter, r *http.Request) {
	deviceID := r.PathValue("device_id")
	heartbeats, uploadTimes, err := h.store.GetStats(deviceID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, DeviceStatsResponse{
		AvgUploadTime: calculateAvgUploadTime(uploadTimes),
		Uptime:        calculateUptime(heartbeats),
	})
}

func writeErr(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, ErrDeviceNotFound) {
		status = http.StatusNotFound
	}
	writeJSON(w, status, ErrorResponse{Msg: err.Error()})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, `{"msg":"internal error"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(data) //nolint:errcheck — response write errors are unactionable
}

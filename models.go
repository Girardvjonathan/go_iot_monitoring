package main

import "time"

type HeartbeatRequest struct {
	SentAt time.Time `json:"sent_at"`
}

type UploadStatsRequest struct {
	SentAt     time.Time `json:"sent_at"` // received per spec; not stored (only upload_time is needed)
	UploadTime int64     `json:"upload_time"`
}

type DeviceStatsResponse struct {
	AvgUploadTime string  `json:"avg_upload_time"`
	Uptime        float64 `json:"uptime"`
}

type ErrorResponse struct {
	Msg string `json:"msg"`
}

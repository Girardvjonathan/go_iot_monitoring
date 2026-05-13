# Go IoT Monitoring

A lightweight HTTP server that collects heartbeats and upload-time stats from IoT devices and exposes per-device metrics.

## How it works

Devices are pre-registered via a CSV file at startup. The server keeps an in-memory store (no database) and accepts three endpoints:

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/v1/devices/{device_id}/heartbeat` | Record a heartbeat timestamp |
| `POST` | `/api/v1/devices/{device_id}/stats` | Record an upload time sample (nanoseconds) |
| `GET`  | `/api/v1/devices/{device_id}/stats` | Get uptime % and average upload time |

**Uptime** is calculated as the percentage of 1-minute slots that received at least one heartbeat, over the observed window.  
**Average upload time** is the mean of all recorded `upload_time` values, formatted as a Go duration string (e.g. `1.5s`).

> All data is in-memory — it resets when the server restarts.


## Requirements

- Go 1.21+

## Build

```bash
go build -o fleet .
```

## Run

```bash
# Start the server (reads data/devices.csv on startup, listens on :6733)
go run .

# In a separate terminal, run the simulator (select the right one for your environment)
./device-simulator-mac-amd64 -port 6733

# or all in one
go run . & sleep 1 && ./device-simulator-mac-amd64 -port 6733
```

Results are written to `results.txt` and printed to the console by the simulator.

The server listens on port **6733**.

## Test

```bash
go test ./...
```

## Example requests

```bash
# Send a heartbeat
curl -X POST http://localhost:6733/api/v1/devices/60-6b-44-84-dc-64/heartbeat \
  -H "Content-Type: application/json" \
  -d '{"sent_at": "2026-05-13T12:00:00Z"}'

# Record upload stats
curl -X POST http://localhost:6733/api/v1/devices/60-6b-44-84-dc-64/stats \
  -H "Content-Type: application/json" \
  -d '{"sent_at": "2026-05-13T12:00:00Z", "upload_time": 1500000000}'

# Query device stats
curl http://localhost:6733/api/v1/devices/60-6b-44-84-dc-64/stats
# {"avg_upload_time":"1.5s","uptime":100}
```

## Simulate devices

A pre-built simulator binary is included for local testing:

```bash
./device-simulator-mac-amd64
```

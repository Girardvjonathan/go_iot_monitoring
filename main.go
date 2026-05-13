package main

import (
	"encoding/csv"
	"flag"
	"log"
	"net/http"
	"os"
)

const port = ":6733"

func main() {
	devicesPath := flag.String("devices", "data/devices.csv", "path to devices CSV file")
	flag.Parse()

	ids, err := loadDeviceIDs(*devicesPath)
	if err != nil {
		log.Fatalf("failed to load devices: %v", err)
	}

	store := NewStore(ids)
	h := &Handlers{store: store}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/devices/{device_id}/heartbeat", h.heartbeat)
	mux.HandleFunc("POST /api/v1/devices/{device_id}/stats", h.postStats)
	mux.HandleFunc("GET /api/v1/devices/{device_id}/stats", h.getStats)

	log.Printf("listening on %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatal(err)
	}
}

func loadDeviceIDs(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(records)-1)
	for _, row := range records[1:] { // skip header
		if len(row) > 0 && row[0] != "" {
			ids = append(ids, row[0])
		}
	}
	return ids, nil
}

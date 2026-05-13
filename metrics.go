package main

import (
	"math"
	"time"
)

func calculateUptime(heartbeats []time.Time) float64 {
	if len(heartbeats) <= 1 {
		return 0
	}

	// Single pass: deduplicate by minute slot and track first/last simultaneously.
	seen := make(map[time.Time]struct{})
	first := heartbeats[0].Truncate(time.Minute)
	last := first
	for _, h := range heartbeats {
		slot := h.Truncate(time.Minute)
		seen[slot] = struct{}{}
		if slot.Before(first) {
			first = slot
		}
		if slot.After(last) {
			last = slot
		}
	}

	windowMinutes := last.Sub(first).Minutes()
	if windowMinutes == 0 {
		return 0
	}
	return math.Min((float64(len(seen))/windowMinutes)*100, 100.0)
}

func calculateAvgUploadTime(uploadTimes []int64) string {
	if len(uploadTimes) == 0 {
		return "0s"
	}
	var sum int64
	for _, t := range uploadTimes {
		sum += t
	}
	return time.Duration(sum / int64(len(uploadTimes))).String()
}

package main

import (
	"testing"
	"time"
)

func TestCalculateUptime_NoHeartbeats(t *testing.T) {
	if got := calculateUptime(nil); got != 0 {
		t.Errorf("expected 0, got %v", got)
	}
}

func TestCalculateUptime_SingleHeartbeat(t *testing.T) {
	if got := calculateUptime([]time.Time{time.Now()}); got != 0 {
		t.Errorf("expected 0, got %v", got)
	}
}

func TestCalculateUptime_SlotsEqualWindow(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	// 5 unique slots over a 5-minute elapsed window → 100%.
	// Slot 1 is intentionally absent so unique count (5) equals window (5 min),
	// matching the simulator pattern where window > consecutive slot count.
	heartbeats := []time.Time{
		base,
		base.Add(2 * time.Minute),
		base.Add(3 * time.Minute),
		base.Add(4 * time.Minute),
		base.Add(5 * time.Minute),
	}
	if got := calculateUptime(heartbeats); got != 100.0 {
		t.Errorf("expected 100.0, got %v", got)
	}
}

func TestCalculateUptime_MissingMinutes(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	// 3 unique slots (0,2,4) across a 4-minute elapsed window → 75%
	heartbeats := []time.Time{
		base,
		base.Add(2 * time.Minute),
		base.Add(4 * time.Minute),
	}
	if got := calculateUptime(heartbeats); got != 75.0 {
		t.Errorf("expected 75.0, got %v", got)
	}
}

func TestCalculateUptime_DuplicateHeartbeatsInSameMinute(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	// Two heartbeats within minute 0 (deduped to 1 slot), one at minute 5
	// unique = 2, window = 5 min → 2/5 * 100 = 40%
	heartbeats := []time.Time{
		base,
		base.Add(30 * time.Second),
		base.Add(5 * time.Minute),
	}
	if got := calculateUptime(heartbeats); got != 40.0 {
		t.Errorf("expected 40.0, got %v", got)
	}
}

func TestCalculateUptime_CappedAt100(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	// 3 consecutive heartbeats: unique=3, window=2 min → raw 150%, capped to 100%
	heartbeats := []time.Time{
		base,
		base.Add(time.Minute),
		base.Add(2 * time.Minute),
	}
	if got := calculateUptime(heartbeats); got != 100.0 {
		t.Errorf("expected 100.0 (capped), got %v", got)
	}
}

func TestCalculateAvgUploadTime_Empty(t *testing.T) {
	if got := calculateAvgUploadTime(nil); got != "0s" {
		t.Errorf("expected 0s, got %v", got)
	}
}

func TestCalculateAvgUploadTime_Single(t *testing.T) {
	ns := int64(5*time.Minute + 10*time.Second)
	if got := calculateAvgUploadTime([]int64{ns}); got != "5m10s" {
		t.Errorf("expected 5m10s, got %v", got)
	}
}

func TestCalculateAvgUploadTime_Multiple(t *testing.T) {
	// avg of 1 min and 3 min = 2 min
	got := calculateAvgUploadTime([]int64{
		int64(time.Minute),
		int64(3 * time.Minute),
	})
	if got != "2m0s" {
		t.Errorf("expected 2m0s, got %v", got)
	}
}

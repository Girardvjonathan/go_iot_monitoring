package main

import (
	"errors"
	"sync"
	"time"
)

var ErrDeviceNotFound = errors.New("device not found")

type device struct {
	mu          sync.RWMutex
	heartbeats  []time.Time
	uploadTimes []int64
}

type Store struct {
	mu      sync.RWMutex
	devices map[string]*device
}

func NewStore(ids []string) *Store {
	s := &Store{devices: make(map[string]*device, len(ids))}
	for _, id := range ids {
		s.devices[id] = &device{}
	}
	return s
}

func (s *Store) lookup(id string) (*device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.devices[id]
	if !ok {
		return nil, ErrDeviceNotFound
	}
	return d, nil
}

func (s *Store) AddHeartbeat(id string, t time.Time) error {
	d, err := s.lookup(id)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.heartbeats = append(d.heartbeats, t)
	return nil
}

func (s *Store) AddUploadTime(id string, ns int64) error {
	d, err := s.lookup(id)
	if err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.uploadTimes = append(d.uploadTimes, ns)
	return nil
}

// GetStats returns copies of the device's raw data so callers can compute
// metrics outside the lock without holding it during computation.
func (s *Store) GetStats(id string) (heartbeats []time.Time, uploadTimes []int64, err error) {
	d, err := s.lookup(id)
	if err != nil {
		return nil, nil, err
	}
	d.mu.RLock()
	heartbeats = make([]time.Time, len(d.heartbeats))
	copy(heartbeats, d.heartbeats)
	uploadTimes = make([]int64, len(d.uploadTimes))
	copy(uploadTimes, d.uploadTimes)
	d.mu.RUnlock()
	return heartbeats, uploadTimes, nil
}

// Package stats tracks per-port traffic counters with a rolling 60s window.
package stats

import (
	"sync"
	"time"
)

// windowSeconds is the size of the rolling traffic window.
const windowSeconds = 60

// Sample holds traffic counters for one direction pair.
type Sample struct {
	BytesIn    uint64 `json:"bytes_in"`
	BytesOut   uint64 `json:"bytes_out"`
	PacketsIn  uint64 `json:"packets_in"`
	PacketsOut uint64 `json:"packets_out"`
}

func (s *Sample) add(o Sample) {
	s.BytesIn += o.BytesIn
	s.BytesOut += o.BytesOut
	s.PacketsIn += o.PacketsIn
	s.PacketsOut += o.PacketsOut
}

// Meter accumulates totals and a ring of per-second samples for one port.
type Meter struct {
	mu      sync.Mutex
	now     func() time.Time
	total   Sample
	buckets [windowSeconds]Sample
	seconds [windowSeconds]int64 // epoch second stored in each bucket
}

// NewMeter creates a Meter using the system clock.
func NewMeter() *Meter { return &Meter{now: time.Now} }

// bucket returns the live bucket for the current second, clearing stale slots.
func (m *Meter) bucket() *Sample {
	sec := m.now().Unix()
	idx := int(sec % windowSeconds)
	if m.seconds[idx] != sec {
		m.seconds[idx] = sec
		m.buckets[idx] = Sample{}
	}
	return &m.buckets[idx]
}

// AddIn records bytes received from the codespace (server -> client).
func (m *Meter) AddIn(bytes int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.bucket()
	b.BytesIn += uint64(bytes)
	b.PacketsIn++
	m.total.BytesIn += uint64(bytes)
	m.total.PacketsIn++
}

// AddOut records bytes sent to the codespace (client -> server).
func (m *Meter) AddOut(bytes int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.bucket()
	b.BytesOut += uint64(bytes)
	b.PacketsOut++
	m.total.BytesOut += uint64(bytes)
	m.total.PacketsOut++
}

// Total returns the lifetime sample.
func (m *Meter) Total() Sample {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.total
}

// Window returns the last 60 samples ordered oldest to newest.
func (m *Meter) Window() []Sample {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now().Unix()
	out := make([]Sample, windowSeconds)
	for i := 0; i < windowSeconds; i++ {
		sec := now - int64(windowSeconds-1-i)
		idx := int(((sec % windowSeconds) + windowSeconds) % windowSeconds)
		if m.seconds[idx] == sec {
			out[i] = m.buckets[idx]
		}
	}
	return out
}

// Recent sums the rolling window into a single sample.
func (m *Meter) Recent() Sample {
	var sum Sample
	for _, s := range m.Window() {
		sum.add(s)
	}
	return sum
}

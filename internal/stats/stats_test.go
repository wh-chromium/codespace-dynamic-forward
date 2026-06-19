package stats

import (
	"testing"
	"time"
)

// fixedClock returns a controllable time source for deterministic windows.
func fixedClock(start int64) (*Meter, *int64) {
	now := start
	m := &Meter{now: func() time.Time { return time.Unix(now, 0) }}
	return m, &now
}

func TestTotalsAccumulate(t *testing.T) {
	m, _ := fixedClock(1000)
	m.AddOut(100)
	m.AddIn(40)
	m.AddOut(10)

	total := m.Total()
	if total.BytesOut != 110 || total.PacketsOut != 2 {
		t.Fatalf("out totals = %+v", total)
	}
	if total.BytesIn != 40 || total.PacketsIn != 1 {
		t.Fatalf("in totals = %+v", total)
	}
}

func TestWindowReflectsCurrentSecond(t *testing.T) {
	m, now := fixedClock(1000)
	m.AddOut(500)

	win := m.Window()
	if len(win) != windowSeconds {
		t.Fatalf("window len = %d, want %d", len(win), windowSeconds)
	}
	if win[windowSeconds-1].BytesOut != 500 {
		t.Fatalf("newest bucket = %+v", win[windowSeconds-1])
	}

	// Advancing past the window must drop the old sample.
	*now += windowSeconds
	if got := m.Recent(); got.BytesOut != 0 {
		t.Fatalf("recent after expiry = %+v", got)
	}
}

func TestWindowSlidesPerSecond(t *testing.T) {
	m, now := fixedClock(1000)
	m.AddIn(10)
	*now++
	m.AddIn(20)

	win := m.Window()
	if win[windowSeconds-1].BytesIn != 20 {
		t.Fatalf("current second = %+v", win[windowSeconds-1])
	}
	if win[windowSeconds-2].BytesIn != 10 {
		t.Fatalf("previous second = %+v", win[windowSeconds-2])
	}
	if got := m.Recent().BytesIn; got != 30 {
		t.Fatalf("recent sum = %d, want 30", got)
	}
}

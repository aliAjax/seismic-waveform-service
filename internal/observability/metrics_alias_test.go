package observability

import (
	"testing"
	"time"
)

// Two snapshots of the same histogram must not share a backing array:
// mutating one snapshot must not change the other.
func TestHistogramSnapshotIsolation(t *testing.T) {
	h := &Histogram{}
	h.Observe(1)
	h.Observe(2)
	a := h.Snapshot()
	b := h.Snapshot()
	a[0] = 99
	if len(b) != 2 || b[0] != 1 {
		t.Fatalf("snapshots share backing array: %v", b)
	}
}

// Stopping a timer must record its duration into the histogram.
func TestTimerObserves(t *testing.T) {
	h := &Histogram{}
	tmr := StartTimer(h)
	time.Sleep(2 * time.Millisecond)
	tmr.Stop()
	if got := len(h.Snapshot()); got != 1 {
		t.Fatalf("timer did not observe: count=%d", got)
	}
}

// Appending a zero-time event must stamp a non-zero UTC timestamp.
func TestAuditLogAppendTimestamp(t *testing.T) {
	a := &AuditLog{}
	a.Append(EventLog{Kind: "ingest", ID: "seg-1", Message: "ok"})
	got := a.List()
	if len(got) != 1 {
		t.Fatalf("expected 1 event, got %d", len(got))
	}
	if got[0].At.IsZero() {
		t.Fatal("event timestamp is zero")
	}
}

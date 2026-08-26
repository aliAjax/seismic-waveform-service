package quality

import (
	"math"
	"testing"
	"time"
)

// An empty window must not leak ±Inf into Min/Max.
func TestComputeWindowEmptyNoInf(t *testing.T) {
	w := ComputeWindow(nil, time.Now().UTC(), 100)
	if w.Count != 0 {
		t.Fatalf("count = %d", w.Count)
	}
	if math.IsInf(w.Min, 1) || math.IsInf(w.Min, -1) || math.IsInf(w.Max, 1) || math.IsInf(w.Max, -1) {
		t.Fatalf("empty window leaked Inf: min=%v max=%v", w.Min, w.Max)
	}
}

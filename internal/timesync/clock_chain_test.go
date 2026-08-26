package timesync

import (
	"errors"
	"testing"
	"time"
)

// An out-of-range clock offset must chain to ErrClockOffset.
func TestValidateSampleSentinel(t *testing.T) {
	err := ValidateSample(ClockSample{Station: "AAA", Observed: time.Now().UTC(), Reference: time.Now().UTC().Add(2 * time.Second)}, time.Second)
	if err == nil {
		t.Fatal("expected offset error")
	}
	if !errors.Is(err, ErrClockOffset) {
		t.Fatalf("expected errors.Is(err, ErrClockOffset), got %v", err)
	}
}

// A missing station must chain to ErrStationRequired.
func TestValidateSampleStationSentinel(t *testing.T) {
	err := ValidateSample(ClockSample{Station: "", Observed: time.Now().UTC(), Reference: time.Now().UTC()}, time.Second)
	if err == nil {
		t.Fatal("expected station error")
	}
	if !errors.Is(err, ErrStationRequired) {
		t.Fatalf("expected errors.Is(err, ErrStationRequired), got %v", err)
	}
}

// Too few clock samples must never be reported as reliable.
func TestEstimateClockFewSamplesNotReliable(t *testing.T) {
	base := time.Now().UTC().Truncate(time.Second)
	samples := []time.Time{base, base.Add(time.Second), base.Add(2 * time.Second)}
	e := EstimateClock(samples)
	if e.Reliable {
		t.Fatalf("estimate with %d samples marked reliable", len(samples))
	}
}

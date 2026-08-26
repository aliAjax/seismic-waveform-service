package trigger

import (
	"testing"
	"time"

	"example.com/seismic-waveform-service/internal/domain"
)

// Two bursts separated by more than the cooldown must both be detected.
func TestTriggerCooldownSecondEvent(t *testing.T) {
	d := Detector{STA: 20, LTA: 200, Threshold: 3.5, OffThreshold: 1.2, Cooldown: 10 * time.Second}
	samples := make([]float64, 1700)
	for i := 0; i < 1700; i++ {
		switch {
		case i >= 300 && i < 600:
			samples[i] = 200
		case i >= 1400:
			samples[i] = 200
		default:
			samples[i] = 1
		}
	}
	seg := domain.WaveformSegment{ChannelID: "XX.AAA.BHZ", SampleRate: 100, Start: time.Now().UTC().Truncate(time.Second), Samples: samples}
	trigs := d.Detect(seg)
	if len(trigs) != 2 {
		t.Fatalf("expected 2 triggers, got %d", len(trigs))
	}
}

// The trigger end must reflect the actual detection window, not a fixed second.
func TestTriggerEndSpansEvent(t *testing.T) {
	d := Detector{STA: 20, LTA: 400, Threshold: 3.5, OffThreshold: 1.2, Cooldown: 10 * time.Second}
	samples := make([]float64, 1500)
	for i := 0; i < 1500; i++ {
		if i >= 500 {
			samples[i] = 200
		} else {
			samples[i] = 1
		}
	}
	seg := domain.WaveformSegment{ChannelID: "XX.AAA.BHZ", SampleRate: 100, Start: time.Now().UTC().Truncate(time.Second), Samples: samples}
	trigs := d.Detect(seg)
	if len(trigs) != 1 {
		t.Fatalf("expected 1 trigger, got %d", len(trigs))
	}
	span := trigs[0].End.Sub(trigs[0].Start)
	if span < 3*time.Second {
		t.Fatalf("trigger span %v too short, want >= 3s", span)
	}
}

package quality

import (
	"testing"

	"example.com/seismic-waveform-service/internal/domain"
)

// Removing a flag must actually clear it, not leave stale state behind.
func TestFlagRemoveClears(t *testing.T) {
	f := FlagClipped.Add(FlagFlatline)
	f = f.Remove(FlagClipped)
	if f.Has(FlagClipped) {
		t.Fatal("Flag.Remove did not clear FlagClipped")
	}
	if !f.Has(FlagFlatline) {
		t.Fatal("Flag.Remove cleared the wrong flag")
	}
}

// Check's report booleans must agree with the FlagOf bitmask.
func TestCheckMatchesFlags(t *testing.T) {
	// 100 samples with tiny alternating deviation: range is not flat by
	// FlatEpsilon, but an unnormalized variance would wrongly flag flatline.
	seg := domain.WaveformSegment{ChannelID: "XX.AAA.BHZ", SampleRate: 100, Quality: "D"}
	for i := 0; i < 100; i++ {
		if i%2 == 0 {
			seg.Samples = append(seg.Samples, 1e-8)
		} else {
			seg.Samples = append(seg.Samples, -1e-8)
		}
	}
	rep := Check(seg, DefaultPolicy())
	flags := FlagOf(seg, DefaultPolicy())
	if rep.Flatline != flags.Has(FlagFlatline) {
		t.Fatalf("report flatline=%v disagrees with flags flatline=%v", rep.Flatline, flags.Has(FlagFlatline))
	}
}

// Report must carry the segment's version.
func TestReportVersionCarried(t *testing.T) {
	seg := domain.WaveformSegment{ChannelID: "XX.AAA.BHZ", SampleRate: 100, Version: 7, Samples: []float64{1, 2, 3}}
	rep := Report(seg, Analyzer{Policy: DefaultPolicy()})
	if rep.Version != 7 {
		t.Fatalf("report version = %d, want 7", rep.Version)
	}
}

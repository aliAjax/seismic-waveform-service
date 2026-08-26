package waveform

import (
	"testing"
	"time"

	"example.com/seismic-waveform-service/internal/domain"
)

// Decimate with a trivial factor must not return the caller's backing array.
func TestDecimateNoAlias(t *testing.T) {
	src := []float64{1, 2, 3, 4, 5}
	out := Decimate(src, 1)
	out[0] = 999
	if src[0] != 1 {
		t.Fatalf("decimate aliased input: %v", src)
	}
}

// Clip must not mutate the caller's samples.
func TestClipNoAlias(t *testing.T) {
	src := []float64{2, -2, 1}
	out := Clip(src, 1)
	if out[0] != 1 || out[1] != -1 {
		t.Fatalf("clip wrong: %v", out)
	}
	if src[0] != 2 || src[1] != -2 {
		t.Fatalf("clip mutated input: %v", src)
	}
}

// Resample at the same rate must not alias the input either.
func TestResampleSameRateNoAlias(t *testing.T) {
	src := []float64{1, 2, 3}
	out := Resample(src, 100, 100)
	out[0] = 999
	if src[0] != 1 {
		t.Fatalf("same-rate resample aliased input: %v", src)
	}
}

// Merge must drop overlapping samples so they are not counted twice.
func TestMergeOverlapTrims(t *testing.T) {
	t0 := time.Now().UTC().Truncate(time.Second)
	a := domain.WaveformSegment{ChannelID: "XX.AAA.BHZ", SampleRate: 100, Start: t0}
	for i := 0; i < 100; i++ {
		a.Samples = append(a.Samples, float64(i))
	}
	b := domain.WaveformSegment{ChannelID: "XX.AAA.BHZ", SampleRate: 100, Start: t0.Add(500 * time.Millisecond)}
	for i := 0; i < 100; i++ {
		b.Samples = append(b.Samples, float64(1000+i))
	}
	m := Merge(a, b)
	if len(m.Samples) != 150 {
		t.Fatalf("merge overlap not trimmed: got %d samples, want 150", len(m.Samples))
	}
	if m.Samples[100] != 1050 {
		t.Fatalf("merge seam wrong: got %v want 1050", m.Samples[100])
	}
}

// Resample must not panic on rate ratios that land on the last sample.
func TestResampleBoundsNoPanic(t *testing.T) {
	src := make([]float64, 100)
	for i := range src {
		src[i] = float64(i)
	}
	out := Resample(src, 100, 100.9)
	if len(out) == 0 {
		t.Fatal("empty resample result")
	}
}

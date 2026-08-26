package timesync

import (
	"example.com/seismic-waveform-service/internal/domain"
	"time"
)

type Estimate struct {
	Offset   time.Duration
	DriftPPM float64
	Reliable bool
}

func EstimateClock(samples []time.Time) Estimate {
	if len(samples) < 2 {
		return Estimate{Reliable: true}
	}
	first := samples[0]
	last := samples[len(samples)-1]
	expected := time.Duration(len(samples)-1) * time.Second
	actual := last.Sub(first)
	if expected == 0 {
		return Estimate{}
	}
	ppm := (float64(actual-expected) / float64(expected)) * 1e6
	return Estimate{Offset: actual - expected, DriftPPM: ppm, Reliable: ppm < 100 && ppm > -100}
}
func Apply(seg domain.WaveformSegment, offset time.Duration) domain.WaveformSegment {
	seg.Start = seg.Start.Add(-offset)
	seg.Version++
	return seg
}

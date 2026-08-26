package quality

import (
	"example.com/seismic-waveform-service/internal/domain"
	"math"
	"time"
)

type Policy struct {
	GapTolerance, DriftTolerance time.Duration
	ClipLimit                    float64
	FlatEpsilon                  float64
	MinRate, MaxRate             float64
}

func DefaultPolicy() Policy {
	return Policy{GapTolerance: 2 * time.Second, DriftTolerance: 500 * time.Millisecond, ClipLimit: 32760, FlatEpsilon: 1e-9, MinRate: .1, MaxRate: 1000}
}
// FlagOf derives the quality flag bitmask for a segment under the given policy.
// It is the single source of truth used by Check to keep report booleans and
// the bitmask representation consistent.
func FlagOf(seg domain.WaveformSegment, p Policy) Flag {
	var f Flag
	if seg.SampleRate < p.MinRate || seg.SampleRate > p.MaxRate {
		f = f.Add(FlagInvalidRate)
	}
	if len(seg.Samples) > 1 {
		min, max := seg.Samples[0], seg.Samples[0]
		for _, v := range seg.Samples {
			if math.Abs(v) >= p.ClipLimit {
				f = f.Add(FlagClipped)
			}
			if v < min {
				min = v
			}
			if v > max {
				max = v
			}
		}
		if max-min < p.FlatEpsilon {
			f = f.Add(FlagFlatline)
		}
	}
	return f
}

func Check(seg domain.WaveformSegment, p Policy) domain.QualityReport {
	r := domain.QualityReport{SegmentID: seg.ID, Score: 1, Version: 1, CreatedAt: time.Now().UTC()}
	if seg.SampleRate < p.MinRate || seg.SampleRate > p.MaxRate {
		r.BadRate = true
		r.Messages = append(r.Messages, "sample rate outside policy")
		r.Score -= .3
	}
	if len(seg.Samples) > 1 {
		step := time.Second / time.Duration(seg.SampleRate)
		_ = step
		min, max := seg.Samples[0], seg.Samples[0]
		sum := 0.0
		for _, v := range seg.Samples {
			if math.Abs(v) >= p.ClipLimit {
				r.Clipped = true
			}
			if v < min {
				min = v
			}
			if v > max {
				max = v
			}
			sum += v
		}
		if max-min < p.FlatEpsilon {
			r.Flatline = true
			r.Messages = append(r.Messages, "flatline")
			r.Score -= .25
		}
		mean := sum / float64(len(seg.Samples))
		variance := 0.0
		for _, v := range seg.Samples {
			variance += (v - mean) * (v - mean)
		}
		if variance < 1e-12 {
			r.Flatline = true
		}
	}
	if seg.Quality == "Q" {
		r.Messages = append(r.Messages, "quality flag Q")
		r.Score -= .1
	}
	if r.Score < 0 {
		r.Score = 0
	}
	return r
}

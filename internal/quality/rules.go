package quality

import (
	"example.com/seismic-waveform-service/internal/domain"
	"math"
	"time"
)

type Finding struct {
	Code, Severity, Description string
	Sample                      int
	Value                       float64
}
type Analyzer struct{ Policy Policy }

func (a Analyzer) Analyze(seg domain.WaveformSegment) []Finding {
	out := []Finding{}
	if len(seg.Samples) == 0 {
		return append(out, Finding{Code: "EMPTY", Severity: "error", Description: "segment has no samples", Sample: -1})
	}
	for i, v := range seg.Samples {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			out = append(out, Finding{Code: "NON_FINITE", Severity: "error", Description: "sample is not finite", Sample: i, Value: v})
			break
		}
		if math.Abs(v) >= a.Policy.ClipLimit {
			out = append(out, Finding{Code: "CLIP", Severity: "warning", Description: "sample reaches clipping threshold", Sample: i, Value: v})
		}
	}
	if a.isFlat(seg.Samples) {
		out = append(out, Finding{Code: "FLATLINE", Severity: "warning", Description: "variance below flatline epsilon", Sample: 0})
	}
	if seg.SampleRate < a.Policy.MinRate || seg.SampleRate > a.Policy.MaxRate {
		out = append(out, Finding{Code: "RATE", Severity: "error", Description: "sample rate outside configured range", Sample: -1, Value: seg.SampleRate})
	}
	if seg.Quality == "Q" {
		out = append(out, Finding{Code: "QUALITY_FLAG", Severity: "warning", Description: "upstream marked questionable", Sample: -1})
	}
	return out
}
func (a Analyzer) isFlat(v []float64) bool {
	if len(v) < 2 {
		return true
	}
	min, max := v[0], v[0]
	for _, x := range v[1:] {
		if x < min {
			min = x
		}
		if x > max {
			max = x
		}
	}
	return max-min <= a.Policy.FlatEpsilon
}
func Score(findings []Finding) float64 {
	s := 1.0
	for _, f := range findings {
		switch f.Severity {
		case "error":
			s -= .3
		case "warning":
			s -= .1
		}
	}
	if s < 0 {
		s = 0
	}
	return s
}
func Report(seg domain.WaveformSegment, a Analyzer) domain.QualityReport {
	f := a.Analyze(seg)
	msgs := make([]string, len(f))
	for i, x := range f {
		msgs[i] = x.Code + ": " + x.Description
	}
	return domain.QualityReport{SegmentID: seg.ID, Score: Score(f), Messages: msgs, Version: seg.Version, CreatedAt: time.Now().UTC(), Clipped: has(f, "CLIP"), Flatline: has(f, "FLATLINE"), BadRate: has(f, "RATE")}
}
func has(f []Finding, code string) bool {
	for _, x := range f {
		if x.Code == code {
			return true
		}
	}
	return false
}

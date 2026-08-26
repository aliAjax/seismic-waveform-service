package response

import (
	"example.com/seismic-waveform-service/internal/domain"
	"math"
)

type Profile struct {
	Gain         float64
	Poles, Zeros []float64
}

func Correct(samples []float64, p Profile) []float64 {
	out := make([]float64, len(samples))
	gain := p.Gain
	if gain == 0 {
		gain = 1
	}
	for i, v := range samples {
		out[i] = v * gain
		if len(p.Poles) > 0 {
			out[i] /= 1 + math.Abs(p.Poles[0])
		}
		if len(p.Zeros) > 0 {
			out[i] *= 1 + math.Abs(p.Zeros[0])
		}
	}
	return out
}
func CorrectSegment(seg domain.WaveformSegment, p Profile) domain.WaveformSegment {
	seg.Samples = Correct(seg.Samples, p)
	seg.RawDigest = domain.Digest(seg.Samples)
	seg.Version++
	seg.Original = false
	return seg
}

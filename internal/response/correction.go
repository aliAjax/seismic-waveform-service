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
	if len(samples) == 0 {
		return nil
	}
	out := make([]float64, len(samples))
	gain := p.Gain
	if gain == 0 {
		gain = 1
	}
	hasPoles := len(p.Poles) > 0
	hasZeros := len(p.Zeros) > 0
	poleDiv := 1.0
	if hasPoles {
		poleDiv = 1 + math.Abs(p.Poles[0])
	}
	zeroMul := 1.0
	if hasZeros {
		zeroMul = 1 + math.Abs(p.Zeros[0])
	}
	for i, v := range samples {
		out[i] = v * gain
		if hasPoles {
			out[i] /= poleDiv
		}
		if hasZeros {
			out[i] *= zeroMul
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

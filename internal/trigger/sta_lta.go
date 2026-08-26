package trigger

import (
	"example.com/seismic-waveform-service/internal/domain"
	"fmt"
	"math"
	"time"
)

type Detector struct {
	STA, LTA                int
	Threshold, OffThreshold float64
	Cooldown                time.Duration
}

func Default() Detector {
	return Detector{STA: 20, LTA: 200, Threshold: 3.5, OffThreshold: 1.2, Cooldown: 10 * time.Second}
}
func (d Detector) Detect(seg domain.WaveformSegment) []domain.Trigger {
	if d.STA < 1 || d.LTA <= d.STA || len(seg.Samples) < d.LTA {
		return nil
	}
	abs := make([]float64, len(seg.Samples))
	for i, v := range seg.Samples {
		abs[i] = math.Abs(v)
	}
	out := []domain.Trigger{}
	active := false
	last := time.Time{}
	for i := d.LTA; i < len(abs); i++ {
		sta := avg(abs[i-d.STA : i])
		lta := avg(abs[i-d.LTA : i])
		if lta < 1e-9 {
			lta = 1e-9
		}
		ratio := sta / lta
		at := seg.Start.Add(time.Duration(float64(i) / seg.SampleRate * float64(time.Second)))
		if !active && ratio >= d.Threshold && (last.IsZero() || at.Sub(last) >= d.Cooldown) {
			active = true
			out = append(out, domain.Trigger{ID: fmt.Sprintf("trg-%s-%d", seg.ChannelID, i), ChannelID: seg.ChannelID, Start: at, End: at.Add(time.Second), STA: sta, LTA: lta, Ratio: ratio, Threshold: d.Threshold, Confidence: math.Min(1, ratio/(d.Threshold*2)), CreatedAt: time.Now().UTC()})
		}
		if active {
			last = at
		}
		if active && ratio < d.OffThreshold {
			active = false
		}
	}
	return out
}
func avg(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s / float64(len(v))
}

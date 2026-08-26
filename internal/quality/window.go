package quality

import (
	"math"
	"time"
)

type WindowStats struct {
	Count                    int
	Mean, Variance, Min, Max float64
	Start, End               time.Time
}

func ComputeWindow(values []float64, start time.Time, rate float64) WindowStats {
	w := WindowStats{Count: len(values), Start: start}
	if rate > 0 {
		w.End = start.Add(time.Duration(float64(len(values)) / rate * float64(time.Second)))
	}
	if len(values) == 0 {
		return w
	}
	w.Min = math.Inf(1)
	w.Max = math.Inf(-1)
	for _, v := range values {
		w.Mean += v
		if v < w.Min {
			w.Min = v
		}
		if v > w.Max {
			w.Max = v
		}
	}
	w.Mean /= float64(len(values))
	for _, v := range values {
		d := v - w.Mean
		w.Variance += d * d
	}
	w.Variance /= float64(len(values))
	return w
}
func IsStable(w WindowStats, threshold float64) bool { return w.Count > 0 && w.Variance <= threshold }

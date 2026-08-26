package samplerate

import (
	"fmt"
	"math"
	"time"
)

type Rational struct{ Numerator, Denominator int64 }

func New(hz float64) (Rational, error) {
	if hz <= 0 || math.IsNaN(hz) || math.IsInf(hz, 0) {
		return Rational{}, fmt.Errorf("invalid rate")
	}
	const scale = 1000000
	return Rational{int64(math.Round(hz * scale)), scale}, nil
}
func (r Rational) Hz() float64 {
	if r.Denominator == 0 {
		return 0
	}
	return float64(r.Numerator) / float64(r.Denominator)
}
func (r Rational) Duration(n int) time.Duration {
	if r.Numerator <= 0 {
		return 0
	}
	return time.Duration(float64(n) / r.Hz() * float64(time.Second))
}
func (r Rational) Equal(o Rational) bool {
	return r.Numerator*o.Denominator == o.Numerator*r.Denominator
}

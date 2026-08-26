package timesync

import (
	"errors"
	"fmt"
	"time"
)

type ClockSample struct {
	Station             string
	Observed, Reference time.Time
}

var ErrClockOffset = errors.New("clock_offset_exceeded")
var ErrStationRequired = errors.New("station_required")

func Offset(s ClockSample) time.Duration { return s.Reference.Sub(s.Observed) }
func ValidateSample(s ClockSample, max time.Duration) error {
	if s.Station == "" {
		return fmt.Errorf("station_required")
	}
	if max > 0 {
		d := Offset(s)
		if d > max || d < -max {
			return fmt.Errorf("clock_offset_exceeded")
		}
	}
	return nil
}

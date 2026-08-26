package simulator

import (
	"context"
	"example.com/seismic-waveform-service/internal/miniseed"
	"example.com/seismic-waveform-service/internal/seedlink"
	"io"
	"math"
	"math/rand"
	"time"
)

type Station struct {
	Network, Code, Channel string
	Rate                   float64
	Seed                   int64
	Amplitude, Frequency   float64
}

func (s Station) Samples(n int) []int16 {
	r := rand.New(rand.NewSource(s.Seed))
	out := make([]int16, n)
	for i := range out {
		v := s.Amplitude * math.Sin(2*math.Pi*s.Frequency*float64(i)/s.Rate)
		if i > n/3 && i < n/3+int(s.Rate) {
			v *= 5
		}
		v += r.NormFloat64() * s.Amplitude * .02
		if v > 32767 {
			v = 32767
		}
		if v < -32768 {
			v = -32768
		}
		out[i] = int16(v)
	}
	return out
}
func (s Station) Frame(start time.Time, n int) seedlink.Frame {
	vals := s.Samples(n)
	return seedlink.Frame{Data: miniseed.EncodeSynthetic(s.Code, s.Channel, s.Network, start, s.Rate, vals), ReceivedAt: time.Now().UTC()}
}

type Source struct {
	frames []seedlink.Frame
	index  int
	delay  time.Duration
}

func NewSource(stations []Station, start time.Time, segments, samples int, delay time.Duration) *Source {
	f := make([]seedlink.Frame, 0, segments*len(stations))
	for i := 0; i < segments; i++ {
		for _, s := range stations {
			f = append(f, s.Frame(start.Add(time.Duration(float64(i*samples)/s.Rate*float64(time.Second))), samples))
		}
	}
	return &Source{frames: f, delay: delay}
}
func (s *Source) Recv(ctx context.Context) (seedlink.Frame, error) {
	if s.index >= len(s.frames) {
		return seedlink.Frame{}, io.EOF
	}
	if s.delay > 0 {
		t := time.NewTimer(s.delay)
		select {
		case <-ctx.Done():
			t.Stop()
			return seedlink.Frame{}, ctx.Err()
		case <-t.C:
		}
	}
	if err := ctx.Err(); err != nil {
		return seedlink.Frame{}, err
	}
	f := s.frames[s.index]
	s.index++
	return f, nil
}

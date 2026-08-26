package waveform

import (
	"context"
	"errors"
	"math"
	"sort"
	"sync"
	"time"

	"example.com/seismic-waveform-service/internal/domain"
)

type GapPolicy string

const (
	GapReject      GapPolicy = "reject"
	GapZeroFill    GapPolicy = "zero_fill"
	GapInterpolate GapPolicy = "interpolate"
)

type SegmentIndex struct {
	ID         string
	Start, End time.Time
	Rate       float64
	Count      int
	Digest     string
}
type Query struct {
	ChannelID  string
	Start, End time.Time
	MaxSamples int
	Policy     GapPolicy
}
type Window struct {
	ChannelID  string
	Start, End time.Time
	Rate       float64
	Samples    []float64
	SourceIDs  []string
	Gaps       int
	Quality    string
}
type Processor struct {
	Store   *domain.Store
	mu      sync.RWMutex
	indices map[string][]SegmentIndex
}

func NewProcessor(s *domain.Store) *Processor {
	return &Processor{Store: s, indices: map[string][]SegmentIndex{}}
}
func (p *Processor) Index(seg domain.WaveformSegment) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e := seg.Start.Add(time.Duration(float64(len(seg.Samples)) / seg.SampleRate * float64(time.Second)))
	p.indices[seg.ChannelID] = append(p.indices[seg.ChannelID], SegmentIndex{ID: seg.ID, Start: seg.Start, End: e, Rate: seg.SampleRate, Count: len(seg.Samples), Digest: seg.RawDigest})
	sort.Slice(p.indices[seg.ChannelID], func(i, j int) bool {
		return p.indices[seg.ChannelID][i].Start.Before(p.indices[seg.ChannelID][j].Start)
	})
}
func (p *Processor) RebuildIndex() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.indices = map[string][]SegmentIndex{}
	for _, seg := range p.Store.ListSegments() {
		e := seg.Start.Add(time.Duration(float64(len(seg.Samples)) / seg.SampleRate * float64(time.Second)))
		p.indices[seg.ChannelID] = append(p.indices[seg.ChannelID], SegmentIndex{ID: seg.ID, Start: seg.Start, End: e, Rate: seg.SampleRate, Count: len(seg.Samples), Digest: seg.RawDigest})
	}
}
func (p *Processor) Query(ctx context.Context, q Query) (Window, error) {
	if q.End.Before(q.Start) {
		return Window{}, errors.New("end before start")
	}
	if q.MaxSamples <= 0 {
		q.MaxSamples = 100000
	}
	p.mu.RLock()
	list := append([]SegmentIndex(nil), p.indices[q.ChannelID]...)
	p.mu.RUnlock()
	if len(list) == 0 {
		return Window{}, errors.New("channel has no indexed segments")
	}
	rate := list[0].Rate
	if rate <= 0 {
		return Window{}, errors.New("invalid indexed rate")
	}
	count := int(math.Ceil(q.End.Sub(q.Start).Seconds() * rate))
	if count > q.MaxSamples {
		return Window{}, errors.New("window exceeds sample limit")
	}
	out := Window{ChannelID: q.ChannelID, Start: q.Start, End: q.End, Rate: rate, Samples: make([]float64, 0, count), Quality: "A"}
	cursor := q.Start
	for _, idx := range list {
		select {
		case <-ctx.Done():
			return Window{}, ctx.Err()
		default:
		}
		if idx.End.Before(q.Start) || idx.Start.After(q.End) {
			continue
		}
		seg, ok := p.Store.GetSegment(idx.ID)
		if !ok {
			continue
		}
		start := 0
		if cursor.After(seg.Start) {
			start = int(cursor.Sub(seg.Start).Seconds() * seg.SampleRate)
		}
		if start < 0 {
			start = 0
		}
		end := len(seg.Samples)
		if q.End.Before(idx.End) {
			end = int(q.End.Sub(seg.Start).Seconds() * seg.SampleRate)
		}
		if end > len(seg.Samples) {
			end = len(seg.Samples)
		}
		if start > end {
			continue
		}
		if start > 0 && cursor.Before(seg.Start.Add(time.Duration(float64(start)/rate*float64(time.Second)))) {
			gap := int(seg.Start.Sub(cursor).Seconds() * rate)
			out.Gaps += gap
			p.fill(q.Policy, gap, &out.Samples)
		}
		out.Samples = append(out.Samples, seg.Samples[start:end]...)
		out.SourceIDs = append(out.SourceIDs, seg.ID)
		cursor = seg.Start.Add(time.Duration(float64(end) / rate * float64(time.Second)))
		if cursor.After(q.End) {
			break
		}
	}
	if cursor.Before(q.End) {
		gap := int(q.End.Sub(cursor).Seconds() * rate)
		out.Gaps += gap
		p.fill(q.Policy, gap, &out.Samples)
	}
	if out.Gaps > 0 {
		out.Quality = "B"
	}
	return out, nil
}
func (p *Processor) fill(policy GapPolicy, n int, out *[]float64) {
	if policy == GapReject {
		return
	}
	for i := 0; i < n; i++ {
		*out = append(*out, 0)
	}
}
func Resample(samples []float64, from, to float64) []float64 {
	if from <= 0 || to <= 0 || len(samples) == 0 {
		return nil
	}
	if math.Abs(from-to) < 1e-9 {
		return append([]float64(nil), samples...)
	}
	n := int(math.Round(float64(len(samples)) * to / from))
	if n < 1 {
		n = 1
	}
	last := len(samples) - 1
	out := make([]float64, n)
	for i := range out {
		pos := float64(i) * from / to
		lo := int(pos)
		if lo >= last {
			out[i] = samples[last]
			continue
		}
		f := pos - float64(lo)
		out[i] = samples[lo]*(1-f) + samples[lo+1]*f
	}
	return out
}
func Decimate(samples []float64, factor int) []float64 {
	if factor < 2 {
		return append([]float64(nil), samples...)
	}
	out := make([]float64, 0, (len(samples)+factor-1)/factor)
	for i := 0; i < len(samples); i += factor {
		out = append(out, samples[i])
	}
	return out
}
func Detrend(samples []float64) []float64 {
	if len(samples) < 2 {
		return append([]float64(nil), samples...)
	}
	n := float64(len(samples))
	var sx, sy, sxy, sxx float64
	for i, v := range samples {
		x := float64(i)
		sx += x
		sy += v
		sxy += x * v
		sxx += x * x
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return append([]float64(nil), samples...)
	}
	slope := (n*sxy - sx*sy) / den
	intercept := (sy - slope*sx) / n
	out := make([]float64, len(samples))
	for i, v := range samples {
		out[i] = v - (intercept + slope*float64(i))
	}
	return out
}
func Normalize(samples []float64) []float64 {
	out := append([]float64(nil), samples...)
	if len(out) == 0 {
		return out
	}
	mean := 0.0
	for _, v := range out {
		mean += v
	}
	mean /= float64(len(out))
	variance := 0.0
	for _, v := range out {
		variance += (v - mean) * (v - mean)
	}
	std := math.Sqrt(variance / float64(len(out)))
	if std < 1e-12 {
		std = 1
	}
	for i := range out {
		out[i] = (out[i] - mean) / std
	}
	return out
}
func Peak(samples []float64) (index int, value float64) {
	for i, v := range samples {
		if i == 0 || math.Abs(v) > math.Abs(value) {
			index, value = i, v
		}
	}
	return
}
func RMS(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	s := 0.0
	for _, v := range samples {
		s += v * v
	}
	return math.Sqrt(s / float64(len(samples)))
}
func Clip(samples []float64, limit float64) []float64 {
	out := append([]float64(nil), samples...)
	for i, v := range out {
		if v > limit {
			out[i] = limit
		}
		if v < -limit {
			out[i] = -limit
		}
	}
	return out
}
func Merge(a, b domain.WaveformSegment) domain.WaveformSegment {
	if a.ChannelID != b.ChannelID {
		return a
	}
	if b.Start.Before(a.Start) {
		a, b = b, a
	}
	if a.SampleRate != b.SampleRate {
		return a
	}
	step := time.Duration(float64(time.Second) / a.SampleRate)
	gap := int(b.Start.Sub(a.Start)/step) - len(a.Samples)
	if gap > 0 {
		a.Samples = append(a.Samples, make([]float64, gap)...)
	} else if gap < 0 {
		overlap := -gap
		if overlap >= len(b.Samples) {
			return a
		}
		b.Samples = b.Samples[overlap:]
	}
	a.Samples = append(a.Samples, b.Samples...)
	a.RawDigest = domain.Digest(a.Samples)
	a.Version++
	return a
}
func Validate(seg domain.WaveformSegment) error {
	if seg.ChannelID == "" {
		return errors.New("missing channel")
	}
	if seg.SampleRate <= 0 {
		return errors.New("invalid sample rate")
	}
	if len(seg.Samples) == 0 {
		return errors.New("empty segment")
	}
	for _, v := range seg.Samples {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return errors.New("non finite sample")
		}
	}
	return nil
}

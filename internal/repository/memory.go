package repository

import (
	"example.com/seismic-waveform-service/internal/domain"
	"sync"
)

type WaveformRepository struct {
	mu       sync.RWMutex
	segments map[string]domain.WaveformSegment
}

func NewWaveformRepository() *WaveformRepository {
	return &WaveformRepository{segments: map[string]domain.WaveformSegment{}}
}
func (r *WaveformRepository) Save(s domain.WaveformSegment) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.segments[s.ID]; !ok {
		r.segments[s.ID] = s
	}
}
func (r *WaveformRepository) Get(id string) (domain.WaveformSegment, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.segments[id]
	return s, ok
}
func (r *WaveformRepository) Window(id string, start, end int) ([]float64, bool) {
	s, ok := r.Get(id)
	if !ok {
		return nil, false
	}
	if start < 0 {
		start = 0
	}
	if end > len(s.Samples) {
		end = len(s.Samples)
	}
	if start > end {
		return nil, false
	}
	return append([]float64(nil), s.Samples[start:end]...), true
}

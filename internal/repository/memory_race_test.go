package repository

import (
	"sync"
	"testing"

	"example.com/seismic-waveform-service/internal/domain"
)

// Save must copy the caller's samples and Get must not expose the internal
// backing array; concurrent get+mutate must neither race nor corrupt storage.
func TestRepositoryGetIsolation(t *testing.T) {
	r := NewWaveformRepository()
	samples := make([]float64, 100)
	for i := range samples {
		samples[i] = float64(i)
	}
	r.Save(domain.WaveformSegment{ID: "s1", ChannelID: "XX.AAA.BHZ", SampleRate: 100, Samples: samples})
	samples[0] = 999
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			got, _ := r.Get("s1")
			if len(got.Samples) > 0 {
				got.Samples[0] = -1
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			got, _ := r.Get("s1")
			if len(got.Samples) > 0 {
				_ = got.Samples[0]
			}
		}
	}()
	close(start)
	wg.Wait()
	got, ok := r.Get("s1")
	if !ok || len(got.Samples) == 0 || got.Samples[0] != 0 {
		t.Fatalf("store polluted: %v", got.Samples)
	}
}

// Window results must be isolated from the stored segment and from concurrent
// reads; mutation of a returned window must not race or corrupt the store.
func TestRepositoryWindowIsolation(t *testing.T) {
	r := NewWaveformRepository()
	samples := make([]float64, 100)
	for i := range samples {
		samples[i] = float64(i)
	}
	r.Save(domain.WaveformSegment{ID: "s1", ChannelID: "XX.AAA.BHZ", SampleRate: 100, Samples: samples})
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			w, ok := r.Window("s1", 0, 10)
			if ok {
				for j := range w {
					w[j] = -1
				}
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			w, ok := r.Window("s1", 0, 10)
			if ok && len(w) > 0 {
				_ = w[0]
			}
		}
	}()
	close(start)
	wg.Wait()
	w2, ok := r.Window("s1", 0, 10)
	if !ok || len(w2) == 0 || w2[0] != 0 {
		t.Fatalf("window mutation leaked into a later window: %v", w2)
	}
}

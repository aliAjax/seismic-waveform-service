package domain

import (
	"fmt"
	"sync"
	"testing"
)

// Concurrent read+mutate on the same segment plus input-array isolation: a
// mutation applied to a returned segment or to the original input slice must
// never be visible through a later read, and must not race.
func TestStoreGetIsolation(t *testing.T) {
	store := NewStore()
	samples := make([]float64, 256)
	for i := range samples {
		samples[i] = float64(i)
	}
	store.PutSegment(WaveformSegment{ID: "seg-1", ChannelID: "XX.AAA.BHZ", SampleRate: 100, Samples: samples, RawDigest: "d1"})
	samples[0] = 999
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			s, _ := store.GetSegment("seg-1")
			if len(s.Samples) > 0 {
				s.Samples[0] = 42
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			s, _ := store.GetSegment("seg-1")
			if len(s.Samples) > 0 {
				_ = s.Samples[0]
			}
		}
	}()
	close(start)
	wg.Wait()
	s, _ := store.GetSegment("seg-1")
	if len(s.Samples) == 0 || s.Samples[0] != 0 {
		t.Fatalf("store polluted: Samples[0]=%v", s.Samples[0])
	}
}

// Concurrent ListSegments + PutSegment: listed samples share no backing array
// with the store, and no data race occurs.
func TestStoreListSegmentsIsolation(t *testing.T) {
	store := NewStore()
	base := make([]float64, 64)
	store.PutSegment(WaveformSegment{ID: "seg-a", ChannelID: "XX.AAA.BHZ", SampleRate: 100, Samples: base, RawDigest: "d"})
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			for _, s := range store.ListSegments() {
				if len(s.Samples) > 0 {
					s.Samples[0] = 7
				}
			}
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 3000; i++ {
			store.PutSegment(WaveformSegment{ID: fmt.Sprintf("seg-%d", i), ChannelID: "XX.BBB.BHZ", SampleRate: 100, Samples: make([]float64, 8), RawDigest: "x"})
			_, _ = store.GetSegment("seg-a")
		}
	}()
	close(start)
	wg.Wait()
	s, _ := store.GetSegment("seg-a")
	if len(s.Samples) == 0 || s.Samples[0] != 0 {
		t.Fatalf("list mutation leaked into store: Samples[0]=%v", s.Samples[0])
	}
}

// Event revisions returned by GetEvent must be deep-copied: mutating a
// returned revision must not change the stored event.
func TestStoreEventRevisionIsolation(t *testing.T) {
	store := NewStore()
	e := &Event{ID: "evt-1", Status: StatusAssociating}
	e.AddRevision(EventRevision{Status: StatusAssociating, TriggerIDs: []string{"t1", "t2"}, Confidence: 0.5})
	store.PutEvent(e)
	got, _ := store.GetEvent("evt-1")
	got.Revisions[0].TriggerIDs[0] = "hacked"
	again, _ := store.GetEvent("evt-1")
	if len(again.Revisions) == 0 {
		t.Fatal("no revisions")
	}
	if len(again.Revisions[0].TriggerIDs) != 2 || again.Revisions[0].TriggerIDs[0] != "t1" {
		t.Fatalf("event revision TriggerIDs polluted: %v", again.Revisions[0].TriggerIDs)
	}
}

// Report messages must be copied both on write and on read.
func TestStoreReportMessagesIsolation(t *testing.T) {
	store := NewStore()
	msgs := []string{"flatline", "clip"}
	store.PutReport(QualityReport{SegmentID: "seg-1", Score: 0.5, Messages: msgs})
	msgs[0] = "mutated"
	got := store.ListReports("seg-1")
	if len(got) == 0 {
		t.Fatal("no reports")
	}
	if len(got[0].Messages) != 2 || got[0].Messages[0] != "flatline" {
		t.Fatalf("report messages polluted on write: %v", got[0].Messages)
	}
	got[0].Messages[0] = "changed"
	again := store.ListReports("seg-1")
	if again[0].Messages[0] != "flatline" {
		t.Fatalf("report messages polluted on read: %v", again[0].Messages)
	}
}

// PutSegment must copy the caller's samples: mutating the original input slice
// after storing must not change what a later read returns.
func TestStorePutInputIsolation(t *testing.T) {
	store := NewStore()
	samples := make([]float64, 32)
	for i := range samples {
		samples[i] = float64(i)
	}
	store.PutSegment(WaveformSegment{ID: "seg-in", ChannelID: "XX.AAA.BHZ", SampleRate: 100, Samples: samples, RawDigest: "d"})
	samples[0] = 1234
	got, _ := store.GetSegment("seg-in")
	if len(got.Samples) == 0 || got.Samples[0] != 0 {
		t.Fatalf("store shares caller array: Samples[0]=%v", got.Samples[0])
	}
}

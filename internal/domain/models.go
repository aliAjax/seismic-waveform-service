package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"sync"
	"time"
)

type Network struct {
	ID, Code, Name string
	Stations       []string
	CreatedAt      time.Time
}
type Station struct {
	ID, NetworkID, Code, Name      string
	Latitude, Longitude, Elevation float64
	ClockOffset                    time.Duration
	Channels                       []string
}
type Channel struct {
	ID, StationID, Code, Sensor, ResponseProfile string
	SampleRate                                   float64
	Active                                       bool
}
type WaveformSegment struct {
	ID, ChannelID string
	Start         time.Time
	SampleRate    float64
	Samples       []float64
	Quality       string
	RawDigest     string
	Version       int
	Original      bool
}
type QualityReport struct {
	SegmentID                                              string
	Gap, Duplicate, Clipped, Flatline, ClockDrift, BadRate bool
	Score                                                  float64
	Messages                                               []string
	Version                                                int
	CreatedAt                                              time.Time
}
type Trigger struct {
	ID, ChannelID              string
	Start, End                 time.Time
	STA, LTA, Ratio, Threshold float64
	Confidence                 float64
	CreatedAt                  time.Time
}
type EventStatus string

const (
	StatusDetected    EventStatus = "detected"
	StatusAssociating EventStatus = "associating"
	StatusReviewed    EventStatus = "reviewed"
	StatusPublished   EventStatus = "published"
	StatusSuperseded  EventStatus = "superseded"
)

type EventRevision struct {
	Number                                            int
	Status                                            EventStatus
	TriggerIDs                                        []string
	Origin                                            time.Time
	Latitude, Longitude, Depth, Magnitude, Confidence float64
	Explanation                                       string
	CreatedAt                                         time.Time
}
type Event struct {
	ID                   string
	Status               EventStatus
	Revisions            []EventRevision
	CreatedAt, UpdatedAt time.Time
	PublishedAt          *time.Time
}

func Digest(samples []float64) string {
	h := sha256.New()
	for _, s := range samples {
		fmt.Fprintf(h, "%.9f,", s)
	}
	return hex.EncodeToString(h.Sum(nil))
}
func (e *Event) Latest() EventRevision {
	if len(e.Revisions) == 0 {
		return EventRevision{}
	}
	return e.Revisions[len(e.Revisions)-1]
}
func (e *Event) AddRevision(r EventRevision) {
	r.Number = len(e.Revisions) + 1
	e.Revisions = append(e.Revisions, r)
	e.Status = r.Status
	e.UpdatedAt = time.Now().UTC()
}

type Store struct {
	mu       sync.RWMutex
	Networks map[string]Network
	Stations map[string]Station
	Channels map[string]Channel
	Segments map[string]WaveformSegment
	Reports  map[string][]QualityReport
	Triggers map[string]Trigger
	Events   map[string]*Event
}

func NewStore() *Store {
	return &Store{Networks: map[string]Network{}, Stations: map[string]Station{}, Channels: map[string]Channel{}, Segments: map[string]WaveformSegment{}, Reports: map[string][]QualityReport{}, Triggers: map[string]Trigger{}, Events: map[string]*Event{}}
}
func cloneSegment(seg WaveformSegment) WaveformSegment {
	if seg.Samples != nil {
		seg.Samples = append([]float64(nil), seg.Samples...)
	}
	return seg
}
func (s *Store) PutSegment(seg WaveformSegment) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Segments[seg.ID] = cloneSegment(seg)
}
func (s *Store) GetSegment(id string) (WaveformSegment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.Segments[id]
	if !ok {
		return v, false
	}
	return cloneSegment(v), true
}
func (s *Store) ListSegments() []WaveformSegment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]WaveformSegment, 0, len(s.Segments))
	for _, v := range s.Segments {
		out = append(out, cloneSegment(v))
	}
	return out
}
func (s *Store) PutReport(r QualityReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Messages != nil {
		r.Messages = append([]string(nil), r.Messages...)
	}
	s.Reports[r.SegmentID] = append(s.Reports[r.SegmentID], r)
}
func (s *Store) ListReports(id string) []QualityReport {
	s.mu.RLock()
	defer s.mu.RUnlock()
	src := s.Reports[id]
	out := make([]QualityReport, len(src))
	for i, r := range src {
		if r.Messages != nil {
			r.Messages = append([]string(nil), r.Messages...)
		}
		out[i] = r
	}
	return out
}
func (s *Store) PutTrigger(t Trigger) { s.mu.Lock(); defer s.mu.Unlock(); s.Triggers[t.ID] = t }
func (s *Store) ListTriggers() []Trigger {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Trigger, 0, len(s.Triggers))
	for _, t := range s.Triggers {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out
}
func cloneEvent(e *Event) *Event {
	c := *e
	if e.Revisions != nil {
		c.Revisions = make([]EventRevision, len(e.Revisions))
		for i, r := range e.Revisions {
			r.TriggerIDs = append([]string(nil), r.TriggerIDs...)
			c.Revisions[i] = r
		}
	}
	return &c
}
func (s *Store) PutEvent(e *Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Events[e.ID] = cloneEvent(e)
}
func (s *Store) GetEvent(id string) (*Event, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.Events[id]
	if !ok {
		return nil, false
	}
	return cloneEvent(e), true
}
func (s *Store) ListEvents() []*Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Event, 0, len(s.Events))
	for _, e := range s.Events {
		out = append(out, cloneEvent(e))
	}
	return out
}

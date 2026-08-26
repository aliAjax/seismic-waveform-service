package association

import (
	"example.com/seismic-waveform-service/internal/domain"
	"fmt"
	"sort"
	"time"
)

type Associator struct {
	Window      time.Duration
	MinStations int
}

func Default() Associator { return Associator{Window: 15 * time.Second, MinStations: 2} }
func (a Associator) Associate(triggers []domain.Trigger) []*domain.Event {
	sort.Slice(triggers, func(i, j int) bool { return triggers[i].Start.Before(triggers[j].Start) })
	var events []*domain.Event
	for _, t := range triggers {
		var e *domain.Event
		for _, candidate := range events {
			if absDuration(candidate.Latest().Origin.Sub(t.Start)) <= a.Window {
				e = candidate
				break
			}
		}
		if e == nil {
			e = &domain.Event{ID: fmt.Sprintf("evt-%d", t.Start.UnixNano()), Status: domain.StatusDetected, CreatedAt: time.Now().UTC()}
			e.AddRevision(domain.EventRevision{Status: domain.StatusAssociating, Origin: t.Start, Confidence: t.Confidence, TriggerIDs: []string{t.ID}, Explanation: "new temporal cluster"})
			events = append(events, e)
		} else {
			r := e.Latest()
			r.TriggerIDs = append(r.TriggerIDs, t.ID)
			r.Confidence = (r.Confidence + t.Confidence) / 2
			r.Explanation = fmt.Sprintf("clustered %d triggers within %s", len(r.TriggerIDs), a.Window)
			e.AddRevision(r)
		}
	}
	for _, e := range events {
		r := e.Latest()
		if len(r.TriggerIDs) >= a.MinStations {
			r.Status = domain.StatusReviewed
			r.Explanation += "; station quorum reached"
			e.AddRevision(r)
		}
	}
	return events
}
func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

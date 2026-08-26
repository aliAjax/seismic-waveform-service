package association

import (
	"example.com/seismic-waveform-service/internal/domain"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Associator struct {
	Window      time.Duration
	MinStations int
}

func Default() Associator { return Associator{Window: 15 * time.Second, MinStations: 2} }

// stationOf maps a channel ID (e.g. "NET.STA.CHA") to its station code.
// The station is the middle dot-separated segment of the channel ID, matching
// the channel ID convention used by the miniseed decoder.
func stationOf(channelID string) string {
	parts := strings.Split(channelID, ".")
	if len(parts) >= 2 {
		return parts[1]
	}
	return channelID
}

// countStations counts distinct stations that contributed triggers.
func countStations(trigIDs []string, triggers map[string]domain.Trigger) int {
	seen := map[string]struct{}{}
	for _, id := range trigIDs {
		if t, ok := triggers[id]; ok {
			seen[stationOf(t.ChannelID)] = struct{}{}
		}
	}
	return len(seen)
}

// statusForStationCount derives the highest status an event revision should
// have based on the number of distinct contributing stations.
func statusForStationCount(n, min int) domain.EventStatus {
	if n >= min {
		return domain.StatusReviewed
	}
	return domain.StatusAssociating
}

func (a Associator) Associate(triggers []domain.Trigger) []*domain.Event {
	// Work on a local copy so the caller's slice (and ordering) is never mutated.
	ordered := make([]domain.Trigger, len(triggers))
	copy(ordered, triggers)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Start.Before(ordered[j].Start) })

	byID := make(map[string]domain.Trigger, len(ordered))
	for _, t := range ordered {
		byID[t.ID] = t
	}

	var events []*domain.Event
	for _, t := range ordered {
		var e *domain.Event
		for _, candidate := range events {
			if absDuration(candidate.Latest().Origin.Sub(t.Start)) <= a.Window {
				e = candidate
				break
			}
		}
		if e == nil {
			e = &domain.Event{
				ID:        fmt.Sprintf("evt-%d", t.Start.UnixNano()),
				Status:    domain.StatusDetected,
				CreatedAt: time.Now().UTC(),
			}
			e.AddRevision(domain.EventRevision{
				Status:      domain.StatusAssociating,
				Origin:      t.Start,
				Confidence:  t.Confidence,
				TriggerIDs:  []string{t.ID},
				Explanation: "new temporal cluster",
			})
			events = append(events, e)
		} else {
			prev := e.Latest()
			ids := append([]string{}, prev.TriggerIDs...)
			// Avoid duplicating a trigger id if it is already associated.
			already := false
			for _, id := range ids {
				if id == t.ID {
					already = true
					break
				}
			}
			if !already {
				ids = append(ids, t.ID)
			}
			stationCount := countStations(ids, byID)
			next := prev
			next.TriggerIDs = ids
			next.Origin = prev.Origin
			next.Status = statusForStationCount(stationCount, a.MinStations)
			next.Confidence = (prev.Confidence + t.Confidence) / 2
			next.Explanation = fmt.Sprintf("clustered %d triggers within %s", len(ids), a.Window)
			e.AddRevision(next)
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

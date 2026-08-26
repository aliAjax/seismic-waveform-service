package catalog

import (
	"sort"
	"strings"
	"time"
)

type EventQuery struct {
	Station      string
	Since, Until time.Time
	Limit        int
}
type EventSummary struct {
	ID         string
	Stations   int
	Confidence float64
	Published  bool
}

func NormalizeQuery(q EventQuery) EventQuery {
	if q.Limit <= 0 || q.Limit > 1000 {
		q.Limit = 100
	}
	q.Station = strings.ToUpper(strings.TrimSpace(q.Station))
	return q
}
func SortSummaries(in []EventSummary) []EventSummary {
	out := append([]EventSummary(nil), in...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Confidence == out[j].Confidence {
			return out[i].ID < out[j].ID
		}
		return out[i].Confidence > out[j].Confidence
	})
	return out
}
func FilterSummaries(in []EventSummary, minStations int) []EventSummary {
	out := make([]EventSummary, 0, len(in))
	for _, e := range in {
		if e.Stations >= minStations {
			out = append(out, e)
		}
	}
	return out
}

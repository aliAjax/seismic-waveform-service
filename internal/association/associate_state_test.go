package association

import (
	"testing"
	"time"

	"example.com/seismic-waveform-service/internal/domain"
)

func mkTrigger(id, ch string, start time.Time) domain.Trigger {
	return domain.Trigger{ID: id, ChannelID: ch, Start: start, End: start.Add(time.Second), STA: 1, LTA: 1, Ratio: 4, Threshold: 3.5, Confidence: 0.9}
}

// When enough stations contribute triggers, the event must be reviewed.
func TestAssociateQuorumReviewed(t *testing.T) {
	a := Default()
	t0 := time.Now().UTC().Truncate(time.Second)
	trigs := []domain.Trigger{
		mkTrigger("t1", "XX.AAA.BHZ", t0),
		mkTrigger("t2", "XX.BBB.BHZ", t0.Add(2*time.Second)),
	}
	evs := a.Associate(trigs)
	if len(evs) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evs))
	}
	if evs[0].Status != domain.StatusReviewed {
		t.Fatalf("quorum event status = %s, want reviewed", evs[0].Status)
	}
}

// Merging additional triggers must preserve the current status until quorum.
func TestAssociateMergePreservesStatus(t *testing.T) {
	a := Associator{Window: Default().Window, MinStations: 3}
	t0 := time.Now().UTC().Truncate(time.Second)
	trigs := []domain.Trigger{
		mkTrigger("t1", "XX.AAA.BHZ", t0),
		mkTrigger("t2", "XX.BBB.BHZ", t0.Add(2*time.Second)),
	}
	evs := a.Associate(trigs)
	if len(evs) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evs))
	}
	if evs[0].Status != domain.StatusAssociating {
		t.Fatalf("merged event status = %s, want associating", evs[0].Status)
	}
}

// Associate must not reorder the caller's trigger slice.
func TestAssociateDoesNotReorderInput(t *testing.T) {
	a := Default()
	t0 := time.Now().UTC().Truncate(time.Second)
	trigs := []domain.Trigger{
		mkTrigger("t3", "XX.CCC.BHZ", t0.Add(10*time.Second)),
		mkTrigger("t1", "XX.AAA.BHZ", t0),
		mkTrigger("t2", "XX.BBB.BHZ", t0.Add(5*time.Second)),
	}
	before := []string{trigs[0].ID, trigs[1].ID, trigs[2].ID}
	_ = a.Associate(trigs)
	for i, id := range before {
		if trigs[i].ID != id {
			t.Fatalf("input triggers reordered: %v", []string{trigs[0].ID, trigs[1].ID, trigs[2].ID})
		}
	}
}

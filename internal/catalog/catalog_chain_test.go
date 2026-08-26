package catalog

import (
	"errors"
	"testing"
	"time"

	"example.com/seismic-waveform-service/internal/domain"
)

func mkEvent(id string, status domain.EventStatus) *domain.Event {
	e := &domain.Event{ID: id, Status: status, CreatedAt: time.Now().UTC()}
	e.AddRevision(domain.EventRevision{Status: status, Origin: time.Now().UTC(), TriggerIDs: []string{"t1"}})
	return e
}

// Publishing a missing event must chain to ErrEventNotFound.
func TestPublishMissingEventChain(t *testing.T) {
	c := New(domain.NewStore())
	_, err := c.Publish("evt-missing")
	if err == nil {
		t.Fatal("expected error for missing event")
	}
	if !errors.Is(err, ErrEventNotFound) {
		t.Fatalf("expected errors.Is(err, ErrEventNotFound), got %v", err)
	}
}

// Explaining a missing event must chain to ErrEventNotFound.
func TestExplainMissingEventChain(t *testing.T) {
	c := New(domain.NewStore())
	_, err := c.Explain("evt-missing")
	if err == nil {
		t.Fatal("expected error for missing event")
	}
	if !errors.Is(err, ErrEventNotFound) {
		t.Fatalf("expected errors.Is(err, ErrEventNotFound), got %v", err)
	}
}

// An event that has not been reviewed must not be publishable.
func TestPublishDetectedRejected(t *testing.T) {
	store := domain.NewStore()
	c := New(store)
	store.PutEvent(mkEvent("evt-1", domain.StatusDetected))
	_, err := c.Publish("evt-1")
	if err == nil {
		t.Fatal("detected event published")
	}
}

// Re-publishing an already published event must chain to ErrEventAlreadyPublished.
func TestPublishAlreadyPublishedSentinel(t *testing.T) {
	store := domain.NewStore()
	c := New(store)
	store.PutEvent(mkEvent("evt-1", domain.StatusReviewed))
	if _, err := c.Publish("evt-1"); err != nil {
		t.Fatalf("first publish failed: %v", err)
	}
	_, err := c.Publish("evt-1")
	if err == nil {
		t.Fatal("expected error for re-publish")
	}
	if !errors.Is(err, ErrEventAlreadyPublished) {
		t.Fatalf("expected errors.Is(err, ErrEventAlreadyPublished), got %v", err)
	}
}

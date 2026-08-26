package transport

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/seismic-waveform-service/internal/domain"
)

// POST /api/v1/events/<missing>/publish must return 404, not 409.
func TestPublishUnknownEvent404(t *testing.T) {
	srv := NewServer(domain.NewStore())
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/events/evt-missing/publish", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for missing event, got %d", resp.StatusCode)
	}
}

// GET /api/v1/events/<missing>/explain must return 404, not 500.
func TestExplainUnknownEvent404(t *testing.T) {
	srv := NewServer(domain.NewStore())
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/events/evt-missing/explain", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for missing event, got %d", resp.StatusCode)
	}
}

// An un-reviewed event published via HTTP must be rejected with 409.
func TestPublishDetectedEvent409(t *testing.T) {
	store := domain.NewStore()
	e := &domain.Event{ID: "evt-1", Status: domain.StatusDetected, CreatedAt: time.Now().UTC()}
	e.AddRevision(domain.EventRevision{Status: domain.StatusDetected, Origin: time.Now().UTC(), TriggerIDs: []string{"t1"}})
	store.PutEvent(e)
	srv := NewServer(store)
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/events/evt-1/publish", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 for un-reviewed event, got %d", resp.StatusCode)
	}
}

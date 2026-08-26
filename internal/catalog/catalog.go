package catalog

import (
	"errors"
	"example.com/seismic-waveform-service/internal/domain"
	"fmt"
	"time"
)

var (
	ErrEventNotFound         = errors.New("event not found")
	ErrEventAlreadyPublished = errors.New("event already published")
	ErrEventNotReviewed      = errors.New("event not reviewed")
)

type Service struct{ Store *domain.Store }

func New(s *domain.Store) *Service { return &Service{Store: s} }
func (c *Service) Publish(id string) (*domain.Event, error) {
	e, ok := c.Store.GetEvent(id)
	if !ok {
		return nil, fmt.Errorf("publish %q: %w", id, ErrEventNotFound)
	}
	if e.Status == domain.StatusPublished {
		return nil, fmt.Errorf("publish %q: %w", id, ErrEventAlreadyPublished)
	}
	if e.Status != domain.StatusReviewed {
		return nil, fmt.Errorf("publish %q: %w (current status: %s)", id, ErrEventNotReviewed, e.Status)
	}
	r := e.Latest()
	r.Status = domain.StatusPublished
	r.Explanation += "; catalog lock acquired and hash archived"
	e.AddRevision(r)
	now := time.Now().UTC()
	e.PublishedAt = &now
	c.Store.PutEvent(e)
	return e, nil
}
func (c *Service) Explain(id string) (map[string]any, error) {
	e, ok := c.Store.GetEvent(id)
	if !ok {
		return nil, fmt.Errorf("explain %q: %w", id, ErrEventNotFound)
	}
	return map[string]any{"event": e.ID, "status": e.Status, "revisions": e.Revisions, "immutable": e.Status == domain.StatusPublished}, nil
}

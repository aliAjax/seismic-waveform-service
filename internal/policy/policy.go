package policy

import (
	"errors"
	"example.com/seismic-waveform-service/internal/domain"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type Action string

const (
	ActionAllow  Action = "allow"
	ActionReject Action = "reject"
	ActionReview Action = "review"
)

type Rule struct {
	ID, Name                  string
	Priority                  int
	Network, Station, Channel string
	MinRate, MaxRate          float64
	Action                    Action
	Enabled                   bool
	CreatedAt                 time.Time
}
type Decision struct {
	Action         Action
	RuleID, Reason string
	EvaluatedAt    time.Time
}
type Engine struct {
	mu      sync.RWMutex
	rules   map[string]Rule
	version int
}

func New() *Engine { return &Engine{rules: map[string]Rule{}, version: 1} }
func (e *Engine) Put(r Rule) error {
	if r.ID == "" || r.Name == "" {
		return errors.New("rule identity required")
	}
	if r.Action == "" {
		r.Action = ActionReview
	}
	r.Enabled = true
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now().UTC()
	}
	e.mu.Lock()
	if e.rules == nil {
		e.rules = map[string]Rule{}
	}
	e.rules[r.ID] = r
	e.version++
	e.mu.Unlock()
	return nil
}
func (e *Engine) Delete(id string) { e.mu.Lock(); delete(e.rules, id); e.version++; e.mu.Unlock() }
func (e *Engine) List() []Rule {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]Rule, 0, len(e.rules))
	for _, r := range e.rules {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Priority < out[j].Priority })
	return out
}
func (e *Engine) Evaluate(ch domain.Channel, rate float64) Decision {
	rules := e.List()
	for _, r := range rules {
		if !r.Enabled {
			continue
		}
		if r.Network != "" && !strings.HasPrefix(ch.ID, r.Network) {
			continue
		}
		if r.Station != "" && !strings.Contains(ch.ID, r.Station) {
			continue
		}
		if r.Channel != "" && !strings.Contains(ch.Code, r.Channel) {
			continue
		}
		if r.MinRate > 0 && rate < r.MinRate {
			continue
		}
		if r.MaxRate > 0 && rate > r.MaxRate {
			continue
		}
		return Decision{Action: r.Action, RuleID: r.ID, Reason: fmt.Sprintf("matched rule %s", r.Name), EvaluatedAt: time.Now().UTC()}
	}
	return Decision{Action: ActionAllow, Reason: "no restrictive rule", EvaluatedAt: time.Now().UTC()}
}
func ValidateName(name string) error {
	if len(name) < 3 || len(name) > 64 {
		return errors.New("name length must be 3..64")
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9._-]+$`).MatchString(name) {
		return errors.New("name contains unsupported characters")
	}
	return nil
}
func Version(e *Engine) int { e.mu.RLock(); defer e.mu.RUnlock(); return e.version }

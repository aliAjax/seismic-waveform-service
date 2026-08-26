package observability

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Counter struct{ value atomic.Int64 }

func (c *Counter) Add(n int64) { c.value.Add(n) }
func (c *Counter) Inc()        { c.Add(1) }
func (c *Counter) Get() int64  { return c.value.Load() }

type Gauge struct{ value atomic.Int64 }

func (g *Gauge) Set(n int64) { g.value.Store(n) }
func (g *Gauge) Get() int64  { return g.value.Load() }

type Histogram struct {
	mu     sync.Mutex
	values []float64
}

func (h *Histogram) Observe(v float64) { h.mu.Lock(); h.values = append(h.values, v); h.mu.Unlock() }
func (h *Histogram) Snapshot() []float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]float64(nil), h.values...)
}

type Registry struct {
	mu         sync.RWMutex
	counters   map[string]*Counter
	gauges     map[string]*Gauge
	histograms map[string]*Histogram
}

func NewRegistry() *Registry {
	return &Registry{counters: map[string]*Counter{}, gauges: map[string]*Gauge{}, histograms: map[string]*Histogram{}}
}
func (r *Registry) Counter(name string) *Counter {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c := r.counters[name]; c != nil {
		return c
	}
	c := &Counter{}
	r.counters[name] = c
	return c
}
func (r *Registry) Gauge(name string) *Gauge {
	r.mu.Lock()
	defer r.mu.Unlock()
	if g := r.gauges[name]; g != nil {
		return g
	}
	g := &Gauge{}
	r.gauges[name] = g
	return g
}
func (r *Registry) Histogram(name string) *Histogram {
	r.mu.Lock()
	defer r.mu.Unlock()
	if h := r.histograms[name]; h != nil {
		return h
	}
	h := &Histogram{}
	r.histograms[name] = h
	return h
}
func (r *Registry) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.counters))
	for n := range r.counters {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(w, "%s %d\n", sanitize(n), r.counters[n].Get())
	}
	names = names[:0]
	for n := range r.gauges {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(w, "%s %d\n", sanitize(n), r.gauges[n].Get())
	}
	for n, h := range r.histograms {
		v := h.Snapshot()
		fmt.Fprintf(w, "%s_count %d\n", sanitize(n), len(v))
		if len(v) > 0 {
			sum := 0.0
			for _, x := range v {
				sum += x
			}
			fmt.Fprintf(w, "%s_sum %f\n", sanitize(n), sum)
		}
	}
}
func sanitize(s string) string {
	b := strings.Builder{}
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

type Timer struct {
	start time.Time
	h     *Histogram
}

func StartTimer(h *Histogram) Timer { return Timer{start: time.Now(), h: h} }
func (t Timer) Stop() {
	if t.h == nil {
		return
	}
	t.h.Observe(time.Since(t.start).Seconds())
}
func Measure(h *Histogram, fn func()) time.Duration {
	start := time.Now()
	fn()
	d := time.Since(start)
	if h != nil {
		h.Observe(d.Seconds())
	}
	return d
}

type EventLog struct {
	At                time.Time
	Kind, ID, Message string
	Fields            map[string]string
}
type AuditLog struct {
	mu     sync.Mutex
	events []EventLog
}

func (a *AuditLog) Append(e EventLog) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if e.At.IsZero() {
		e.At = time.Now().UTC()
	}
	a.events = append(a.events, e)
}
func (a *AuditLog) List() []EventLog {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]EventLog(nil), a.events...)
}

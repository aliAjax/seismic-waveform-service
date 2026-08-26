package transport

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"example.com/seismic-waveform-service/internal/association"
	"example.com/seismic-waveform-service/internal/catalog"
	"example.com/seismic-waveform-service/internal/domain"
	"example.com/seismic-waveform-service/internal/miniseed"
	"example.com/seismic-waveform-service/internal/quality"
	"example.com/seismic-waveform-service/internal/trigger"
)

type Server struct {
	Store      *domain.Store
	Decoder    *miniseed.Decoder
	Policy     quality.Policy
	Detector   trigger.Detector
	Associator association.Associator
	Catalog    *catalog.Service
}

func NewServer(store *domain.Store) *Server {
	return &Server{Store: store, Decoder: miniseed.NewDecoder(), Policy: quality.DefaultPolicy(), Detector: trigger.Default(), Associator: association.Default(), Catalog: catalog.New(store)}
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.health)
	mux.HandleFunc("/api/v1/waveforms/ingest", s.ingest)
	mux.HandleFunc("/api/v1/waveforms/window", s.window)
	mux.HandleFunc("/api/v1/quality-reports", s.reports)
	mux.HandleFunc("/api/v1/triggers", s.triggers)
	mux.HandleFunc("/api/v1/events", s.events)
	mux.HandleFunc("/api/v1/events/associate", s.associate)
	mux.HandleFunc("/api/v1/events/", s.eventAction)
	return logging(mux)
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	write(w, http.StatusOK, map[string]any{"status": "ok", "time": time.Now().UTC()})
}
func (s *Server) ingest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeErr(w, 405, "method not allowed")
		return
	}
	if r.ContentLength < 0 || r.ContentLength > 32<<20 {
		writeErr(w, 413, "payload limit")
		return
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, 32<<20+1))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if len(data) > 32<<20 {
		writeErr(w, 413, "payload limit")
		return
	}
	seg, header, err := s.Decoder.Decode(data)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if old, ok := s.Store.GetSegment(seg.ID); ok && old.RawDigest == seg.RawDigest {
		write(w, 200, map[string]any{"segment": old, "duplicate": true})
		return
	}
	s.Store.PutSegment(seg)
	report := quality.Check(seg, s.Policy)
	s.Store.PutReport(report)
	for _, t := range s.Detector.Detect(seg) {
		s.Store.PutTrigger(t)
	}
	write(w, 201, map[string]any{"segment": seg, "header": header, "quality": report, "triggers": len(s.Store.ListTriggers())})
}
func (s *Server) window(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("segment_id")
	seg, ok := s.Store.GetSegment(id)
	if !ok {
		writeErr(w, 404, "segment not found")
		return
	}
	start, _ := strconv.Atoi(r.URL.Query().Get("start"))
	end, _ := strconv.Atoi(r.URL.Query().Get("end"))
	if end == 0 {
		end = len(seg.Samples)
	}
	if start < 0 || end < start || end > len(seg.Samples) {
		writeErr(w, 400, "invalid window")
		return
	}
	write(w, 200, map[string]any{"segment_id": id, "start": start, "end": end, "samples": seg.Samples[start:end], "rate": seg.SampleRate})
}
func (s *Server) reports(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("segment_id")
	write(w, 200, map[string]any{"reports": s.Store.ListReports(id)})
}
func (s *Server) triggers(w http.ResponseWriter, _ *http.Request) {
	write(w, 200, map[string]any{"triggers": s.Store.ListTriggers()})
}
func (s *Server) events(w http.ResponseWriter, _ *http.Request) {
	write(w, 200, map[string]any{"events": s.Store.ListEvents()})
}
func (s *Server) associate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeErr(w, 405, "method not allowed")
		return
	}
	events := s.Associator.Associate(s.Store.ListTriggers())
	for _, e := range events {
		s.Store.PutEvent(e)
	}
	write(w, 200, map[string]any{"events": events, "count": len(events)})
}
func (s *Server) eventAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeErr(w, 404, "not found")
		return
	}
	id := parts[3]
	if len(parts) == 5 && parts[4] == "publish" && r.Method == "POST" {
		e, err := s.Catalog.Publish(id)
		if err != nil {
			status, kind := 409, "state_conflict"
			if errors.Is(err, catalog.ErrEventNotFound) {
				status, kind = 404, "not_found"
			}
			slog.Error("publish failed", "event_id", id, "error", err, "kind", kind)
			writeErr(w, status, err.Error())
			return
		}
		slog.Info("publish ok", "event_id", id)
		write(w, 200, e)
		return
	}
	if len(parts) == 5 && parts[4] == "explain" {
		v, err := s.Catalog.Explain(id)
		if err != nil {
			status, kind := 500, "internal"
			if errors.Is(err, catalog.ErrEventNotFound) {
				status, kind = 404, "not_found"
			}
			slog.Error("explain failed", "event_id", id, "error", err, "kind", kind)
			writeErr(w, status, err.Error())
			return
		}
		write(w, 200, v)
		return
	}
	writeErr(w, 404, "not found")
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, status int, msg string) {
	write(w, status, map[string]any{"error": msg})
}
func logging(next http.Handler) http.Handler {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("component", "http")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		level := slog.LevelInfo
		if sw.status >= 400 {
			level = slog.LevelError
		}
		logger.LogAttrs(r.Context(), level, "request",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", sw.status),
			slog.String("duration", time.Since(start).String()),
			slog.String("request_id", GetRequestID(r.Context())),
		)
	})
}

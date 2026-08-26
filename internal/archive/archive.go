package archive

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"example.com/seismic-waveform-service/internal/domain"
	"fmt"
	"io"
	"sync"
	"time"
)

var ErrNotFound = errors.New("archive not found")

type Manifest struct {
	SegmentID, RawDigest, ArchiveDigest string
	Samples                             int
	Start                               time.Time
	Rate                                float64
	CreatedAt                           time.Time
	Version                             int
}
type Object struct {
	Key       string
	Data      []byte
	Digest    string
	CreatedAt time.Time
}
type Store struct {
	mu        sync.RWMutex
	objects   map[string]Object
	manifests map[string]Manifest
}

func New() *Store            { return &Store{objects: map[string]Object{}, manifests: map[string]Manifest{}} }
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func (s *Store) Put(key string, data []byte) Object {
	o := Object{Key: key, Data: append([]byte(nil), data...), Digest: digest(data), CreatedAt: time.Now().UTC()}
	s.mu.Lock()
	s.objects[key] = o
	s.mu.Unlock()
	return o
}
func (s *Store) Get(key string) (Object, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.objects[key]
	o.Data = append([]byte(nil), o.Data...)
	return o, ok
}
func (s *Store) Archive(seg domain.WaveformSegment) (Manifest, error) {
	if err := validate(seg); err != nil {
		return Manifest{}, err
	}
	payload, err := json.Marshal(seg)
	if err != nil {
		return Manifest{}, err
	}
	o := s.Put("waveforms/"+seg.ID, payload)
	m := Manifest{SegmentID: seg.ID, RawDigest: seg.RawDigest, ArchiveDigest: o.Digest, Samples: len(seg.Samples), Start: seg.Start, Rate: seg.SampleRate, CreatedAt: time.Now().UTC(), Version: seg.Version}
	s.mu.Lock()
	s.manifests[seg.ID] = m
	s.mu.Unlock()
	return m, nil
}
func (s *Store) Manifest(id string) (Manifest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.manifests[id]
	return m, ok
}
func (s *Store) Verify(id string) error {
	m, ok := s.Manifest(id)
	if !ok {
		return fmt.Errorf("archive verify: %v", ErrNotFound)
	}
	o, ok := s.Get("waveforms/" + id)
	if !ok {
		return fmt.Errorf("archive verify: %v", errors.New("archive object missing"))
	}
	if o.Digest != m.ArchiveDigest {
		return fmt.Errorf("archive verify: %v", errors.New("archive digest mismatch"))
	}
	return nil
}
func validate(seg domain.WaveformSegment) error {
	if seg.ID == "" || seg.RawDigest == "" {
		return errors.New("segment identity missing")
	}
	if len(seg.Samples) == 0 {
		return errors.New("cannot archive empty segment")
	}
	return nil
}
func Export(s *Store, id string, w io.Writer) error {
	if err := s.Verify(id); err != nil {
		return fmt.Errorf("export: %v", err)
	}
	o, ok := s.Get("waveforms/" + id)
	if !ok {
		return errors.New("object missing")
	}
	_, err := io.Copy(w, bytes.NewReader(o.Data))
	return err
}
func Checksum(data []byte) string { return digest(data) }
func Chain(previous string, m Manifest) string {
	return digest([]byte(fmt.Sprintf("%s:%s:%s", previous, m.SegmentID, m.ArchiveDigest)))
}
func (s *Store) List() []Manifest {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Manifest, 0, len(s.manifests))
	for _, m := range s.manifests {
		out = append(out, m)
	}
	return out
}

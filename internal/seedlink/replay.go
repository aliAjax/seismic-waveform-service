package seedlink

import (
	"context"
	"example.com/seismic-waveform-service/internal/domain"
	"example.com/seismic-waveform-service/internal/miniseed"
	"io"
	"time"
)

type Frame struct {
	Data       []byte
	ReceivedAt time.Time
}
type Source interface {
	Recv(context.Context) (Frame, error)
}
type FileReplay struct {
	Frames []Frame
	Index  int
	Delay  time.Duration
}

func (r *FileReplay) Recv(ctx context.Context) (Frame, error) {
	if r.Index >= len(r.Frames) {
		return Frame{}, io.EOF
	}
	if r.Delay > 0 {
		t := time.NewTimer(r.Delay)
		select {
		case <-ctx.Done():
			t.Stop()
			return Frame{}, ctx.Err()
		case <-t.C:
		}
	}
	if err := ctx.Err(); err != nil {
		return Frame{}, err
	}
	f := r.Frames[r.Index]
	r.Index++
	return f, nil
}
func Replay(ctx context.Context, src Source, dec *miniseed.Decoder, put func(domain.WaveformSegment) error) error {
	for {
		f, err := src.Recv(ctx)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		seg, _, err := dec.Decode(f.Data)
		if err != nil {
			continue
		}
		if err := put(seg); err != nil {
			return err
		}
	}
}

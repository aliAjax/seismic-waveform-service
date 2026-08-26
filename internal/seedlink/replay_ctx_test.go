package seedlink

import (
	"context"
	"testing"
	"time"

	"example.com/seismic-waveform-service/internal/domain"
	"example.com/seismic-waveform-service/internal/miniseed"
)

func mkFrame(rate float64) Frame {
	return Frame{Data: miniseed.EncodeSynthetic("AAA", "BHZ", "XX", time.Now().UTC(), rate, []int16{1, 2, 3, 4})}
}

// Replay must stop with ctx.Err once the context is cancelled, not drain all frames.
func TestReplayStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	frames := make([]Frame, 60)
	for i := range frames {
		frames[i] = mkFrame(100)
	}
	src := &FileReplay{Frames: frames}
	done := make(chan error, 1)
	go func() {
		done <- Replay(ctx, src, miniseed.NewDecoder(), func(domain.WaveformSegment) error { return nil })
	}()
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("replay kept processing after cancel")
	}
}

// A delay in the replay source must be interrupted by cancellation.
func TestReplayCancelInterruptsDelay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	frames := make([]Frame, 2)
	for i := range frames {
		frames[i] = mkFrame(100)
	}
	src := &FileReplay{Frames: frames, Delay: 2 * time.Second}
	done := make(chan error, 1)
	go func() {
		done <- Replay(ctx, src, miniseed.NewDecoder(), func(domain.WaveformSegment) error { return nil })
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("cancel did not interrupt replay delay")
	}
}

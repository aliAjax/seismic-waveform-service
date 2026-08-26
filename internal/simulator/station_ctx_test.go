package simulator

import (
	"context"
	"io"
	"testing"
	"time"
)

// A delay in the simulator source must be interrupted by cancellation.
func TestSourceRecvCancelInterruptsDelay(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	src := NewSource([]Station{{Network: "XX", Code: "AAA", Channel: "BHZ", Rate: 100, Seed: 1, Amplitude: 1, Frequency: 1}}, time.Now().UTC(), 2, 100, 2*time.Second)
	done := make(chan error, 1)
	go func() {
		_, err := src.Recv(ctx)
		done <- err
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("cancel did not interrupt source delay")
	}
}

// An exhausted simulator source must signal a clean end with io.EOF, not a
// spurious context.Canceled error.
func TestSourceRecvEOFOnExhaust(t *testing.T) {
	ctx := context.Background()
	src := NewSource([]Station{{Network: "XX", Code: "AAA", Channel: "BHZ", Rate: 100, Seed: 1, Amplitude: 1, Frequency: 1}}, time.Now().UTC(), 1, 10, 0)
	count := 0
	for {
		_, err := src.Recv(ctx)
		if err != nil {
			if err != io.EOF {
				t.Fatalf("expected io.EOF at end, got %v", err)
			}
			break
		}
		count++
	}
	if count != 1 {
		t.Fatalf("expected 1 frame before EOF, got %d", count)
	}
}

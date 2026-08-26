package response

import "testing"

// Correct must not hand back the caller's slice: mutating the result must not
// change the input samples.
func TestCorrectNoAlias(t *testing.T) {
	src := []float64{1, 2, 3, 4}
	out := Correct(src, Profile{Gain: 2})
	if out[0] != 2 {
		t.Fatalf("correction wrong: %v", out)
	}
	out[0] = 999
	if src[0] != 1 {
		t.Fatalf("correct aliased input: src=%v", src)
	}
}

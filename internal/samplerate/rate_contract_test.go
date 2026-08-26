package samplerate

import "testing"

// Duration must not return negative values for negative sample counts.
func TestRationalDurationNonNegative(t *testing.T) {
	r, err := New(100)
	if err != nil {
		t.Fatal(err)
	}
	if d := r.Duration(-5); d < 0 {
		t.Fatalf("duration negative: %v", d)
	}
}

// Two rationals equal by float approximation must not be treated as exact
// equals when their numerators/denominators differ.
func TestRationalEqualExact(t *testing.T) {
	a := Rational{Numerator: 1, Denominator: 3}
	b := Rational{Numerator: 3333333333333333, Denominator: 10000000000000000}
	if a.Equal(b) {
		t.Fatal("rationals compared equal via float approximation")
	}
}

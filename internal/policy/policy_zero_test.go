package policy

import "testing"

// A zero-value engine must accept rules instead of panicking on a nil map.
func TestEngineZeroValuePutNoPanic(t *testing.T) {
	var e Engine
	if err := e.Put(Rule{ID: "r1", Name: "alpha", Action: ActionAllow}); err != nil {
		t.Fatalf("put on zero-value engine failed: %v", err)
	}
	if e.version != 1 {
		t.Fatalf("version not bumped: %d", e.version)
	}
}

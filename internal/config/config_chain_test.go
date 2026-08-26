package config

import (
	"errors"
	"testing"
)

// A malformed integer setting must chain to ErrInvalidConfig.
func TestLoadInvalidConfigSentinel(t *testing.T) {
	_, err := Load(func(k string) string {
		if k == "SEISMIC_MAX_WINDOW" {
			return "abc"
		}
		return ""
	})
	if err == nil {
		t.Fatal("expected error for invalid max window")
	}
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected errors.Is(err, ErrInvalidConfig), got %v", err)
	}
}

// A validation failure must chain to ErrInvalidConfig.
func TestValidateConfigSentinel(t *testing.T) {
	err := (Config{}).Validate()
	if err == nil {
		t.Fatal("expected validation error")
	}
	if !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected errors.Is(err, ErrInvalidConfig), got %v", err)
	}
}

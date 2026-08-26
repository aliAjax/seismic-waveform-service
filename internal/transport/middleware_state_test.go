package transport

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The recovery middleware must surface the panic to the OnPanic hook.
func TestRecoveryInvokesOnPanic(t *testing.T) {
	var got any
	old := OnPanic
	OnPanic = func(v any) { got = v }
	defer func() { OnPanic = old }()
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})
	h := Recovery(next)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
	if got == nil || got != "boom" {
		t.Fatalf("OnPanic not invoked with panic value: %v", got)
	}
}

// The request id middleware must place the id into the request context.
func TestRequestIDInContext(t *testing.T) {
	var id string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id = GetRequestID(r.Context())
	})
	h := RequestID(next)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	h.ServeHTTP(httptest.NewRecorder(), req)
	if id == "" {
		t.Fatal("request id not found in context")
	}
	if hdr := req.Header.Get("X-Request-ID"); hdr != "" {
		// header may be absent; context must carry the generated id regardless
	}
}

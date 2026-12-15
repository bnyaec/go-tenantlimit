package tenantlimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestLimiter(rate, burst int) *TokenBucket {
	l := NewTokenBucket(rate, burst)
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return fixed }
	return l
}

func TestMiddlewareLimitsPerTenant(t *testing.T) {
	limiter := newTestLimiter(1, 2)
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := Middleware(limiter, nil, okHandler)

	do := func(tenant string) int {
		req := httptest.NewRequest(http.MethodGet, "/v1/orders", nil)
		req.Header.Set("X-Tenant-ID", tenant)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	for i := range 2 {
		if code := do("acme"); code != http.StatusOK {
			t.Fatalf("request %d for acme: got %d, want 200", i, code)
		}
	}
	if code := do("acme"); code != http.StatusTooManyRequests {
		t.Fatalf("third request for acme: got %d, want 429", code)
	}
	if code := do("globex"); code != http.StatusOK {
		t.Fatalf("first request for globex: got %d, want 200", code)
	}
}

func TestMiddlewareUsesContextTenant(t *testing.T) {
	limiter := newTestLimiter(1, 1)
	handler := Middleware(limiter, nil, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	call := func() int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req = req.WithContext(WithTenant(req.Context(), "context-tenant"))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}

	if code := call(); code != http.StatusOK {
		t.Fatalf("first request: got %d, want 200", code)
	}
	if code := call(); code != http.StatusTooManyRequests {
		t.Fatalf("second request: got %d, want 429", code)
	}
}

func TestTokenBucketRefillsOverTime(t *testing.T) {
	l := NewTokenBucket(2, 2)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }

	if !l.Allow("t1") || !l.Allow("t1") {
		t.Fatal("burst requests should be allowed")
	}
	if l.Allow("t1") {
		t.Fatal("request after burst should be denied")
	}
	now = now.Add(time.Second)
	if !l.Allow("t1") || !l.Allow("t1") {
		t.Fatal("refilled bucket should allow two requests")
	}
	if l.Allow("t1") {
		t.Fatal("bucket should be empty again")
	}
}

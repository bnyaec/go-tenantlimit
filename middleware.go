package tenantlimit

import (
	"context"
	"net/http"
)

type tenantKey struct{}

// WithTenant attaches a tenant identifier to ctx for the default extractor.
func WithTenant(ctx context.Context, tenant string) context.Context {
	return context.WithValue(ctx, tenantKey{}, tenant)
}

// TenantFunc extracts the tenant identifier for a request.
type TenantFunc func(*http.Request) string

func defaultTenant(r *http.Request) string {
	if t, ok := r.Context().Value(tenantKey{}).(string); ok && t != "" {
		return t
	}
	if t := r.Header.Get("X-Tenant-ID"); t != "" {
		return t
	}
	return "anonymous"
}

// Middleware enforces the limiter per tenant before calling next. Requests
// over the limit receive HTTP 429 with a JSON error body.
func Middleware(limiter *TokenBucket, tenantFn TenantFunc, next http.Handler) http.Handler {
	if tenantFn == nil {
		tenantFn = defaultTenant
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow(tenantFn(r)) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limit exceeded"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

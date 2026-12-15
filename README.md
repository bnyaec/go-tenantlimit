# go-tenantlimit

Per-tenant HTTP rate limiting middleware written in Go.

## Why

Multi-tenant APIs need to stop one noisy tenant from consuming capacity that
belongs to everyone else. This package provides a small, dependency-free token
bucket limiter and an `http.Handler` middleware that enforces a limit per
tenant key.

## Install

```sh
go get github.com/bnyaec/go-tenantlimit
```

## Usage

```go
package main

import (
	"log"
	"net/http"

	tenantlimit "github.com/bnyaec/go-tenantlimit"
)

func main() {
	limiter := tenantlimit.NewTokenBucket(20, 40) // 20 req/s, burst 40

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	handler := tenantlimit.Middleware(limiter, nil, mux)
	log.Fatal(http.ListenAndServe(":8080", handler))
}
```

## Configuration

`NewTokenBucket(ratePerSecond, burst)`:

- `ratePerSecond` is the sustained refill rate per tenant in requests per second.
  Values below 1 are clamped to 1.
- `burst` is the maximum number of requests a tenant may make back-to-back.
  Values below `ratePerSecond` are raised to `ratePerSecond`.

## Endpoints and HTTP behaviour

This package does not register endpoints; it wraps an existing handler. Any
request passed to the wrapped handler is rate limited per tenant.

Tenant resolution order in the default extractor:

1. Tenant value stored in the request context with `WithTenant`.
2. `X-Tenant-ID` request header.
3. Fallback key `anonymous`.

Allowed requests are forwarded unchanged. Rejected requests receive:

- Status: `429 Too Many Requests`
- Content-Type: `application/json`
- Body: `{"error":"rate limit exceeded"}`

A custom extractor can be supplied as the second argument to `Middleware`.

## Layout

```text
.
├── go.mod
├── middleware.go       # tenant extraction and HTTP middleware
├── middleware_test.go  # middleware and limiter tests
└── ratelimit.go        # TokenBucket limiter
```

## Operational notes

- State is held in process memory and guarded by a mutex; buckets are keyed by
  tenant and never expire. Restarting the process resets all buckets.
- Limits apply per process. Running multiple replicas multiplies the effective
  allowance unless a shared limiter is used.
- Requests with no tenant identity all share the `anonymous` bucket. Supply
  `X-Tenant-ID` from a trusted layer or a custom extractor in production.

// Package config loads per-tenant rate limit overrides from a JSON file.
package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// TenantLimit holds the token bucket settings for one tenant.
type TenantLimit struct {
	Rate  int `json:"rate"`
	Burst int `json:"burst"`
}

// File is the on-disk configuration format: a default limit plus optional
// per-tenant overrides.
type File struct {
	Default TenantLimit            `json:"default"`
	Tenants map[string]TenantLimit `json:"tenants"`
}

// Load reads and validates a JSON configuration file. Rate must be at least 1
// and burst must be at least rate for the default and every tenant override.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg File
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.Default.validate(); err != nil {
		return nil, fmt.Errorf("default: %w", err)
	}
	for tenant, limit := range cfg.Tenants {
		if err := limit.validate(); err != nil {
			return nil, fmt.Errorf("tenant %q: %w", tenant, err)
		}
	}
	return &cfg, nil
}

func (l TenantLimit) validate() error {
	if l.Rate < 1 {
		return fmt.Errorf("rate must be >= 1, got %d", l.Rate)
	}
	if l.Burst < l.Rate {
		return fmt.Errorf("burst must be >= rate (%d), got %d", l.Rate, l.Burst)
	}
	return nil
}

// For returns the override configured for tenant, or Default when the tenant
// has no dedicated entry.
func (f *File) For(tenant string) TenantLimit {
	if limit, ok := f.Tenants[tenant]; ok {
		return limit
	}
	return f.Default
}

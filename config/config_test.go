package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndFor(t *testing.T) {
	data := `{
		"default": {"rate": 5, "burst": 10},
		"tenants": {
			"acme": {"rate": 1, "burst": 2},
			"globex": {"rate": 20, "burst": 40}
		}
	}`
	path := filepath.Join(t.TempDir(), "limits.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if got := cfg.For("acme"); got != (TenantLimit{Rate: 1, Burst: 2}) {
		t.Fatalf("acme: got %+v, want rate 1 burst 2", got)
	}
	if got := cfg.For("globex"); got != (TenantLimit{Rate: 20, Burst: 40}) {
		t.Fatalf("globex: got %+v, want rate 20 burst 40", got)
	}
	if got := cfg.For("unknown"); got != (TenantLimit{Rate: 5, Burst: 10}) {
		t.Fatalf("unknown tenant: got %+v, want default", got)
	}
}

func TestLoadRejectsInvalidTenantLimit(t *testing.T) {
	data := `{
		"default": {"rate": 5, "burst": 10},
		"tenants": {
			"broken": {"rate": 10, "burst": 3}
		}
	}`
	path := filepath.Join(t.TempDir(), "limits.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("Load succeeded for burst below rate, want error")
	}
}

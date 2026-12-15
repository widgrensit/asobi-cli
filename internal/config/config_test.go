package config

import "testing"

// With no config file, asobi health checks the backend asobi dev starts.
func TestLoadDefaultsToDevPort(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.URL != "http://localhost:8084" {
		t.Errorf("default URL = %q, want http://localhost:8084", cfg.URL)
	}
}

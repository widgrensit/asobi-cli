package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// A command that exits via fatal() must still surface the upgrade notice:
// os.Exit skips deferred main-level notices, so failing commands route
// through exit() -> notifyUpdate. This drives that wiring off a seeded
// cache so it never touches the network.
func TestNotifyUpdateWiring(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	// os.UserHomeDir reads USERPROFILE on Windows, so HOME alone does not
	// redirect the cache dir there; set both to pin it to the temp dir.
	t.Setenv("USERPROFILE", dir)
	t.Setenv("ASOBI_NO_UPDATE_CHECK", "")
	t.Setenv("CI", "")
	asobiDir := filepath.Join(dir, ".asobi")
	if err := os.MkdirAll(asobiDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cache := `{"checked_at":"` + time.Now().Format(time.RFC3339) + `","latest":"v9.9.9"}`
	if err := os.WriteFile(filepath.Join(asobiDir, "version_check.json"), []byte(cache), 0o600); err != nil {
		t.Fatal(err)
	}

	oldVersion, oldArgs := version, os.Args
	version = "v0.0.1"
	os.Args = []string{"asobi", "health"}
	t.Cleanup(func() { version, os.Args = oldVersion, oldArgs })

	var buf bytes.Buffer
	notifyUpdateTo(&buf)
	if !strings.Contains(buf.String(), "v9.9.9") {
		t.Errorf("failing-command exit path did not surface upgrade notice; got %q", buf.String())
	}
}

func TestIsHealthy(t *testing.T) {
	for _, s := range []string{"ok", "healthy"} {
		if !isHealthy(s) {
			t.Errorf("isHealthy(%q) = false, want true", s)
		}
	}
	for _, s := range []string{"", "degraded", "unhealthy", "OK"} {
		if isHealthy(s) {
			t.Errorf("isHealthy(%q) = true, want false", s)
		}
	}
}

func TestCloudClosed(t *testing.T) {
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })

	for _, cmd := range cloudCommands {
		os.Args = []string{"asobi", cmd}
		var buf bytes.Buffer
		cloudClosed(&buf)
		out := buf.String()
		for _, want := range []string{"asobi " + cmd + " ", "closed on 2026-11-30", "asobi dev", selfHostURL, "hello@asobi.dev"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: notice missing %q; got %q", cmd, want, out)
			}
		}
	}
}

func TestLocalCommandsStayOpen(t *testing.T) {
	for _, cmd := range []string{"init", "dev", "health", "config", "logout", "upgrade", "version", "help"} {
		if slices.Contains(cloudCommands, cmd) {
			t.Errorf("%s is a local command but is treated as a cloud one", cmd)
		}
	}
}

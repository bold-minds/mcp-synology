// SPDX-License-Identifier: MIT
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bold-minds/mcp-synology/internal/secret"
)

func clearSynoEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"SYNOLOGY_BASE_URL", "SYNOLOGY_USERNAME", "SYNOLOGY_PASSWORD",
		"SYNOLOGY_PASSWORD_FILE", "SYNOLOGY_OTP", "SYNOLOGY_STATE_DIR",
		"SYNOLOGY_INSECURE_SKIP_VERIFY", "SYNOLOGY_ALLOW_WRITES",
		"XDG_STATE_HOME",
	} {
		t.Setenv(k, "")
	}
}

func TestLoadRequiresBaseURL(t *testing.T) {
	clearSynoEnv(t)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "SYNOLOGY_BASE_URL") {
		t.Fatalf("want BASE_URL error, got %v", err)
	}
}

func TestLoadRejectsBadSchemes(t *testing.T) {
	clearSynoEnv(t)
	t.Setenv("SYNOLOGY_USERNAME", "u")
	t.Setenv("SYNOLOGY_PASSWORD", "p")
	for _, bad := range []string{"ftp://nas", "nas.lan", "file:///etc/passwd"} {
		t.Setenv("SYNOLOGY_BASE_URL", bad)
		if _, err := Load(); err == nil {
			t.Errorf("Load accepted bad URL %q", bad)
		}
	}
}

func TestLoadRequiresUsername(t *testing.T) {
	clearSynoEnv(t)
	t.Setenv("SYNOLOGY_BASE_URL", "https://nas.lan")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "SYNOLOGY_USERNAME") {
		t.Fatalf("want USERNAME error, got %v", err)
	}
}

func TestLoadResolvesPasswordFromEnv(t *testing.T) {
	clearSynoEnv(t)
	t.Setenv("SYNOLOGY_BASE_URL", "https://nas.lan")
	t.Setenv("SYNOLOGY_USERNAME", "claude")
	t.Setenv("SYNOLOGY_PASSWORD", "env-pw")
	t.Setenv("SYNOLOGY_STATE_DIR", t.TempDir())
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := secret.Reveal(cfg.Password); got != "env-pw" {
		t.Errorf("password = %q, want env-pw", got)
	}
}

func TestLoadResolvesPasswordFromFile(t *testing.T) {
	clearSynoEnv(t)
	dir := t.TempDir()
	pwPath := filepath.Join(dir, "pw")
	if err := os.WriteFile(pwPath, []byte("file-pw\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SYNOLOGY_BASE_URL", "https://nas.lan")
	t.Setenv("SYNOLOGY_USERNAME", "claude")
	t.Setenv("SYNOLOGY_PASSWORD_FILE", pwPath)
	t.Setenv("SYNOLOGY_STATE_DIR", dir)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := secret.Reveal(cfg.Password); got != "file-pw" {
		t.Errorf("password = %q, want file-pw (trailing newline should be stripped)", got)
	}
}

func TestLoadNormalizesURL(t *testing.T) {
	clearSynoEnv(t)
	t.Setenv("SYNOLOGY_BASE_URL", "https://nas.lan:5001/some/path?x=y#frag")
	t.Setenv("SYNOLOGY_USERNAME", "u")
	t.Setenv("SYNOLOGY_PASSWORD", "p")
	t.Setenv("SYNOLOGY_STATE_DIR", t.TempDir())
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL.Path != "" || cfg.BaseURL.RawQuery != "" || cfg.BaseURL.Fragment != "" {
		t.Errorf("URL not normalized: path=%q query=%q frag=%q",
			cfg.BaseURL.Path, cfg.BaseURL.RawQuery, cfg.BaseURL.Fragment)
	}
	if cfg.BaseURL.Host != "nas.lan:5001" {
		t.Errorf("host = %q", cfg.BaseURL.Host)
	}
}

func TestAllowWritesFlag(t *testing.T) {
	clearSynoEnv(t)
	t.Setenv("SYNOLOGY_BASE_URL", "https://nas.lan")
	t.Setenv("SYNOLOGY_USERNAME", "u")
	t.Setenv("SYNOLOGY_PASSWORD", "p")
	t.Setenv("SYNOLOGY_STATE_DIR", t.TempDir())

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AllowWrites {
		t.Error("AllowWrites should default off")
	}

	t.Setenv("SYNOLOGY_ALLOW_WRITES", "1")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AllowWrites {
		t.Error("AllowWrites should be true when env=1")
	}

	// Anything other than "1" must NOT enable writes.
	t.Setenv("SYNOLOGY_ALLOW_WRITES", "true")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AllowWrites {
		t.Error("AllowWrites must be strictly =1, not truthy")
	}
}

// SPDX-License-Identifier: MIT
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/bold-minds/mcp-synology/internal/secret"
)

// baseEnv sets the two required variables and a throwaway state dir, so a
// test only has to state the password sources it cares about.
func baseEnv(t *testing.T, user string) {
	t.Helper()
	clearSynoEnv(t)
	t.Setenv("SYNOLOGY_BASE_URL", "https://nas.lan:5001")
	t.Setenv("SYNOLOGY_USERNAME", user)
	t.Setenv("SYNOLOGY_STATE_DIR", t.TempDir())
}

func writePasswordFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "pw")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestPasswordLookupOrder covers the documented order: SYNOLOGY_PASSWORD,
// then SYNOLOGY_PASSWORD_FILE, then the OS keyring (service "mcp-synology",
// account = SYNOLOGY_USERNAME). The keyring is go-keyring's in-memory mock.
func TestPasswordLookupOrder(t *testing.T) {
	const user = "claude"
	tests := []struct {
		name        string
		env         string // SYNOLOGY_PASSWORD; "" = unset
		file        string // file content; "" = SYNOLOGY_PASSWORD_FILE unset
		keyringUser string // account the keyring entry is stored under; "" = no entry
		keyringPW   string
		want        string
		wantErr     string
	}{
		{name: "env only", env: "env-pw", want: "env-pw"},
		{name: "env beats file and keyring", env: "env-pw", file: "file-pw\n", keyringUser: user, keyringPW: "kr-pw", want: "env-pw"},
		{name: "file beats keyring", file: "file-pw\n", keyringUser: user, keyringPW: "kr-pw", want: "file-pw"},
		{name: "file strips CRLF only", file: " file pw \r\n", want: " file pw "},
		{name: "keyring when env and file unset", keyringUser: user, keyringPW: "kr-pw", want: "kr-pw"},
		{name: "keyring entry is per username", keyringUser: "someone-else", keyringPW: "kr-pw", wantErr: "store-password"},
		{name: "no source at all", wantErr: "no password found"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			keyring.MockInit()
			baseEnv(t, user)
			if tc.env != "" {
				t.Setenv("SYNOLOGY_PASSWORD", tc.env)
			}
			if tc.file != "" {
				t.Setenv("SYNOLOGY_PASSWORD_FILE", writePasswordFile(t, tc.file))
			}
			if tc.keyringUser != "" {
				if err := keyring.Set(KeyringService, tc.keyringUser, tc.keyringPW); err != nil {
					t.Fatal(err)
				}
			}

			cfg, err := Load()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := secret.Reveal(cfg.Password); got != tc.want {
				t.Errorf("password = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestPasswordFileErrors(t *testing.T) {
	keyring.MockInit()
	baseEnv(t, "claude")
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	t.Setenv("SYNOLOGY_PASSWORD_FILE", missing)
	// A keyring entry must not rescue a broken file path: the operator
	// asked for the file, so a silent fallback would hide the mistake.
	if err := keyring.Set(KeyringService, "claude", "kr-pw"); err != nil {
		t.Fatal(err)
	}
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "read SYNOLOGY_PASSWORD_FILE") {
		t.Fatalf("err = %v, want a SYNOLOGY_PASSWORD_FILE read error", err)
	}
}

func TestKeyringBackendError(t *testing.T) {
	keyring.MockInitWithError(errors.New("dbus unavailable"))
	t.Cleanup(keyring.MockInit)
	baseEnv(t, "claude")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "dbus unavailable") {
		t.Fatalf("err = %v, want the keyring error wrapped", err)
	}
}

func TestLoadedConfigNeverPrintsPassword(t *testing.T) {
	baseEnv(t, "claude")
	t.Setenv("SYNOLOGY_PASSWORD", "hunter2-raw")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		if out := fmt.Sprintf(verb, *cfg); strings.Contains(out, "hunter2-raw") {
			t.Errorf("%s of Config leaked the password: %s", verb, out)
		}
	}
}

func TestStateDirSelection(t *testing.T) {
	tests := []struct {
		name     string
		stateDir string
		xdg      string
		home     string
		want     string // relative to the test's temp root
	}{
		{name: "explicit SYNOLOGY_STATE_DIR wins", stateDir: "explicit", xdg: "xdg", home: "home", want: "explicit"},
		{name: "XDG_STATE_HOME next", xdg: "xdg", home: "home", want: filepath.Join("xdg", "mcp-synology")},
		{name: "home fallback last", home: "home", want: filepath.Join("home", ".local", "state", "mcp-synology")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			clearSynoEnv(t)
			t.Setenv("SYNOLOGY_BASE_URL", "https://nas.lan")
			t.Setenv("SYNOLOGY_USERNAME", "u")
			t.Setenv("SYNOLOGY_PASSWORD", "p")
			if tc.stateDir != "" {
				t.Setenv("SYNOLOGY_STATE_DIR", filepath.Join(root, tc.stateDir))
			}
			if tc.xdg != "" {
				t.Setenv("XDG_STATE_HOME", filepath.Join(root, tc.xdg))
			}
			t.Setenv("HOME", filepath.Join(root, tc.home))
			t.Setenv("USERPROFILE", filepath.Join(root, tc.home))

			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if want := filepath.Join(root, tc.want); cfg.StateDir != want {
				t.Errorf("StateDir = %q, want %q", cfg.StateDir, want)
			}
		})
	}
}

func TestStateDirNoHome(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" {
		t.Skip("os.UserHomeDir reads HOME only on Unix-like systems")
	}
	clearSynoEnv(t)
	t.Setenv("SYNOLOGY_BASE_URL", "https://nas.lan")
	t.Setenv("SYNOLOGY_USERNAME", "u")
	t.Setenv("SYNOLOGY_PASSWORD", "p")
	t.Setenv("HOME", "")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "resolve home dir") {
		t.Fatalf("err = %v, want a home-dir error", err)
	}
}

func TestLoadURLErrors(t *testing.T) {
	tests := []struct {
		raw     string
		wantErr string
	}{
		{raw: "https://[::1", wantErr: "parse SYNOLOGY_BASE_URL"},
		{raw: "https://", wantErr: "must include a host"},
		{raw: "   ", wantErr: "SYNOLOGY_BASE_URL is required"},
	}
	for _, tc := range tests {
		t.Run(tc.raw, func(t *testing.T) {
			clearSynoEnv(t)
			t.Setenv("SYNOLOGY_BASE_URL", tc.raw)
			t.Setenv("SYNOLOGY_USERNAME", "u")
			t.Setenv("SYNOLOGY_PASSWORD", "p")
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
			}
		})
	}
}

func TestOptionalFlags(t *testing.T) {
	baseEnv(t, "u")
	t.Setenv("SYNOLOGY_PASSWORD", "p")
	t.Setenv("SYNOLOGY_OTP", "  123456 \n")
	t.Setenv("SYNOLOGY_INSECURE_SKIP_VERIFY", "1")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.OTP != "123456" {
		t.Errorf("OTP = %q, want trimmed 123456", cfg.OTP)
	}
	if !cfg.InsecureSkipVerify {
		t.Error("InsecureSkipVerify should be true when env=1")
	}

	// Only the exact value "1" turns TLS verification off.
	t.Setenv("SYNOLOGY_INSECURE_SKIP_VERIFY", "true")
	if cfg, err = Load(); err != nil {
		t.Fatal(err)
	}
	if cfg.InsecureSkipVerify {
		t.Error("InsecureSkipVerify must be strictly =1, not truthy")
	}
}

// withStdin points os.Stdin at a file holding content for the test.
func withStdin(t *testing.T, content string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p) // #nosec G304 -- test-owned temp file
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdin
	os.Stdin = f
	t.Cleanup(func() {
		os.Stdin = orig
		_ = f.Close()
	})
}

func TestStorePasswordFromStdin(t *testing.T) {
	tests := []struct {
		name       string
		user       string
		stdin      string
		keyringErr error
		wantStored string
		wantErr    string
	}{
		{name: "stores and strips trailing newline", user: "claude", stdin: "s3cret\r\n", wantStored: "s3cret"},
		{name: "keeps inner and leading spaces", user: "claude", stdin: "  a b\n", wantStored: "  a b"},
		{name: "needs a username", user: "", stdin: "s3cret", wantErr: "SYNOLOGY_USERNAME must be set"},
		{name: "rejects empty input", user: "claude", stdin: "\n", wantErr: "empty password"},
		{name: "surfaces keyring errors", user: "claude", stdin: "s3cret", keyringErr: errors.New("keyring locked"), wantErr: "keyring locked"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.keyringErr != nil {
				keyring.MockInitWithError(tc.keyringErr)
				t.Cleanup(keyring.MockInit)
			} else {
				keyring.MockInit()
			}
			clearSynoEnv(t)
			t.Setenv("SYNOLOGY_USERNAME", tc.user)
			withStdin(t, tc.stdin)

			err := StorePasswordFromStdin()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, err := keyring.Get(KeyringService, tc.user)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.wantStored {
				t.Errorf("stored %q, want %q", got, tc.wantStored)
			}
		})
	}
}

// TestStoreThenLoadRoundTrip is the store-password flow end to end: what
// the subcommand writes is what the server later reads.
func TestStoreThenLoadRoundTrip(t *testing.T) {
	keyring.MockInit()
	baseEnv(t, "claude")
	withStdin(t, "from-keyring\n")
	if err := StorePasswordFromStdin(); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := secret.Reveal(cfg.Password); got != "from-keyring" {
		t.Errorf("password = %q, want from-keyring", got)
	}
}

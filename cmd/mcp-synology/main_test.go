// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

// captureLog sends the standard logger to a buffer for the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	orig := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(orig) })
	return &buf
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"SYNOLOGY_BASE_URL", "SYNOLOGY_USERNAME", "SYNOLOGY_PASSWORD",
		"SYNOLOGY_PASSWORD_FILE", "SYNOLOGY_OTP", "SYNOLOGY_STATE_DIR",
		"SYNOLOGY_INSECURE_SKIP_VERIFY", "SYNOLOGY_ALLOW_WRITES",
	} {
		t.Setenv(k, "")
	}
}

func TestSubcommands(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
	}{
		{name: "version", args: []string{"version"}, wantCode: 0, wantOut: "mcp-synology " + Version},
		{name: "help", args: []string{"help"}, wantCode: 0, wantOut: "Password resolution order"},
		{name: "-h", args: []string{"-h"}, wantCode: 0, wantOut: "Usage:"},
		{name: "--help", args: []string{"--help"}, wantCode: 0, wantOut: "store-password"},
		{name: "unknown", args: []string{"serve"}, wantCode: 2, wantOut: `unknown subcommand: "serve"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if got := realMain(tc.args, &stderr); got != tc.wantCode {
				t.Errorf("exit code = %d, want %d", got, tc.wantCode)
			}
			if !strings.Contains(stderr.String(), tc.wantOut) {
				t.Errorf("stderr = %q, want it to contain %q", stderr.String(), tc.wantOut)
			}
		})
	}
}

func TestStorePasswordSubcommand(t *testing.T) {
	keyring.MockInit()
	logs := captureLog(t)
	clearEnv(t)

	// No username: refused before the keyring or stdin is touched.
	if got := realMain([]string{"store-password"}, &bytes.Buffer{}); got != 1 {
		t.Fatalf("exit code without username = %d, want 1", got)
	}
	if !strings.Contains(logs.String(), "SYNOLOGY_USERNAME must be set") {
		t.Errorf("log = %q, want the username error", logs.String())
	}

	t.Setenv("SYNOLOGY_USERNAME", "claude")
	p := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(p, []byte("s3cret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(p) // #nosec G304 -- test-owned temp file
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdin
	os.Stdin = f
	t.Cleanup(func() { os.Stdin = orig; _ = f.Close() })

	if got := realMain([]string{"store-password"}, &bytes.Buffer{}); got != 0 {
		t.Fatalf("exit code = %d, want 0; log: %s", got, logs.String())
	}
	if v, err := keyring.Get("mcp-synology", "claude"); err != nil || v != "s3cret" {
		t.Errorf("keyring = %q, %v; want s3cret", v, err)
	}
	if strings.Contains(logs.String(), "s3cret") {
		t.Errorf("log leaked the password: %s", logs.String())
	}
}

func TestServerExitsOnMissingConfig(t *testing.T) {
	logs := captureLog(t)
	clearEnv(t)
	if got := realMain(nil, &bytes.Buffer{}); got != 1 {
		t.Fatalf("exit code = %d, want 1", got)
	}
	if !strings.Contains(logs.String(), "SYNOLOGY_BASE_URL is required") {
		t.Errorf("log = %q, want the missing-URL error", logs.String())
	}
}

// TestServerExitsOnRejectedLogin runs the default server path against a
// fake DSM that rejects every login. The process must exit 1 and the log
// must not carry the password.
func TestServerExitsOnRejectedLogin(t *testing.T) {
	const password = "hunter2-raw"
	var sawLogin bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err == nil && r.Form.Get("passwd") == password {
			sawLogin = true
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":false,"error":{"code":400}}`))
	}))
	defer ts.Close()

	logs := captureLog(t)
	clearEnv(t)
	t.Setenv("SYNOLOGY_BASE_URL", ts.URL)
	t.Setenv("SYNOLOGY_USERNAME", "claude")
	t.Setenv("SYNOLOGY_PASSWORD", password)
	t.Setenv("SYNOLOGY_STATE_DIR", t.TempDir())

	if got := realMain(nil, &bytes.Buffer{}); got != 1 {
		t.Fatalf("exit code = %d, want 1; log: %s", got, logs.String())
	}
	if !sawLogin {
		t.Error("fake DSM never received the login request")
	}
	if !strings.Contains(logs.String(), "DSM login") {
		t.Errorf("log = %q, want a DSM login error", logs.String())
	}
	if strings.Contains(logs.String(), password) {
		t.Errorf("log leaked the password: %s", logs.String())
	}
}

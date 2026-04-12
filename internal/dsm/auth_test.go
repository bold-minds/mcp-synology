// SPDX-License-Identifier: MIT
package dsm

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestLoginPersistsDeviceTokenAndReusesIt(t *testing.T) {
	dir := t.TempDir()
	var lastBody string
	c, ts := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		lastBody = string(b)
		_, _ = io.WriteString(w, `{"success":true,"data":{"sid":"S1","did":"DID-ABC123"}}`)
	})
	defer ts.Close()
	c.stateDir = dir
	c.otpOnce = "123456"

	if err := c.Login(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.sid != "S1" {
		t.Errorf("sid = %q, want S1", c.sid)
	}
	if c.deviceToken != "DID-ABC123" {
		t.Errorf("device token not stored in-memory")
	}
	// Verify the credential was POSTed in the body, not left on the URL.
	if !strings.Contains(lastBody, "passwd=pw") {
		t.Errorf("password not in POST body: %q", lastBody)
	}
	if !strings.Contains(lastBody, "otp_code=123456") {
		t.Errorf("otp not in POST body: %q", lastBody)
	}
	// Device token file exists and has correct perms.
	fi, err := os.Stat(c.deviceTokenFile())
	if err != nil {
		t.Fatalf("device-token file missing: %v", err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("device-token file mode = %v, want 0600", fi.Mode().Perm())
	}

	// Second Login with no OTP should pick up the persisted device token.
	c.sid = ""
	c.deviceToken = ""
	c.otpOnce = ""
	if err := c.Login(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(lastBody, "device_id=DID-ABC123") {
		t.Errorf("device_id not submitted on second login: %q", lastBody)
	}
	if strings.Contains(lastBody, "otp_code=") {
		t.Errorf("otp_code resubmitted when device token was sufficient: %q", lastBody)
	}
}

func TestOTPIsConsumedOnce(t *testing.T) {
	var bodies []string
	c, ts := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		_, _ = io.WriteString(w, `{"success":true,"data":{"sid":"S","did":"D"}}`)
	})
	defer ts.Close()
	c.stateDir = t.TempDir()
	c.otpOnce = "999111"

	_ = c.Login(context.Background())
	_ = c.Login(context.Background())
	if !strings.Contains(bodies[0], "otp_code=999111") {
		t.Errorf("first login missing OTP: %q", bodies[0])
	}
	if strings.Contains(bodies[1], "otp_code=") {
		t.Errorf("second login reused OTP: %q", bodies[1])
	}
}

func TestLogoutClearsSID(t *testing.T) {
	c, ts := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"success":true,"data":{}}`)
	})
	defer ts.Close()
	c.sid = "ACTIVE"
	if err := c.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.sid != "" {
		t.Errorf("sid not cleared after Logout: %q", c.sid)
	}
}

func TestLogoutNoopWithoutSID(t *testing.T) {
	var called bool
	c, ts := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		called = true
		_, _ = io.WriteString(w, `{"success":true,"data":{}}`)
	})
	defer ts.Close()

	if err := c.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if called {
		t.Error("Logout should be a no-op when no SID is set")
	}
}

func TestDeviceTokenFilePerHost(t *testing.T) {
	// Two clients pointing at different hosts must use different files.
	u1, _ := url.Parse("https://nas-a.lan")
	u2, _ := url.Parse("https://nas-b.lan")
	c1, _ := New(Options{BaseURL: u1, Username: "u", Password: "p", StateDir: t.TempDir()})
	c2, _ := New(Options{BaseURL: u2, Username: "u", Password: "p", StateDir: c1.stateDir})
	if c1.deviceTokenFile() == c2.deviceTokenFile() {
		t.Error("device-token files must differ by host")
	}
}

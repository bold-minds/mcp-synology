// SPDX-License-Identifier: MIT
package dsm

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

// newTestClient wires a Client to a caller-supplied handler. Auto-populates
// the SID and username/password so Do() can attempt re-login.
func newTestClient(t *testing.T, h http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	ts := httptest.NewServer(h)
	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(Options{
		BaseURL:  u,
		Username: "claude",
		Password: "pw",
		StateDir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	// Replace the host-lock transport with a plain client pointed at the
	// httptest server.
	c.http = ts.Client()
	return c, ts
}

func TestDoPostsParamsInBodyNotQuery(t *testing.T) {
	var gotURL, gotBody string
	c, ts := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotURL = r.URL.String()
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		_, _ = io.WriteString(w, `{"success":true,"data":{}}`)
	})
	defer ts.Close()

	c.sid = "SID-XYZ"
	if _, err := c.Do(context.Background(), "SYNO.FileStation.List", "list", 2, url.Values{"folder_path": {"/video"}}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(gotURL, "folder_path=") {
		t.Errorf("params leaked into URL: %s", gotURL)
	}
	if strings.Contains(gotURL, "_sid=") {
		t.Errorf("SID leaked into URL: %s", gotURL)
	}
	if !strings.Contains(gotBody, "folder_path=%2Fvideo") {
		t.Errorf("body missing folder_path: %q", gotBody)
	}
	if !strings.Contains(gotBody, "_sid=SID-XYZ") {
		t.Errorf("body missing _sid: %q", gotBody)
	}
	if !strings.Contains(gotBody, "api=SYNO.FileStation.List") {
		t.Errorf("body missing api: %q", gotBody)
	}
}

func TestDoReturnsTypedErrorOnFailure(t *testing.T) {
	c, ts := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"success":false,"error":{"code":408}}`)
	})
	defer ts.Close()

	_, err := c.Do(context.Background(), "SYNO.FileStation.List", "list", 2, nil)
	var de *Error
	if !errors.As(err, &de) {
		t.Fatalf("expected *Error, got %T %v", err, err)
	}
	if de.Code != 408 {
		t.Errorf("code = %d, want 408", de.Code)
	}
	if !strings.Contains(de.Error(), "no such file") {
		t.Errorf("message not hydrated: %s", de.Error())
	}
}

func TestDoReLoginsOnSessionExpiredFromAnyAPI(t *testing.T) {
	var calls int32
	c, ts := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		b, _ := io.ReadAll(r.Body)
		body := string(b)
		switch {
		case strings.Contains(body, "method=login"):
			_, _ = io.WriteString(w, `{"success":true,"data":{"sid":"NEW-SID"}}`)
		case n == 1:
			// first real call: pretend session expired
			_, _ = io.WriteString(w, `{"success":false,"error":{"code":106}}`)
		default:
			_, _ = io.WriteString(w, `{"success":true,"data":{"ok":true}}`)
		}
	})
	defer ts.Close()
	c.sid = "STALE"

	if _, err := c.Do(context.Background(), "SYNO.FileStation.List", "list", 2, nil); err != nil {
		t.Fatalf("Do should have transparently re-logged in: %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Errorf("expected 3 calls (fail, login, retry), got %d", got)
	}
	if c.sid != "NEW-SID" {
		t.Errorf("sid not refreshed: %q", c.sid)
	}
}

func TestDoDoesNotRetryOnNonSessionError(t *testing.T) {
	var calls int32
	c, ts := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		_, _ = io.WriteString(w, `{"success":false,"error":{"code":408}}`)
	})
	defer ts.Close()
	c.sid = "SID"

	_, err := c.Do(context.Background(), "SYNO.FileStation.List", "list", 2, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("expected 1 call, got %d (client retried an error it shouldn't)", got)
	}
}

func TestDoSurfacesHTTPErrorStatus(t *testing.T) {
	c, ts := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(500)
		_, _ = io.WriteString(w, "internal error")
	})
	defer ts.Close()

	_, err := c.Do(context.Background(), "SYNO.Core.System", "info", 1, nil)
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("expected HTTP 500 error, got %v", err)
	}
}

func TestNewRequiresBaseURLAndCreds(t *testing.T) {
	u, _ := url.Parse("https://nas.lan")
	if _, err := New(Options{BaseURL: u}); err == nil {
		t.Error("expected error without creds")
	}
	if _, err := New(Options{Username: "u", Password: "p"}); err == nil {
		t.Error("expected error without BaseURL")
	}
}

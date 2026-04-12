// SPDX-License-Identifier: MIT
package dsm

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHostLockAllowsMatchingHost(t *testing.T) {
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	defer ts.Close()

	u, _ := ts.URL, ""
	_ = u

	srvURL := ts.Listener.Addr().String()
	host := strings.Split(srvURL, ":")[0]

	rt := &hostLock{allowed: host, next: ts.Client().Transport}
	c := &http.Client{Transport: rt}
	resp, err := c.Get(ts.URL)
	if err != nil {
		t.Fatalf("allowed host rejected: %v", err)
	}
	_ = resp.Body.Close()
}

func TestHostLockRefusesOtherHost(t *testing.T) {
	rt := &hostLock{allowed: "nas.lan", next: http.DefaultTransport}
	c := &http.Client{Transport: rt}
	_, err := c.Get("http://example.com/")
	if err == nil {
		t.Fatal("expected host-lock to refuse example.com")
	}
	if !strings.Contains(err.Error(), "host-lock") {
		t.Fatalf("wrong error: %v", err)
	}
}

func TestHostLockCaseInsensitive(t *testing.T) {
	rt := &hostLock{allowed: "nas.lan", next: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 204, Body: http.NoBody, Request: r}, nil
	})}
	c := &http.Client{Transport: rt}
	resp, err := c.Get("http://NAS.LAN:5001/webapi/entry.cgi")
	if err != nil {
		t.Fatalf("case-insensitive match failed: %v", err)
	}
	_ = resp.Body.Close()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

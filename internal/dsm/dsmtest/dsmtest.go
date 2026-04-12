// SPDX-License-Identifier: MIT
//
// Package dsmtest is a test-support helper that wires a *dsm.Client to a
// caller-supplied http.Handler. Used by the internal/dsm/api/* packages
// so they can assert outbound URL params without talking to a real DSM.

package dsmtest

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/bold-minds/mcp-synology/internal/dsm"
)

// NewClient returns a *dsm.Client pointed at ts and with a dummy SID so
// Do() does not attempt a login round-trip. Caller must ts.Close().
func NewClient(t *testing.T, ts *httptest.Server) *dsm.Client {
	t.Helper()
	u, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	c, err := dsm.New(dsm.Options{
		BaseURL:  u,
		Username: "test",
		Password: "test",
		StateDir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	dsm.SetTestHTTPClient(c, ts.Client())
	dsm.SetTestSID(c, "TEST-SID")
	return c
}

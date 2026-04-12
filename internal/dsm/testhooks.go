// SPDX-License-Identifier: MIT
//
// Test hooks exposed for the dsmtest support package. These are
// intentionally exported but named "ForTest" so any call site outside
// _test.go files is obvious in code review. The `internal/` import path
// already prevents out-of-tree use.

package dsm

import "net/http"

// SetTestHTTPClient replaces the client's HTTP transport. Test-only.
func SetTestHTTPClient(c *Client, h *http.Client) { c.http = h }

// SetTestSID presets the authenticated SID so Do() skips the login
// round-trip. Test-only.
func SetTestSID(c *Client, sid string) {
	c.authLock.Lock()
	c.sid = sid
	c.authLock.Unlock()
}

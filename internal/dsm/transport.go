// SPDX-License-Identifier: MIT
package dsm

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"strings"
)

// hostLock is an http.RoundTripper that refuses any request whose host
// does not match the configured DSM host. Defense-in-depth against a bug
// or a future tool that inadvertently builds an absolute URL.
type hostLock struct {
	allowed string // lowercase hostname, no port
	next    http.RoundTripper
}

func (h *hostLock) RoundTrip(req *http.Request) (*http.Response, error) {
	if !strings.EqualFold(req.URL.Hostname(), h.allowed) {
		return nil, fmt.Errorf("host-lock: refusing request to %q (allowed: %q)", req.URL.Hostname(), h.allowed)
	}
	return h.next.RoundTrip(req)
}

// buildTransport returns an *http.Transport with DSM-appropriate defaults.
// Self-signed LAN certs are common on DSM; insecureSkipVerify is an
// explicit opt-in only.
func buildTransport(insecureSkipVerify bool) *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	if insecureSkipVerify {
		t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // #nosec G402 -- opt-in for self-signed LAN certs
	} else {
		t.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	return t
}

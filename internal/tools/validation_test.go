// SPDX-License-Identifier: MIT
package tools

import (
	"strings"
	"testing"
)

func TestValidatePath(t *testing.T) {
	good := []string{"/", "/video", "/video/movies/foo.mkv"}
	for _, p := range good {
		if err := validatePath(p); err != nil {
			t.Errorf("validatePath(%q) unexpected error: %v", p, err)
		}
	}
	bad := []string{"", "video", "./foo", "C:\\x", "\x00", "/foo\x00"}
	for _, p := range bad {
		if err := validatePath(p); err == nil {
			t.Errorf("validatePath(%q) should have failed", p)
		}
	}
}

func TestValidateURIs(t *testing.T) {
	ok := []string{
		"http://example.com/x",
		"https://example.com/x",
		"HTTPS://EXAMPLE.COM/X",
		"ftp://host/path",
		"ftps://host/path",
		"magnet:?xt=urn:btih:abc",
	}
	for _, u := range ok {
		if err := validateURIs([]string{u}); err != nil {
			t.Errorf("validateURIs(%q): %v", u, err)
		}
	}
	bad := [][]string{
		nil,
		{},
		{""},
		{"   "},
		{"file:///etc/passwd"},
		{"javascript:alert(1)"},
		{"http://ok", "gopher://evil"},
	}
	for _, u := range bad {
		if err := validateURIs(u); err == nil {
			t.Errorf("validateURIs(%v) should have failed", u)
		}
	}
}

func TestValidateURIsErrorMessage(t *testing.T) {
	err := validateURIs([]string{"javascript:x"})
	if err == nil || !strings.Contains(err.Error(), "magnet") {
		t.Errorf("want helpful error mentioning allowed schemes, got: %v", err)
	}
}

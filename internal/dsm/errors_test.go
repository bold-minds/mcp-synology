// SPDX-License-Identifier: MIT
package dsm

import (
	"strings"
	"testing"
)

func TestSessionExpired(t *testing.T) {
	for _, code := range []int{105, 106, 107, 119} {
		if !SessionExpired(code) {
			t.Errorf("code %d should be session-expired", code)
		}
	}
	for _, code := range []int{0, 100, 200, 400, 403, 408} {
		if SessionExpired(code) {
			t.Errorf("code %d should NOT be session-expired", code)
		}
	}
}

func TestSanitizeScrubsCredentialParams(t *testing.T) {
	cases := []struct {
		in, mustNotContain string
	}{
		{"error at https://x/webapi?api=Auth&passwd=hunter2&format=sid", "hunter2"},
		{"otp_code=123456 failed", "123456"},
		{`{"_sid":"abc.def.ghi"}`, "abc.def.ghi"},
		{"device_id=DID-QWERTY-0123456789", "DID-QWERTY-0123456789"},
		{"Cookie: SynoToken=TOK_XYZ", "TOK_XYZ"},
		{"password=topsecret&next=1", "topsecret"},
	}
	for _, c := range cases {
		got := Sanitize(c.in)
		if strings.Contains(got, c.mustNotContain) {
			t.Errorf("Sanitize(%q) leaked %q: got %q", c.in, c.mustNotContain, got)
		}
		if !strings.Contains(got, "[REDACTED]") {
			t.Errorf("Sanitize(%q) missing redaction marker: got %q", c.in, got)
		}
	}
}

func TestSanitizeLeavesCleanStringsAlone(t *testing.T) {
	in := "DSM HTTP 500: internal error contacting /webapi/entry.cgi"
	if got := Sanitize(in); got != in {
		t.Errorf("Sanitize mangled clean input: %q -> %q", in, got)
	}
}

func TestErrorErrorString(t *testing.T) {
	e := &Error{API: "SYNO.API.Auth", Code: 403, Message: "2-factor authentication code required"}
	got := e.Error()
	if !strings.Contains(got, "403") || !strings.Contains(got, "2-factor") || !strings.Contains(got, "SYNO.API.Auth") {
		t.Errorf("Error.Error missing fields: %q", got)
	}
	bare := &Error{API: "SYNO.FileStation.List", Code: 999}
	if !strings.Contains(bare.Error(), "999") {
		t.Errorf("bare Error.Error missing code: %q", bare.Error())
	}
}

func TestDescribeErrorKnownAndUnknown(t *testing.T) {
	if got := describeError("SYNO.API.Auth", 403); !strings.Contains(got, "2-factor") {
		t.Errorf("describeError(Auth, 403) = %q", got)
	}
	if got := describeError("SYNO.FileStation.List", 408); !strings.Contains(got, "no such file") {
		t.Errorf("describeError(FS, 408) = %q", got)
	}
	if got := describeError("SYNO.API.Auth", 99999); got != "" {
		t.Errorf("unknown code should return empty, got %q", got)
	}
}

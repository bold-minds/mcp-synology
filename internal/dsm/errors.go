// SPDX-License-Identifier: MIT
package dsm

import (
	"fmt"
	"regexp"
)

// Error is a typed DSM API error. Code meaning is namespace-specific; the
// message (if present) is populated from the per-namespace code map.
type Error struct {
	API     string
	Code    int
	Message string
}

func (e *Error) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("DSM %s error %d: %s", e.API, e.Code, e.Message)
	}
	return fmt.Sprintf("DSM %s error %d", e.API, e.Code)
}

// SessionExpired reports whether a DSM Auth error means "your SID is
// stale; silently re-login and retry".
func SessionExpired(code int) bool {
	switch code {
	case 105, 106, 107, 119:
		return true
	}
	return false
}

var authErrors = map[int]string{
	400: "no such account or incorrect password",
	401: "account disabled",
	402: "permission denied",
	403: "2-factor authentication code required",
	404: "failed to authenticate 2-factor code",
	406: "OTP code enforced",
	407: "max tries reached",
	411: "account locked",
}

var fileStationErrors = map[int]string{
	400: "invalid parameter of file operation",
	401: "unknown error of file operation",
	403: "invalid user",
	407: "operation not permitted",
	408: "no such file or directory",
	411: "read-only file system",
	414: "file already exists",
	415: "disk quota exceeded",
	416: "no space left on device",
	417: "input/output error",
	418: "illegal name or path",
}

// describeError returns a human string for a DSM (api, code) pair, or "".
func describeError(api string, code int) string {
	switch api {
	case "SYNO.API.Auth":
		if m, ok := authErrors[code]; ok {
			return m
		}
	default:
		if m, ok := fileStationErrors[code]; ok {
			return m
		}
	}
	return ""
}

// secretFormRe matches credential-bearing query/form params (key=value).
var secretFormRe = regexp.MustCompile(
	`(?i)(passwd|password|otp_code|device_id|_sid|SynoToken)=[^&\s"']+`,
)

// secretJSONRe matches credential-bearing JSON fields ("key":"value"),
// tolerating whitespace between the colon and the value.
var secretJSONRe = regexp.MustCompile(
	`(?i)"(passwd|password|otp_code|device_id|_sid|SynoToken)"\s*:\s*"[^"]*"`,
)

// Sanitize scrubs known secret-bearing params from a string. Defense-in-
// depth; primary guarantee is that no code path formats these directly.
// Covers both form (key=value) and JSON ("key":"value") encodings.
func Sanitize(s string) string {
	s = secretFormRe.ReplaceAllStringFunc(s, func(m string) string {
		for i := range m {
			if m[i] == '=' {
				return m[:i+1] + "[REDACTED]"
			}
		}
		return "[REDACTED]"
	})
	s = secretJSONRe.ReplaceAllStringFunc(s, func(m string) string {
		for i := range m {
			if m[i] == ':' {
				return m[:i+1] + `"[REDACTED]"`
			}
		}
		return "[REDACTED]"
	})
	return s
}

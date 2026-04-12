// SPDX-License-Identifier: MIT
//
// Package secret wraps a credential string in a type whose standard
// formatting and serialization paths emit a placeholder. The raw value
// is reachable only via the package-private reveal() method called by
// trusted callers in the same package; external callers must use
// Reveal(s) which is deliberately exported with a lint-flagged name so
// that every call site is greppable and reviewable.
package secret

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const Placeholder = "[REDACTED]"

// Secret wraps a credential with redacting formatters.
type Secret struct{ raw string }

func New(s string) Secret                       { return Secret{raw: s} }
func (s Secret) IsZero() bool                   { return s.raw == "" }
func (s Secret) String() string                 { return Placeholder }
func (s Secret) GoString() string               { return Placeholder }
func (s Secret) Format(f fmt.State, _ rune)     { _, _ = io.WriteString(f, Placeholder) }
func (s Secret) MarshalJSON() ([]byte, error)   { return json.Marshal(Placeholder) }
func (s Secret) MarshalText() ([]byte, error)   { return []byte(Placeholder), nil }
func (s *Secret) UnmarshalJSON([]byte) error    { return errors.New("secret: refusing to unmarshal from untrusted JSON") }
func (s *Secret) UnmarshalText([]byte) error    { return errors.New("secret: refusing to unmarshal from untrusted text") }

// Reveal returns the raw value. Every call site is a potential leak
// vector — grep for `secret.Reveal(` in code review.
func Reveal(s Secret) string { return s.raw }

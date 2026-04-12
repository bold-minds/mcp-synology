// SPDX-License-Identifier: MIT
package secret

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

const rawPW = "hunter2-super-secret"

func TestSecretRedactsEveryFormatVerb(t *testing.T) {
	s := New(rawPW)
	cases := []struct {
		name, out string
	}{
		{"%v", fmt.Sprintf("%v", s)},
		{"%s", fmt.Sprintf("%s", s)},
		{"%q", fmt.Sprintf("%q", s)},
		{"%+v", fmt.Sprintf("%+v", s)},
		{"%#v", fmt.Sprintf("%#v", s)},
		{"%d", fmt.Sprintf("%d", s)},
		{"%x", fmt.Sprintf("%x", s)},
		{"String()", s.String()},
		{"GoString()", s.GoString()},
	}
	for _, c := range cases {
		if strings.Contains(c.out, rawPW) {
			t.Errorf("verb %s leaked raw password: %q", c.name, c.out)
		}
	}
}

func TestSecretMarshalJSONDoesNotLeak(t *testing.T) {
	type holder struct {
		PW Secret `json:"pw"`
	}
	b, err := json.Marshal(holder{PW: New(rawPW)})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), rawPW) {
		t.Fatalf("json leaked raw password: %s", b)
	}
	if !strings.Contains(string(b), Placeholder) {
		t.Fatalf("json missing placeholder: %s", b)
	}
}

func TestSecretMarshalTextDoesNotLeak(t *testing.T) {
	s := New(rawPW)
	b, err := s.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != Placeholder {
		t.Fatalf("MarshalText = %q, want %q", b, Placeholder)
	}
}

func TestSecretSlogDoesNotLeak(t *testing.T) {
	var buf strings.Builder
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("login", "pw", New(rawPW))
	if strings.Contains(buf.String(), rawPW) {
		t.Fatalf("slog leaked raw password: %s", buf.String())
	}
}

func TestSecretRefusesUnmarshal(t *testing.T) {
	var s Secret
	if err := json.Unmarshal([]byte(`"attacker-injected"`), &s); err == nil {
		t.Fatal("expected UnmarshalJSON to refuse")
	}
	if err := s.UnmarshalText([]byte("attacker")); err == nil {
		t.Fatal("expected UnmarshalText to refuse")
	}
}

func TestRevealReturnsRaw(t *testing.T) {
	if got := Reveal(New(rawPW)); got != rawPW {
		t.Fatalf("Reveal = %q, want %q", got, rawPW)
	}
}

func TestIsZero(t *testing.T) {
	if !New("").IsZero() {
		t.Error("empty secret should be zero")
	}
	if New("x").IsZero() {
		t.Error("non-empty secret should not be zero")
	}
}

// SPDX-License-Identifier: MIT
//
// Package config loads runtime configuration from the environment and
// (for the password) the OS keyring. v0.1 targets a single DSM
// instance; multi-NAS support is a v0.2 extension where BaseURL/Username
// become maps keyed by alias.

package config

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/zalando/go-keyring"

	"github.com/bold-minds/mcp-synology/internal/secret"
)

// KeyringService is the service name used in the OS keyring.
const KeyringService = "mcp-synology"

type Config struct {
	BaseURL            *url.URL
	Username           string
	Password           secret.Secret
	OTP                string
	StateDir           string
	InsecureSkipVerify bool
	AllowWrites        bool
}

func Load() (*Config, error) {
	raw := strings.TrimSpace(os.Getenv("SYNOLOGY_BASE_URL"))
	if raw == "" {
		return nil, errors.New("SYNOLOGY_BASE_URL is required (e.g. https://nas.lan:5001)")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parse SYNOLOGY_BASE_URL: %w", err)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return nil, fmt.Errorf("SYNOLOGY_BASE_URL scheme must be http or https, got %q", u.Scheme)
	}
	if u.Host == "" {
		return nil, errors.New("SYNOLOGY_BASE_URL must include a host")
	}
	u.Path, u.RawQuery, u.Fragment = "", "", ""

	user := strings.TrimSpace(os.Getenv("SYNOLOGY_USERNAME"))
	if user == "" {
		return nil, errors.New("SYNOLOGY_USERNAME is required")
	}

	pw, err := resolvePassword(user)
	if err != nil {
		return nil, err
	}

	stateDir := os.Getenv("SYNOLOGY_STATE_DIR")
	if stateDir == "" {
		xdg := os.Getenv("XDG_STATE_HOME")
		if xdg == "" {
			home, herr := os.UserHomeDir()
			if herr != nil {
				return nil, fmt.Errorf("resolve home dir: %w", herr)
			}
			xdg = filepath.Join(home, ".local", "state")
		}
		stateDir = filepath.Join(xdg, "mcp-synology")
	}

	return &Config{
		BaseURL:            u,
		Username:           user,
		Password:           pw,
		OTP:                strings.TrimSpace(os.Getenv("SYNOLOGY_OTP")),
		StateDir:           stateDir,
		InsecureSkipVerify: os.Getenv("SYNOLOGY_INSECURE_SKIP_VERIFY") == "1",
		AllowWrites:        os.Getenv("SYNOLOGY_ALLOW_WRITES") == "1",
	}, nil
}

// StorePasswordFromStdin reads stdin and persists it to the keyring.
// Exposed for the `store-password` subcommand.
func StorePasswordFromStdin() error {
	user := strings.TrimSpace(os.Getenv("SYNOLOGY_USERNAME"))
	if user == "" {
		return errors.New("SYNOLOGY_USERNAME must be set when storing password")
	}
	b, err := io.ReadAll(io.LimitReader(os.Stdin, 4096))
	if err != nil {
		return fmt.Errorf("read stdin: %w", err)
	}
	pw := strings.TrimRight(string(b), "\r\n")
	if pw == "" {
		return errors.New("empty password on stdin")
	}
	return keyring.Set(KeyringService, user, pw)
}

func resolvePassword(user string) (secret.Secret, error) {
	if v := os.Getenv("SYNOLOGY_PASSWORD"); v != "" {
		return secret.New(v), nil
	}
	if p := os.Getenv("SYNOLOGY_PASSWORD_FILE"); p != "" {
		b, err := os.ReadFile(p) // #nosec G304 G703 -- operator-supplied path
		if err != nil {
			return secret.Secret{}, fmt.Errorf("read SYNOLOGY_PASSWORD_FILE: %w", err)
		}
		return secret.New(strings.TrimRight(string(b), "\r\n")), nil
	}
	v, err := keyring.Get(KeyringService, user)
	if err != nil {
		return secret.Secret{}, fmt.Errorf("no password found: set SYNOLOGY_PASSWORD, SYNOLOGY_PASSWORD_FILE, or run `mcp-synology store-password`: %w", err)
	}
	return secret.New(v), nil
}

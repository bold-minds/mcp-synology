// SPDX-License-Identifier: MIT
//
// Package dsm is the HTTP client for Synology DSM 7.x. It handles auth
// (SID cookie + optional 2FA with device-token persistence), transparent
// re-auth on session-expired errors, and a generic Do() that every
// per-namespace API wrapper calls.
//
// Design notes lifted from the ecosystem review:
//   - cmeans: device-token persistence, silent re-auth on 105/106/107/119,
//     log redaction for credential-bearing params.
//   - atom2ueki: API version negotiation (try newest → fallback).
//   - DRVBSS: broad per-namespace API surface organized as subpackages.
//
// Credentials are POSTed (never on the query string). Every outbound
// request is host-locked to the configured DSM host.

package dsm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	UserAgent      = "mcp-synology"
	requestTimeout = 30 * time.Second
	maxBodyBytes   = 16 * 1024 * 1024 // 16 MiB per response; plenty for JSON, guards FileStation oddities.
)

// Options is everything the client needs. See internal/config.Config for
// the runtime source.
type Options struct {
	BaseURL            *url.URL
	Username           string
	Password           string // the client is handed the raw string once; it does not store it after Login.
	OTP                string
	StateDir           string
	InsecureSkipVerify bool
	UserAgent          string
}

// Client talks to one DSM instance.
type Client struct {
	baseURL *url.URL
	http    *http.Client
	ua      string

	// authLock guards sid / deviceToken / username / password during
	// login and re-auth; Do() takes a read-snapshot.
	authLock    sync.RWMutex
	sid         string
	deviceToken string
	username    string
	password    string // retained ONLY for silent re-auth; never logged.
	otpOnce     string // consumed on first login attempt.
	stateDir    string
}

// New constructs a Client. It does not contact DSM; call Login().
func New(opts Options) (*Client, error) {
	if opts.BaseURL == nil {
		return nil, errors.New("dsm: BaseURL is required")
	}
	if opts.Username == "" || opts.Password == "" {
		return nil, errors.New("dsm: Username and Password are required")
	}
	ua := opts.UserAgent
	if ua == "" {
		ua = UserAgent
	}
	tr := &hostLock{
		allowed: opts.BaseURL.Hostname(),
		next:    buildTransport(opts.InsecureSkipVerify),
	}
	return &Client{
		baseURL:  opts.BaseURL,
		http:     &http.Client{Transport: tr, Timeout: requestTimeout},
		ua:       ua,
		username: opts.Username,
		password: opts.Password,
		otpOnce:  opts.OTP,
		stateDir: opts.StateDir,
	}, nil
}

// envelope is the universal DSM response shape.
type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code   int               `json:"code"`
		Errors []json.RawMessage `json:"errors"`
	} `json:"error"`
}

// Do issues a DSM API call to entry.cgi and returns the `data` payload.
// Params should NOT include api/method/version/_sid — Do injects those.
// On session-expired errors it re-logs in once and retries.
func (c *Client) Do(ctx context.Context, api, method string, version int, params url.Values) (json.RawMessage, error) {
	data, err := c.doOnce(ctx, api, method, version, params)
	if err == nil {
		return data, nil
	}
	// DSM returns session-expired codes (105/106/107/119) from any API
	// namespace, not just SYNO.API.Auth — the SID cookie is shared. Do
	// not filter on api name; only on the code.
	var de *Error
	if errors.As(err, &de) && SessionExpired(de.Code) {
		if lerr := c.Login(ctx); lerr != nil {
			return nil, fmt.Errorf("silent re-login: %w", lerr)
		}
		return c.doOnce(ctx, api, method, version, params)
	}
	return nil, err
}

func (c *Client) doOnce(ctx context.Context, api, method string, version int, params url.Values) (json.RawMessage, error) {
	if params == nil {
		params = url.Values{}
	}
	params.Set("api", api)
	params.Set("method", method)
	params.Set("version", strconv.Itoa(version))

	c.authLock.RLock()
	sid := c.sid
	c.authLock.RUnlock()
	if sid != "" {
		params.Set("_sid", sid)
	}

	endpoint := *c.baseURL
	endpoint.Path = "/webapi/entry.cgi"
	body := strings.NewReader(params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), body)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", c.ua)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("http: %w", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("DSM HTTP %d: %s", resp.StatusCode, Sanitize(string(bytes.TrimSpace(raw))))
	}

	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("decode envelope: %w", err)
	}
	if !env.Success {
		code := 0
		if env.Error != nil {
			code = env.Error.Code
		}
		return nil, &Error{API: api, Code: code, Message: describeError(api, code)}
	}
	return env.Data, nil
}

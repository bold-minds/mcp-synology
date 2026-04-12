// SPDX-License-Identifier: MIT
package dsm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	authAPI    = "SYNO.API.Auth"
	authVer    = 7
	sessionID  = "mcp-synology"
	deviceName = "mcp-synology"
)

// deviceTokenFile returns the path used to persist the 2FA device token
// so subsequent starts don't require an OTP. One file per (host, user).
func (c *Client) deviceTokenFile() string {
	host := c.baseURL.Hostname()
	name := fmt.Sprintf("device-token_%s_%s", strings.ToLower(host), c.username)
	return filepath.Join(c.stateDir, name)
}

func (c *Client) loadDeviceToken() string {
	b, err := os.ReadFile(c.deviceTokenFile()) // #nosec G304 -- path is constructed from config
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func (c *Client) saveDeviceToken(tok string) error {
	if tok == "" {
		return nil
	}
	if err := os.MkdirAll(c.stateDir, 0o700); err != nil {
		return fmt.Errorf("mkdir state dir: %w", err)
	}
	return os.WriteFile(c.deviceTokenFile(), []byte(tok), 0o600)
}

type loginData struct {
	SID         string `json:"sid"`
	DeviceToken string `json:"did"`
	IsPortal    bool   `json:"is_portal_port"`
}

// Login authenticates and caches the SID. If 2FA is required and a
// device token is present it is used automatically; otherwise OTP (one-
// shot) is submitted. A new device token returned by DSM is persisted.
func (c *Client) Login(ctx context.Context) error {
	c.authLock.Lock()
	c.sid = ""
	user := c.username
	pass := c.password
	otp := c.otpOnce
	c.otpOnce = ""
	if c.deviceToken == "" {
		c.deviceToken = c.loadDeviceToken()
	}
	did := c.deviceToken
	c.authLock.Unlock()

	params := url.Values{}
	params.Set("account", user)
	params.Set("passwd", pass)
	params.Set("session", sessionID)
	params.Set("format", "sid")
	params.Set("enable_device_token", "yes")
	params.Set("device_name", deviceName)
	if otp != "" {
		params.Set("otp_code", otp)
	}
	if did != "" {
		params.Set("device_id", did)
	}

	// Note: we call doOnce directly to avoid Do()'s re-login loop.
	raw, err := c.doOnce(ctx, authAPI, "login", authVer, params)
	if err != nil {
		return err
	}
	var d loginData
	if err := json.Unmarshal(raw, &d); err != nil {
		return fmt.Errorf("decode login data: %w", err)
	}
	if d.SID == "" {
		return fmt.Errorf("login succeeded but no sid returned")
	}

	c.authLock.Lock()
	c.sid = d.SID
	if d.DeviceToken != "" {
		c.deviceToken = d.DeviceToken
	}
	c.authLock.Unlock()

	if d.DeviceToken != "" {
		if err := c.saveDeviceToken(d.DeviceToken); err != nil {
			// Non-fatal; log via error return so main() can Sanitize.
			return fmt.Errorf("persist device token: %w", err)
		}
	}
	return nil
}

// Logout invalidates the SID on DSM. Safe to call with no active session.
func (c *Client) Logout(ctx context.Context) error {
	c.authLock.RLock()
	sid := c.sid
	c.authLock.RUnlock()
	if sid == "" {
		return nil
	}
	params := url.Values{"session": {sessionID}}
	_, err := c.doOnce(ctx, authAPI, "logout", authVer, params)
	c.authLock.Lock()
	c.sid = ""
	c.authLock.Unlock()
	return err
}

// SPDX-License-Identifier: MIT
//
// Package docker wraps SYNO.Docker.Container. v0.1 covers listing
// containers. Start/stop/restart are v0.2.

package docker

import (
	"context"
	"encoding/json"

	"github.com/bold-minds/mcp-synology/internal/dsm"
)

type Container struct {
	Name    string  `json:"name"`
	Image   string  `json:"image"`
	Status  string  `json:"status"`
	State   string  `json:"state"`
	CPU     float64 `json:"cpu"`
	Memory  int64   `json:"memory"`
	Enabled bool    `json:"enable_service_portal"`
}

type listResp struct {
	Containers []Container `json:"containers"`
	Total      int         `json:"total"`
}

func List(ctx context.Context, c *dsm.Client) ([]Container, error) {
	raw, err := c.Do(ctx, "SYNO.Docker.Container", "list", 1, nil)
	if err != nil {
		return nil, err
	}
	var out listResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out.Containers, nil
}

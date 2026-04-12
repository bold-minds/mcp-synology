// SPDX-License-Identifier: MIT
//
// Package downloadstation wraps SYNO.DownloadStation.Task. v0.1 covers
// listing, creating (URL or magnet), pause/resume, and delete. Torrent
// file upload is a v0.2 extension — it needs multipart which the current
// Do() path doesn't emit.

package downloadstation

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/bold-minds/mcp-synology/internal/dsm"
)

type Task struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Username    string `json:"username"`
	Title       string `json:"title"`
	Size        int64  `json:"size"`
	Status      string `json:"status"`
	StatusExtra struct {
		ErrorDetail string `json:"error_detail,omitempty"`
	} `json:"status_extra"`
}

type listResp struct {
	Total  int    `json:"total"`
	Offset int    `json:"offset"`
	Tasks  []Task `json:"tasks"`
}

// List returns download tasks visible to the authenticated user.
func List(ctx context.Context, c *dsm.Client) ([]Task, error) {
	params := url.Values{}
	params.Set("additional", "detail,transfer")
	raw, err := c.Do(ctx, "SYNO.DownloadStation.Task", "list", 1, params)
	if err != nil {
		return nil, err
	}
	var out listResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out.Tasks, nil
}

// Create queues one or more downloads by URI (http(s), magnet, ftp). DSM
// accepts a comma-separated list. destination is optional and must be a
// DSM share-relative path (e.g. "video/incoming").
func Create(ctx context.Context, c *dsm.Client, uris []string, destination string) error {
	if len(uris) == 0 {
		return &dsm.Error{API: "SYNO.DownloadStation.Task", Code: 400, Message: "at least one URI is required"}
	}
	params := url.Values{}
	params.Set("uri", strings.Join(uris, ","))
	if destination != "" {
		params.Set("destination", destination)
	}
	_, err := c.Do(ctx, "SYNO.DownloadStation.Task", "create", 1, params)
	return err
}

// Pause suspends one or more task IDs.
func Pause(ctx context.Context, c *dsm.Client, ids []string) error {
	return mutateIDs(ctx, c, "pause", ids)
}

// Resume resumes one or more task IDs.
func Resume(ctx context.Context, c *dsm.Client, ids []string) error {
	return mutateIDs(ctx, c, "resume", ids)
}

// Delete removes one or more task IDs. forceComplete=true tells DSM to
// treat the task as completed rather than cancelled.
func Delete(ctx context.Context, c *dsm.Client, ids []string, forceComplete bool) error {
	if len(ids) == 0 {
		return &dsm.Error{API: "SYNO.DownloadStation.Task", Code: 400, Message: "at least one task id is required"}
	}
	params := url.Values{}
	params.Set("id", strings.Join(ids, ","))
	if forceComplete {
		params.Set("force_complete", "true")
	}
	_, err := c.Do(ctx, "SYNO.DownloadStation.Task", "delete", 1, params)
	return err
}

func mutateIDs(ctx context.Context, c *dsm.Client, method string, ids []string) error {
	if len(ids) == 0 {
		return &dsm.Error{API: "SYNO.DownloadStation.Task", Code: 400, Message: "at least one task id is required"}
	}
	params := url.Values{}
	params.Set("id", strings.Join(ids, ","))
	_, err := c.Do(ctx, "SYNO.DownloadStation.Task", method, 1, params)
	return err
}

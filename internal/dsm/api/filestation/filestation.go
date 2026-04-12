// SPDX-License-Identifier: MIT
//
// Package filestation wraps SYNO.FileStation.* endpoints. v0.1 covers
// List (shares + folder contents), GetInfo (stat), and the three
// write primitives (CreateFolder, Delete, Rename).

package filestation

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"github.com/bold-minds/mcp-synology/internal/dsm"
)

// File is the common FileStation record shape. Additional fields exist
// (owner, time, perm, …); add as tools need them.
type File struct {
	Path  string `json:"path"`
	Name  string `json:"name"`
	IsDir bool   `json:"isdir"`
	Type  string `json:"type,omitempty"`
}

type listResp struct {
	Total  int    `json:"total"`
	Offset int    `json:"offset"`
	Files  []File `json:"files"`
	Shares []File `json:"shares"`
}

// ListShares returns all shared folders visible to the current user.
func ListShares(ctx context.Context, c *dsm.Client) ([]File, error) {
	params := url.Values{}
	params.Set("limit", "1000")
	raw, err := c.Do(ctx, "SYNO.FileStation.List", "list_share", 2, params)
	if err != nil {
		return nil, err
	}
	var out listResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out.Shares, nil
}

// ListFolder lists entries directly under path. Paths are DSM-style and
// must start with `/` (e.g. `/video/movies`).
func ListFolder(ctx context.Context, c *dsm.Client, path string, offset, limit int) ([]File, int, error) {
	if !strings.HasPrefix(path, "/") {
		return nil, 0, &dsm.Error{API: "SYNO.FileStation.List", Code: 418, Message: "path must start with /"}
	}
	params := url.Values{}
	params.Set("folder_path", path)
	if offset > 0 {
		params.Set("offset", strconv.Itoa(offset))
	}
	if limit <= 0 {
		limit = 200
	}
	params.Set("limit", strconv.Itoa(limit))
	raw, err := c.Do(ctx, "SYNO.FileStation.List", "list", 2, params)
	if err != nil {
		return nil, 0, err
	}
	var out listResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, 0, err
	}
	return out.Files, out.Total, nil
}

// Stat returns info for a single file or folder.
func Stat(ctx context.Context, c *dsm.Client, path string) (*File, error) {
	params := url.Values{}
	params.Set("path", path)
	raw, err := c.Do(ctx, "SYNO.FileStation.List", "getinfo", 2, params)
	if err != nil {
		return nil, err
	}
	var out struct {
		Files []File `json:"files"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	if len(out.Files) == 0 {
		return nil, &dsm.Error{API: "SYNO.FileStation.List", Code: 408, Message: "no such file or directory"}
	}
	return &out.Files[0], nil
}

// CreateFolder creates folder `name` under parent path `at`. Write op.
func CreateFolder(ctx context.Context, c *dsm.Client, at, name string) error {
	params := url.Values{}
	params.Set("folder_path", at)
	params.Set("name", name)
	_, err := c.Do(ctx, "SYNO.FileStation.CreateFolder", "create", 2, params)
	return err
}

// Delete issues a synchronous delete of path. Write op.
func Delete(ctx context.Context, c *dsm.Client, path string) error {
	params := url.Values{}
	params.Set("path", path)
	_, err := c.Do(ctx, "SYNO.FileStation.Delete", "delete", 2, params)
	return err
}

// Rename renames path to newName (same parent). Write op.
func Rename(ctx context.Context, c *dsm.Client, path, newName string) error {
	params := url.Values{}
	params.Set("path", path)
	params.Set("name", newName)
	_, err := c.Do(ctx, "SYNO.FileStation.Rename", "rename", 2, params)
	return err
}

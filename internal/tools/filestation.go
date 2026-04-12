// SPDX-License-Identifier: MIT
package tools

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bold-minds/mcp-synology/internal/dsm"
	"github.com/bold-minds/mcp-synology/internal/dsm/api/filestation"
)

type ListSharesArgs struct{}

type ListSharesResult struct {
	Shares []filestation.File `json:"shares"`
}

type ListFolderArgs struct {
	Path   string `json:"path" jsonschema:"required,description=Absolute DSM path starting with /, e.g. /video/movies"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty" jsonschema:"description=Max entries to return (default 200, hard cap 1000)"`
}

type ListFolderResult struct {
	Path  string             `json:"path"`
	Total int                `json:"total"`
	Files []filestation.File `json:"files"`
}

type StatArgs struct {
	Path string `json:"path" jsonschema:"required"`
}

func validatePath(p string) error {
	if !strings.HasPrefix(p, "/") {
		return errors.New("path must start with /")
	}
	if strings.Contains(p, "\x00") {
		return errors.New("path must not contain NUL")
	}
	return nil
}

func registerFileStationReads(server *mcp.Server, c *dsm.Client, ro *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "filestation_list_shares",
		Title:       "List DSM shared folders",
		Description: "List all shared folders visible to the authenticated DSM user. Calls SYNO.FileStation.List#list_share.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ ListSharesArgs) (*mcp.CallToolResult, ListSharesResult, error) {
		shares, err := filestation.ListShares(ctx, c)
		if err != nil {
			return nil, ListSharesResult{}, err
		}
		return nil, ListSharesResult{Shares: shares}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "filestation_list_folder",
		Title:       "List folder contents",
		Description: "List entries directly under an absolute DSM path. Supports offset/limit for paging.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args ListFolderArgs) (*mcp.CallToolResult, ListFolderResult, error) {
		if err := validatePath(args.Path); err != nil {
			return nil, ListFolderResult{}, err
		}
		if args.Limit > 1000 {
			args.Limit = 1000
		}
		files, total, err := filestation.ListFolder(ctx, c, args.Path, args.Offset, args.Limit)
		if err != nil {
			return nil, ListFolderResult{}, err
		}
		return nil, ListFolderResult{Path: args.Path, Total: total, Files: files}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "filestation_stat",
		Title:       "Stat a file or folder",
		Description: "Return metadata for a single DSM path. Calls SYNO.FileStation.List#getinfo.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args StatArgs) (*mcp.CallToolResult, filestation.File, error) {
		if err := validatePath(args.Path); err != nil {
			return nil, filestation.File{}, err
		}
		f, err := filestation.Stat(ctx, c, args.Path)
		if err != nil {
			return nil, filestation.File{}, err
		}
		return nil, *f, nil
	})
	_ = dsm.Sanitize // keep the dsm import in use if this file gets trimmed later
}

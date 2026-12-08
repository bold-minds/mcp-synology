// SPDX-License-Identifier: MIT
package tools

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bold-minds/mcp-synology/internal/dsm"
	"github.com/bold-minds/mcp-synology/internal/dsm/api/downloadstation"
)

type ListDownloadsArgs struct{}

type ListDownloadsResult struct {
	Tasks []downloadstation.Task `json:"tasks"`
}

type CreateDownloadArgs struct {
	URIs        []string `json:"uris" jsonschema:"required,description=One or more http(s)/ftp/magnet URIs"`
	Destination string   `json:"destination,omitempty" jsonschema:"description=DSM share-relative path, e.g. 'video/incoming'"`
}

type TaskIDsArgs struct {
	IDs []string `json:"ids" jsonschema:"required,description=Task IDs from downloads_list"`
}

type DeleteDownloadsArgs struct {
	IDs           []string `json:"ids" jsonschema:"required"`
	ForceComplete bool     `json:"force_complete,omitempty" jsonschema:"description=Treat as completed rather than cancelled"`
	Confirm       bool     `json:"confirm" jsonschema:"required,description=Must be true; guards against accidental LLM calls"`
}

type BulkResult struct {
	OK    bool     `json:"ok"`
	IDs   []string `json:"ids,omitempty"`
	Count int      `json:"count"`
}

func registerDownloadStationReads(server *mcp.Server, c *dsm.Client, ro *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "downloads_list",
		Title:       "List DownloadStation tasks",
		Description: "List current DownloadStation tasks (active, paused, errored, finished) visible to the authenticated user.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ ListDownloadsArgs) (*mcp.CallToolResult, ListDownloadsResult, error) {
		tasks, err := downloadstation.List(ctx, c)
		if err != nil {
			return nil, ListDownloadsResult{}, err
		}
		return nil, ListDownloadsResult{Tasks: tasks}, nil
	})
}

func registerDownloadStationWrites(server *mcp.Server, c *dsm.Client, rw *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "downloads_create",
		Title:       "Queue a download",
		Description: "Queue one or more downloads from http(s)/ftp/magnet URIs. Requires SYNOLOGY_ALLOW_WRITES=1.",
		Annotations: rw,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args CreateDownloadArgs) (*mcp.CallToolResult, BulkResult, error) {
		if err := validateURIs(args.URIs); err != nil {
			return nil, BulkResult{}, err
		}
		if err := downloadstation.Create(ctx, c, args.URIs, args.Destination); err != nil {
			return nil, BulkResult{}, err
		}
		return nil, BulkResult{OK: true, Count: len(args.URIs)}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "downloads_pause",
		Title:       "Pause downloads",
		Description: "Pause one or more DownloadStation tasks by ID.",
		Annotations: rw,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args TaskIDsArgs) (*mcp.CallToolResult, BulkResult, error) {
		if len(args.IDs) == 0 {
			return nil, BulkResult{}, errors.New("ids is required")
		}
		if err := downloadstation.Pause(ctx, c, args.IDs); err != nil {
			return nil, BulkResult{}, err
		}
		return nil, BulkResult{OK: true, IDs: args.IDs, Count: len(args.IDs)}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "downloads_resume",
		Title:       "Resume downloads",
		Description: "Resume one or more paused DownloadStation tasks by ID.",
		Annotations: rw,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args TaskIDsArgs) (*mcp.CallToolResult, BulkResult, error) {
		if len(args.IDs) == 0 {
			return nil, BulkResult{}, errors.New("ids is required")
		}
		if err := downloadstation.Resume(ctx, c, args.IDs); err != nil {
			return nil, BulkResult{}, err
		}
		return nil, BulkResult{OK: true, IDs: args.IDs, Count: len(args.IDs)}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "downloads_delete",
		Title:       "Delete downloads",
		Description: "Delete one or more DownloadStation tasks by ID. Requires confirm=true.",
		Annotations: rw,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args DeleteDownloadsArgs) (*mcp.CallToolResult, BulkResult, error) {
		if len(args.IDs) == 0 {
			return nil, BulkResult{}, errors.New("ids is required")
		}
		if !args.Confirm {
			return nil, BulkResult{}, errors.New("delete refused: confirm must be true")
		}
		if err := downloadstation.Delete(ctx, c, args.IDs, args.ForceComplete); err != nil {
			return nil, BulkResult{}, err
		}
		return nil, BulkResult{OK: true, IDs: args.IDs, Count: len(args.IDs)}, nil
	})
}

// validateURIs rejects obviously bad inputs before burning an API call.
func validateURIs(uris []string) error {
	if len(uris) == 0 {
		return errors.New("uris is required")
	}
	for _, u := range uris {
		u = strings.TrimSpace(u)
		if u == "" {
			return errors.New("empty URI in list")
		}
		lower := strings.ToLower(u)
		switch {
		case strings.HasPrefix(lower, "http://"),
			strings.HasPrefix(lower, "https://"),
			strings.HasPrefix(lower, "ftp://"),
			strings.HasPrefix(lower, "ftps://"),
			strings.HasPrefix(lower, "magnet:"):
			// ok
		default:
			return errors.New("URI must start with http://, https://, ftp://, ftps:// or magnet")
		}
	}
	return nil
}

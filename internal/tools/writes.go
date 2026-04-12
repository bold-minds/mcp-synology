// SPDX-License-Identifier: MIT
//
// Write-tool registrations. Only wired up when SYNOLOGY_ALLOW_WRITES=1
// so they are absent from tools/list in the read-only default posture.

package tools

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bold-minds/mcp-synology/internal/dsm"
	"github.com/bold-minds/mcp-synology/internal/dsm/api/filestation"
)

type CreateFolderArgs struct {
	ParentPath string `json:"parent_path" jsonschema:"required,description=Absolute DSM path under which to create"`
	Name       string `json:"name" jsonschema:"required,description=New folder name (no slashes)"`
}

type DeleteArgs struct {
	Path    string `json:"path" jsonschema:"required"`
	Confirm bool   `json:"confirm" jsonschema:"required,description=Must be true; guards against accidental LLM calls"`
}

type RenameArgs struct {
	Path    string `json:"path" jsonschema:"required"`
	NewName string `json:"new_name" jsonschema:"required"`
}

type OKResult struct {
	OK   bool   `json:"ok"`
	Path string `json:"path,omitempty"`
}

func registerFileStationWrites(server *mcp.Server, c *dsm.Client, rw *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "filestation_create_folder",
		Title:       "Create DSM folder",
		Description: "Create a new folder under an existing DSM path. Requires SYNOLOGY_ALLOW_WRITES=1.",
		Annotations: rw,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args CreateFolderArgs) (*mcp.CallToolResult, OKResult, error) {
		if err := validatePath(args.ParentPath); err != nil {
			return nil, OKResult{}, err
		}
		if args.Name == "" {
			return nil, OKResult{}, errors.New("name is required")
		}
		if err := filestation.CreateFolder(ctx, c, args.ParentPath, args.Name); err != nil {
			return nil, OKResult{}, err
		}
		return nil, OKResult{OK: true, Path: args.ParentPath + "/" + args.Name}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "filestation_delete",
		Title:       "Delete DSM path",
		Description: "Delete a file or folder at an absolute DSM path. Requires confirm=true and SYNOLOGY_ALLOW_WRITES=1.",
		Annotations: rw,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args DeleteArgs) (*mcp.CallToolResult, OKResult, error) {
		if err := validatePath(args.Path); err != nil {
			return nil, OKResult{}, err
		}
		if !args.Confirm {
			return nil, OKResult{}, errors.New("delete refused: confirm must be true")
		}
		if err := filestation.Delete(ctx, c, args.Path); err != nil {
			return nil, OKResult{}, err
		}
		return nil, OKResult{OK: true, Path: args.Path}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "filestation_rename",
		Title:       "Rename DSM path",
		Description: "Rename a file or folder in place. Requires SYNOLOGY_ALLOW_WRITES=1.",
		Annotations: rw,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, args RenameArgs) (*mcp.CallToolResult, OKResult, error) {
		if err := validatePath(args.Path); err != nil {
			return nil, OKResult{}, err
		}
		if args.NewName == "" {
			return nil, OKResult{}, errors.New("new_name is required")
		}
		if err := filestation.Rename(ctx, c, args.Path, args.NewName); err != nil {
			return nil, OKResult{}, err
		}
		return nil, OKResult{OK: true, Path: args.Path}, nil
	})
	_ = dsm.Sanitize
}

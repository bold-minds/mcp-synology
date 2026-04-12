// SPDX-License-Identifier: MIT
//
// Admin-adjacent read tools: shares and users. Both call SYNO.Core.*
// endpoints that typically require an administrator DSM account. Keep
// them read-only in v0.1 — user/share mutation is a bigger blast radius
// and deserves its own review pass.

package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bold-minds/mcp-synology/internal/dsm"
	"github.com/bold-minds/mcp-synology/internal/dsm/api/core"
)

type ListSharesAdminResult struct {
	Shares []core.Share `json:"shares"`
}

type ListUsersResult struct {
	Users []core.User `json:"users"`
}

func registerShareReads(server *mcp.Server, c *dsm.Client, ro *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "synology_list_shares_admin",
		Title:       "List shares (admin view)",
		Description: "List configured DSM shared folders with volume path, recycle bin setting, and encryption state. Requires an admin DSM account. For the user-visible FileStation view use filestation_list_shares.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyArgs) (*mcp.CallToolResult, ListSharesAdminResult, error) {
		shares, err := core.ListShares(ctx, c)
		if err != nil {
			return nil, ListSharesAdminResult{}, err
		}
		return nil, ListSharesAdminResult{Shares: shares}, nil
	})
}

func registerUserReads(server *mcp.Server, c *dsm.Client, ro *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "synology_list_users",
		Title:       "List DSM users",
		Description: "List configured DSM user accounts (name, uid, email, full name, expiry). Requires an admin DSM account.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyArgs) (*mcp.CallToolResult, ListUsersResult, error) {
		users, err := core.ListUsers(ctx, c)
		if err != nil {
			return nil, ListUsersResult{}, err
		}
		return nil, ListUsersResult{Users: users}, nil
	})
}

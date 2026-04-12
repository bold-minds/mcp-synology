// SPDX-License-Identifier: MIT
//
// Package tools registers MCP tools backed by internal/dsm. Read tools
// are always on; write tools are registered only when allowWrites=true,
// matching mcp-ynab's posture (writes absent from tools/list when
// disabled).

package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bold-minds/mcp-synology/internal/dsm"
)

// Register wires every tool this server exposes onto server.
func Register(server *mcp.Server, c *dsm.Client, allowWrites bool) {
	ro := &mcp.ToolAnnotations{ReadOnlyHint: true}
	rw := &mcp.ToolAnnotations{ReadOnlyHint: false}

	registerSystem(server, c, ro)
	registerFileStationReads(server, c, ro)
	registerDownloadStationReads(server, c, ro)
	registerShareReads(server, c, ro)
	registerUserReads(server, c, ro)
	registerBackupReads(server, c, ro)
	registerDockerReads(server, c, ro)
	if allowWrites {
		registerFileStationWrites(server, c, rw)
		registerDownloadStationWrites(server, c, rw)
	}
}

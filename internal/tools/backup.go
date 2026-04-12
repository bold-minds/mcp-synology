// SPDX-License-Identifier: MIT
package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bold-minds/mcp-synology/internal/dsm"
	"github.com/bold-minds/mcp-synology/internal/dsm/api/docker"
	"github.com/bold-minds/mcp-synology/internal/dsm/api/hyperbackup"
)

type ListBackupsResult struct {
	Tasks []hyperbackup.Task `json:"tasks"`
}

type ListContainersResult struct {
	Containers []docker.Container `json:"containers"`
}

func registerBackupReads(server *mcp.Server, c *dsm.Client, ro *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "backup_list_tasks",
		Title:       "List HyperBackup tasks",
		Description: "List configured HyperBackup tasks with last-run state and result — use to answer 'did backups succeed?'.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyArgs) (*mcp.CallToolResult, ListBackupsResult, error) {
		tasks, err := hyperbackup.List(ctx, c)
		if err != nil {
			return nil, ListBackupsResult{}, err
		}
		return nil, ListBackupsResult{Tasks: tasks}, nil
	})
}

func registerDockerReads(server *mcp.Server, c *dsm.Client, ro *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "docker_list_containers",
		Title:       "List Docker / Container Manager containers",
		Description: "List containers known to Container Manager with name, image, state, and current CPU/memory.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyArgs) (*mcp.CallToolResult, ListContainersResult, error) {
		cs, err := docker.List(ctx, c)
		if err != nil {
			return nil, ListContainersResult{}, err
		}
		return nil, ListContainersResult{Containers: cs}, nil
	})
}

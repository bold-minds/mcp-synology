// SPDX-License-Identifier: MIT
package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bold-minds/mcp-synology/internal/dsm"
	"github.com/bold-minds/mcp-synology/internal/dsm/api/core"
)

type EmptyArgs struct{}

type SystemInfoResult struct {
	Model        string `json:"model"`
	Serial       string `json:"serial"`
	FirmwareVer  string `json:"firmware_version"`
	FirmwareDate string `json:"firmware_date"`
	Hostname     string `json:"hostname"`
	UpTime       string `json:"uptime"`
	CPUFamily    string `json:"cpu_family"`
	CPUCores     string `json:"cpu_cores"`
	RAMSizeMB    int    `json:"ram_mb"`
	SystemTempC  int    `json:"system_temp_c"`
	TimeZone     string `json:"time_zone,omitempty"`
}

type UtilizationResult struct {
	CPUPercent    int `json:"cpu_percent"`
	MemoryPercent int `json:"memory_percent"`
	MemoryTotalKB int `json:"memory_total_kb"`
	MemoryAvailKB int `json:"memory_avail_kb"`
}

func registerSystem(server *mcp.Server, c *dsm.Client, ro *mcp.ToolAnnotations) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "synology_info",
		Title:       "Synology system info",
		Description: "Return DSM model, serial, firmware version, uptime, CPU and RAM. Calls SYNO.Core.System#info.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyArgs) (*mcp.CallToolResult, SystemInfoResult, error) {
		info, err := core.GetSystemInfo(ctx, c)
		if err != nil {
			return nil, SystemInfoResult{}, err
		}
		return nil, SystemInfoResult{
			Model:        info.Model,
			Serial:       info.Serial,
			FirmwareVer:  info.FirmwareVer,
			FirmwareDate: info.FirmwareDate,
			Hostname:     info.Hostname,
			UpTime:       info.UpTime,
			CPUFamily:    info.CPUFamily,
			CPUCores:     info.CPUCores,
			RAMSizeMB:    info.RAMSizeMB,
			SystemTempC:  info.SystemTempC,
			TimeZone:     info.TimeZone,
		}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "synology_utilization",
		Title:       "Synology utilization",
		Description: "Return current CPU and memory utilization for the DSM host. Calls SYNO.Core.System.Utilization#get.",
		Annotations: ro,
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ EmptyArgs) (*mcp.CallToolResult, UtilizationResult, error) {
		u, err := core.GetUtilization(ctx, c)
		if err != nil {
			return nil, UtilizationResult{}, err
		}
		return nil, UtilizationResult{
			CPUPercent:    u.CPU.UserLoad + u.CPU.SystemLoad + u.CPU.OtherLoad,
			MemoryPercent: u.Memory.RealUsage,
			MemoryTotalKB: u.Memory.TotalReal,
			MemoryAvailKB: u.Memory.AvailReal,
		}, nil
	})
}

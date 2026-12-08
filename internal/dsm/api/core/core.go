// SPDX-License-Identifier: MIT
//
// Package core wraps SYNO.Core.* DSM endpoints used for system info
// and health. Start small; extend as tools need more surface.

package core

import (
	"context"
	"encoding/json"

	"github.com/bold-minds/mcp-synology/internal/dsm"
)

// SystemInfo is a subset of SYNO.Core.System#info — enough to answer
// "what model / DSM version / uptime am I on?" without demanding admin.
type SystemInfo struct {
	Model         string `json:"model"`
	Serial        string `json:"serial"`
	FirmwareVer   string `json:"firmware_ver"`
	FirmwareDate  string `json:"firmware_date"`
	UpTime        string `json:"up_time"`
	CPUClockSpeed int    `json:"cpu_clock_speed"`
	CPUCores      string `json:"cpu_cores"`
	CPUFamily     string `json:"cpu_family"`
	SystemTempC   int    `json:"sys_temp"`
	RAMSizeMB     int    `json:"ram_size"`
	Hostname      string `json:"hostname"`
	NTPEnabled    bool   `json:"ntp_enabled"`
	TimeZone      string `json:"systempowerschedule"`
}

func GetSystemInfo(ctx context.Context, c *dsm.Client) (*SystemInfo, error) {
	raw, err := c.Do(ctx, "SYNO.Core.System", "info", 1, nil)
	if err != nil {
		return nil, err
	}
	var out SystemInfo
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Utilization is a minimal view of SYNO.Core.System.Utilization.
type Utilization struct {
	CPU struct {
		UserLoad   int `json:"user_load"`
		SystemLoad int `json:"system_load"`
		OtherLoad  int `json:"other_load"`
	} `json:"cpu"`
	Memory struct {
		RealUsage int `json:"real_usage"`
		TotalReal int `json:"total_real"`
		AvailReal int `json:"avail_real"`
	} `json:"memory"`
}

// Share is a minimal view of SYNO.Core.Share#list.
type Share struct {
	Name             string `json:"name"`
	VolPath          string `json:"vol_path"`
	Desc             string `json:"desc"`
	EnableRecycleBin bool   `json:"enable_recycle_bin"`
	Encryption       int    `json:"encryption"`
	Hidden           bool   `json:"hidden"`
	ReadOnly         bool   `json:"readonly"`
}

type sharesResp struct {
	Shares []Share `json:"shares"`
	Total  int     `json:"total"`
}

func ListShares(ctx context.Context, c *dsm.Client) ([]Share, error) {
	raw, err := c.Do(ctx, "SYNO.Core.Share", "list", 1, nil)
	if err != nil {
		return nil, err
	}
	var out sharesResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out.Shares, nil
}

// User is a minimal view of SYNO.Core.User#list.
type User struct {
	Name        string `json:"name"`
	UID         int    `json:"uid"`
	Email       string `json:"email"`
	Expired     string `json:"expired"`
	FullName    string `json:"fullname"`
	Description string `json:"description"`
}

type usersResp struct {
	Users  []User `json:"users"`
	Total  int    `json:"total"`
	Offset int    `json:"offset"`
}

func ListUsers(ctx context.Context, c *dsm.Client) ([]User, error) {
	raw, err := c.Do(ctx, "SYNO.Core.User", "list", 1, nil)
	if err != nil {
		return nil, err
	}
	var out usersResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out.Users, nil
}

func GetUtilization(ctx context.Context, c *dsm.Client) (*Utilization, error) {
	raw, err := c.Do(ctx, "SYNO.Core.System.Utilization", "get", 1, nil)
	if err != nil {
		return nil, err
	}
	var out Utilization
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

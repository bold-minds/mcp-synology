// SPDX-License-Identifier: MIT
//
// Package hyperbackup wraps SYNO.Backup.Task (HyperBackup). v0.1 covers
// listing tasks and their last-run status — enough to answer "did last
// night's backup succeed?". Triggering backups is intentionally deferred
// until the write-tool UX pattern is settled.

package hyperbackup

import (
	"context"
	"encoding/json"

	"github.com/bold-minds/mcp-synology/internal/dsm"
)

type Task struct {
	TaskID     int    `json:"task_id"`
	Name       string `json:"name"`
	State      string `json:"state"`
	LastResult string `json:"last_bkp_result"`
	LastTime   int64  `json:"last_bkp_time"`
	NextTime   int64  `json:"next_bkp_time"`
	Enable     bool   `json:"enable"`
	SourceType string `json:"source_type"`
	TargetType string `json:"target_type"`
}

type listResp struct {
	Tasks []Task `json:"task_list"`
}

func List(ctx context.Context, c *dsm.Client) ([]Task, error) {
	raw, err := c.Do(ctx, "SYNO.Backup.Task", "list", 1, nil)
	if err != nil {
		return nil, err
	}
	var out listResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out.Tasks, nil
}

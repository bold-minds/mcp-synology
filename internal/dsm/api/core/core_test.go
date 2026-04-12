// SPDX-License-Identifier: MIT
package core

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bold-minds/mcp-synology/internal/dsm/dsmtest"
)

func capture(t *testing.T, reply string) (*httptest.Server, *string) {
	t.Helper()
	var body string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = io.WriteString(w, reply)
	}))
	t.Cleanup(ts.Close)
	return ts, &body
}

func TestGetSystemInfoParamsAndDecoding(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{"model":"DS1618+","serial":"S1","firmware_ver":"DSM 7.2","cpu_cores":"4","ram_size":8192,"hostname":"nas","up_time":"3 days"}}`)
	c := dsmtest.NewClient(t, ts)
	info, err := GetSystemInfo(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if info.Model != "DS1618+" || info.RAMSizeMB != 8192 || info.Hostname != "nas" {
		t.Fatalf("decode failed: %+v", info)
	}
	if !strings.Contains(*body, "api=SYNO.Core.System") || !strings.Contains(*body, "method=info") {
		t.Errorf("wrong api/method: %q", *body)
	}
}

func TestGetUtilization(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{"cpu":{"user_load":10,"system_load":5,"other_load":1},"memory":{"real_usage":42,"total_real":8000000,"avail_real":4000000}}}`)
	c := dsmtest.NewClient(t, ts)
	u, err := GetUtilization(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if u.CPU.UserLoad != 10 || u.Memory.RealUsage != 42 {
		t.Fatalf("decode failed: %+v", u)
	}
	if !strings.Contains(*body, "api=SYNO.Core.System.Utilization") {
		t.Errorf("wrong api: %q", *body)
	}
}

func TestListSharesAndUsers(t *testing.T) {
	t.Run("shares", func(t *testing.T) {
		ts, body := capture(t, `{"success":true,"data":{"shares":[{"name":"video","vol_path":"/volume1","desc":"","enable_recycle_bin":true,"encryption":0,"hidden":false,"readonly":false}],"total":1}}`)
		c := dsmtest.NewClient(t, ts)
		s, err := ListShares(context.Background(), c)
		if err != nil {
			t.Fatal(err)
		}
		if len(s) != 1 || s[0].Name != "video" || !s[0].EnableRecycleBin {
			t.Fatalf("bad shares: %+v", s)
		}
		if !strings.Contains(*body, "api=SYNO.Core.Share") {
			t.Errorf("wrong api: %q", *body)
		}
	})
	t.Run("users", func(t *testing.T) {
		ts, body := capture(t, `{"success":true,"data":{"users":[{"name":"claude","uid":1026,"email":"x@y"}],"total":1,"offset":0}}`)
		c := dsmtest.NewClient(t, ts)
		u, err := ListUsers(context.Background(), c)
		if err != nil {
			t.Fatal(err)
		}
		if len(u) != 1 || u[0].Name != "claude" || u[0].UID != 1026 {
			t.Fatalf("bad users: %+v", u)
		}
		if !strings.Contains(*body, "api=SYNO.Core.User") {
			t.Errorf("wrong api: %q", *body)
		}
	})
}

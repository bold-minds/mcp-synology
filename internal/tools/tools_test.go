// SPDX-License-Identifier: MIT
package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bold-minds/mcp-synology/internal/dsm/dsmtest"
)

// fakeDSM answers by api name, records each request's form, and can be
// switched to answer every call with a DSM error.
type fakeDSM struct {
	mu      sync.Mutex
	replies map[string]string
	fail    bool
	calls   []url.Values
}

func (f *fakeDSM) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r.Form)
	if f.fail {
		_, _ = w.Write([]byte(`{"success":false,"error":{"code":408}}`))
		return
	}
	if rep, ok := f.replies[r.Form.Get("api")]; ok {
		_, _ = w.Write([]byte(rep))
		return
	}
	_, _ = w.Write([]byte(`{"success":true,"data":{}}`))
}

func (f *fakeDSM) last() url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.calls) == 0 {
		return url.Values{}
	}
	return f.calls[len(f.calls)-1]
}

func (f *fakeDSM) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.calls)
}

func newSession(t *testing.T, allowWrites bool) (*mcp.ClientSession, *fakeDSM) {
	t.Helper()
	fake := &fakeDSM{replies: map[string]string{
		"SYNO.Core.System":             `{"success":true,"data":{"model":"DS1618+","serial":"S1","firmware_ver":"DSM 7.2","hostname":"nas","ram_size":8192,"sys_temp":41}}`,
		"SYNO.Core.System.Utilization": `{"success":true,"data":{"cpu":{"user_load":10,"system_load":5,"other_load":1},"memory":{"real_usage":42,"total_real":8000,"avail_real":4000}}}`,
		"SYNO.Core.Share":              `{"success":true,"data":{"shares":[{"name":"video","vol_path":"/volume1"}],"total":1}}`,
		"SYNO.Core.User":               `{"success":true,"data":{"users":[{"name":"claude","uid":1026}],"total":1}}`,
		"SYNO.Backup.Task":             `{"success":true,"data":{"task_list":[{"task_id":3,"name":"nightly","last_bkp_result":"done"}]}}`,
		"SYNO.Docker.Container":        `{"success":true,"data":{"containers":[{"name":"web","image":"nginx","state":"running"}],"total":1}}`,
		"SYNO.FileStation.List":        `{"success":true,"data":{"total":1,"files":[{"path":"/video/a.mkv","name":"a.mkv"}],"shares":[{"path":"/video","name":"video","isdir":true}]}}`,
		"SYNO.DownloadStation.Task":    `{"success":true,"data":{"total":1,"tasks":[{"id":"dbid_1","title":"iso","status":"downloading"}]}}`,
	}}
	ts := httptest.NewServer(fake)
	t.Cleanup(ts.Close)
	c := dsmtest.NewClient(t, ts)

	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	Register(server, c, allowWrites)
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs, fake
}

func call(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: protocol error: %v", name, err)
	}
	return res
}

func structured(t *testing.T, res *mcp.CallToolResult) map[string]any {
	t.Helper()
	if res.IsError {
		t.Fatalf("unexpected tool error: %+v", res.Content)
	}
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestReadToolsReturnDSMData(t *testing.T) {
	cs, _ := newSession(t, false)
	cases := []struct {
		tool string
		args map[string]any
		key  string
		want string
	}{
		{"synology_info", nil, "model", "DS1618+"},
		{"synology_utilization", nil, "cpu_percent", "16"},
		{"synology_list_shares_admin", nil, "shares", "video"},
		{"synology_list_users", nil, "users", "claude"},
		{"backup_list_tasks", nil, "tasks", "nightly"},
		{"docker_list_containers", nil, "containers", "nginx"},
		{"filestation_list_shares", nil, "shares", "/video"},
		{"filestation_list_folder", map[string]any{"path": "/video", "limit": 5000}, "files", "a.mkv"},
		{"filestation_stat", map[string]any{"path": "/video/a.mkv"}, "name", "a.mkv"},
		{"downloads_list", nil, "tasks", "dbid_1"},
	}
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			m := structured(t, call(t, cs, tc.tool, tc.args))
			b, _ := json.Marshal(m[tc.key])
			if !strings.Contains(string(b), tc.want) {
				t.Errorf("%s[%q] = %s, want it to contain %q", tc.tool, tc.key, b, tc.want)
			}
		})
	}
}

func TestListFolderCapsLimitAndEchoesPath(t *testing.T) {
	cs, fake := newSession(t, false)
	m := structured(t, call(t, cs, "filestation_list_folder", map[string]any{"path": "/video", "limit": 5000}))
	if m["path"] != "/video" || m["total"].(float64) != 1 {
		t.Errorf("unexpected result: %v", m)
	}
	if got := fake.last().Get("limit"); got != "1000" {
		t.Errorf("limit sent to DSM = %q, want 1000", got)
	}
}

func TestReadToolsReturnDSMErrorAsToolError(t *testing.T) {
	cs, fake := newSession(t, true)
	fake.fail = true
	calls := []struct {
		tool string
		args map[string]any
	}{
		{"synology_info", nil},
		{"synology_utilization", nil},
		{"synology_list_shares_admin", nil},
		{"synology_list_users", nil},
		{"backup_list_tasks", nil},
		{"docker_list_containers", nil},
		{"filestation_list_shares", nil},
		{"filestation_list_folder", map[string]any{"path": "/video"}},
		{"filestation_stat", map[string]any{"path": "/video"}},
		{"downloads_list", nil},
		{"filestation_create_folder", map[string]any{"parent_path": "/video", "name": "x"}},
		{"filestation_delete", map[string]any{"path": "/video/x", "confirm": true}},
		{"filestation_rename", map[string]any{"path": "/video/x", "new_name": "y"}},
		{"downloads_create", map[string]any{"uris": []string{"https://e.com/a"}}},
		{"downloads_pause", map[string]any{"ids": []string{"a"}}},
		{"downloads_resume", map[string]any{"ids": []string{"a"}}},
		{"downloads_delete", map[string]any{"ids": []string{"a"}, "confirm": true}},
	}
	for _, tc := range calls {
		t.Run(tc.tool, func(t *testing.T) {
			if res := call(t, cs, tc.tool, tc.args); !res.IsError {
				t.Errorf("%s should be a tool error when DSM fails", tc.tool)
			}
		})
	}
}

func TestStatNotFound(t *testing.T) {
	cs, fake := newSession(t, false)
	fake.replies["SYNO.FileStation.List"] = `{"success":true,"data":{"files":[]}}`
	if res := call(t, cs, "filestation_stat", map[string]any{"path": "/nope"}); !res.IsError {
		t.Error("stat of missing path should be a tool error")
	}
}

func TestWriteToolsAbsentWhenWritesOff(t *testing.T) {
	cs, fake := newSession(t, false)
	writes := []string{
		"filestation_create_folder", "filestation_delete", "filestation_rename",
		"downloads_create", "downloads_pause", "downloads_resume", "downloads_delete",
	}
	for _, name := range writes {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: map[string]any{}})
		if err == nil && !res.IsError {
			t.Errorf("%s must refuse when writes are off", name)
		}
	}
	if n := fake.count(); n != 0 {
		t.Errorf("DSM was called %d times; refused writes must not reach it", n)
	}
	list, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range list.Tools {
		for _, w := range writes {
			if tool.Name == w {
				t.Errorf("write tool %s listed with writes off", w)
			}
		}
	}
}

func TestWriteToolsListedWhenWritesOn(t *testing.T) {
	cs, _ := newSession(t, true)
	list, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, tool := range list.Tools {
		have[tool.Name] = true
	}
	for _, w := range []string{"filestation_create_folder", "filestation_delete", "filestation_rename", "downloads_create", "downloads_delete"} {
		if !have[w] {
			t.Errorf("%s missing with writes on", w)
		}
	}
}

func TestWriteToolsSendExpectedRequests(t *testing.T) {
	cs, fake := newSession(t, true)
	cases := []struct {
		tool   string
		args   map[string]any
		api    string
		method string
		param  string
		want   string
	}{
		{"filestation_create_folder", map[string]any{"parent_path": "/video", "name": "new"}, "SYNO.FileStation.CreateFolder", "create", "name", "new"},
		{"filestation_delete", map[string]any{"path": "/video/old", "confirm": true}, "SYNO.FileStation.Delete", "delete", "path", "/video/old"},
		{"filestation_rename", map[string]any{"path": "/video/a", "new_name": "b"}, "SYNO.FileStation.Rename", "rename", "name", "b"},
		{"downloads_create", map[string]any{"uris": []string{"https://e.com/a"}, "destination": "video/in"}, "SYNO.DownloadStation.Task", "create", "destination", "video/in"},
		{"downloads_pause", map[string]any{"ids": []string{"a", "b"}}, "SYNO.DownloadStation.Task", "pause", "id", "a,b"},
		{"downloads_resume", map[string]any{"ids": []string{"a"}}, "SYNO.DownloadStation.Task", "resume", "id", "a"},
		{"downloads_delete", map[string]any{"ids": []string{"a"}, "confirm": true, "force_complete": true}, "SYNO.DownloadStation.Task", "delete", "id", "a"},
	}
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			m := structured(t, call(t, cs, tc.tool, tc.args))
			if m["ok"] != true {
				t.Errorf("ok = %v, want true", m["ok"])
			}
			got := fake.last()
			if got.Get("api") != tc.api || got.Get("method") != tc.method {
				t.Errorf("sent %s#%s, want %s#%s", got.Get("api"), got.Get("method"), tc.api, tc.method)
			}
			if got.Get(tc.param) != tc.want {
				t.Errorf("param %s = %q, want %q", tc.param, got.Get(tc.param), tc.want)
			}
		})
	}
}

func TestWriteToolsRejectBadInputWithoutCallingDSM(t *testing.T) {
	cs, fake := newSession(t, true)
	bad := []struct {
		tool string
		args map[string]any
	}{
		{"filestation_create_folder", map[string]any{"parent_path": "video", "name": "x"}},
		{"filestation_create_folder", map[string]any{"parent_path": "/video", "name": ""}},
		{"filestation_delete", map[string]any{"path": "/video/x", "confirm": false}},
		{"filestation_delete", map[string]any{"path": "video/x", "confirm": true}},
		{"filestation_rename", map[string]any{"path": "rel", "new_name": "y"}},
		{"filestation_rename", map[string]any{"path": "/video/x", "new_name": ""}},
		{"filestation_list_folder", map[string]any{"path": "rel"}},
		{"filestation_stat", map[string]any{"path": "rel"}},
		{"downloads_create", map[string]any{"uris": []string{"file:///etc/passwd"}}},
		{"downloads_create", map[string]any{"uris": []string{}}},
		{"downloads_pause", map[string]any{"ids": []string{}}},
		{"downloads_resume", map[string]any{"ids": []string{}}},
		{"downloads_delete", map[string]any{"ids": []string{}, "confirm": true}},
		{"downloads_delete", map[string]any{"ids": []string{"a"}, "confirm": false}},
		// Required fields left out entirely: the input schema refuses these.
		{"filestation_list_folder", map[string]any{}},
		{"filestation_delete", map[string]any{"path": "/video/x"}},
		{"downloads_create", map[string]any{}},
	}
	for _, tc := range bad {
		if res := call(t, cs, tc.tool, tc.args); !res.IsError {
			t.Errorf("%s %v should be refused", tc.tool, tc.args)
		}
	}
	if n := fake.count(); n != 0 {
		t.Errorf("DSM called %d times for refused requests", n)
	}
}

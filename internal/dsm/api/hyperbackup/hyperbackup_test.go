// SPDX-License-Identifier: MIT
package hyperbackup

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bold-minds/mcp-synology/internal/dsm/dsmtest"
)

func TestList(t *testing.T) {
	var body string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		_, _ = io.WriteString(w, `{"success":true,"data":{"task_list":[{"task_id":1,"name":"nightly","state":"backup_success","last_bkp_result":"success","enable":true}]}}`)
	}))
	defer ts.Close()

	c := dsmtest.NewClient(t, ts)
	tasks, err := List(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Name != "nightly" || !tasks[0].Enable {
		t.Fatalf("bad tasks: %+v", tasks)
	}
	if !strings.Contains(body, "api=SYNO.Backup.Task") || !strings.Contains(body, "method=list") {
		t.Errorf("wrong api/method: %q", body)
	}
}

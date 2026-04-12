// SPDX-License-Identifier: MIT
package downloadstation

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

func mustContain(t *testing.T, body string, needles ...string) {
	t.Helper()
	for _, n := range needles {
		if !strings.Contains(body, n) {
			t.Errorf("body missing %q: %q", n, body)
		}
	}
}

func TestList(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{"total":1,"offset":0,"tasks":[{"id":"x","title":"t","status":"downloading","size":42}]}}`)
	c := dsmtest.NewClient(t, ts)
	tasks, err := List(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].ID != "x" || tasks[0].Size != 42 {
		t.Fatalf("bad tasks: %+v", tasks)
	}
	mustContain(t, *body,
		"api=SYNO.DownloadStation.Task", "method=list", "version=1",
		"additional=detail%2Ctransfer")
}

func TestCreate(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{}}`)
	c := dsmtest.NewClient(t, ts)
	if err := Create(context.Background(), c, []string{"https://a/x", "magnet:?xt=urn:btih:abc"}, "video/incoming"); err != nil {
		t.Fatal(err)
	}
	mustContain(t, *body,
		"api=SYNO.DownloadStation.Task", "method=create",
		"destination=video%2Fincoming")
	// Comma-joined URI list round-trips correctly.
	if !strings.Contains(*body, "uri=") || !strings.Contains(*body, "magnet") {
		t.Errorf("uri param missing: %q", *body)
	}
}

func TestCreateRejectsEmpty(t *testing.T) {
	ts, _ := capture(t, `{"success":true,"data":{}}`)
	c := dsmtest.NewClient(t, ts)
	if err := Create(context.Background(), c, nil, ""); err == nil {
		t.Fatal("expected error on empty URI list")
	}
}

func TestPauseResumeDelete(t *testing.T) {
	cases := []struct {
		name   string
		run    func(c any) error
		method string
	}{}
	_ = cases

	t.Run("pause", func(t *testing.T) {
		ts, body := capture(t, `{"success":true,"data":{}}`)
		c := dsmtest.NewClient(t, ts)
		if err := Pause(context.Background(), c, []string{"a", "b"}); err != nil {
			t.Fatal(err)
		}
		mustContain(t, *body, "method=pause", "id=a%2Cb")
	})

	t.Run("resume", func(t *testing.T) {
		ts, body := capture(t, `{"success":true,"data":{}}`)
		c := dsmtest.NewClient(t, ts)
		if err := Resume(context.Background(), c, []string{"a"}); err != nil {
			t.Fatal(err)
		}
		mustContain(t, *body, "method=resume", "id=a")
	})

	t.Run("delete", func(t *testing.T) {
		ts, body := capture(t, `{"success":true,"data":{}}`)
		c := dsmtest.NewClient(t, ts)
		if err := Delete(context.Background(), c, []string{"a"}, true); err != nil {
			t.Fatal(err)
		}
		mustContain(t, *body, "method=delete", "id=a", "force_complete=true")
	})

	t.Run("delete-empty", func(t *testing.T) {
		ts, _ := capture(t, `{"success":true,"data":{}}`)
		c := dsmtest.NewClient(t, ts)
		if err := Delete(context.Background(), c, nil, false); err == nil {
			t.Fatal("expected error on empty id list")
		}
	})
}

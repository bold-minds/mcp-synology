// SPDX-License-Identifier: MIT
package filestation

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bold-minds/mcp-synology/internal/dsm/dsmtest"
)

// capture returns a server that records the request body and replies
// with the supplied JSON.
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

func assertContainsAll(t *testing.T, haystack string, needles ...string) {
	t.Helper()
	for _, n := range needles {
		if !strings.Contains(haystack, n) {
			t.Errorf("missing %q in request body: %q", n, haystack)
		}
	}
}

func TestListShares(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{"shares":[{"name":"video","path":"/video","isdir":true}],"total":1}}`)
	c := dsmtest.NewClient(t, ts)
	shares, err := ListShares(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if len(shares) != 1 || shares[0].Name != "video" {
		t.Fatalf("unexpected shares: %+v", shares)
	}
	assertContainsAll(t, *body, "api=SYNO.FileStation.List", "method=list_share", "version=2")
}

func TestListFolder(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{"files":[{"name":"a","path":"/video/a","isdir":false}],"total":1,"offset":0}}`)
	c := dsmtest.NewClient(t, ts)
	files, total, err := ListFolder(context.Background(), c, "/video", 10, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || total != 1 {
		t.Fatalf("unexpected list: files=%v total=%d", files, total)
	}
	assertContainsAll(t, *body,
		"api=SYNO.FileStation.List", "method=list", "version=2",
		"folder_path=%2Fvideo", "offset=10", "limit=50")
}

func TestListFolderRejectsRelativePath(t *testing.T) {
	ts, _ := capture(t, `{"success":true,"data":{"files":[],"total":0}}`)
	c := dsmtest.NewClient(t, ts)
	if _, _, err := ListFolder(context.Background(), c, "video", 0, 0); err == nil {
		t.Fatal("expected error for relative path")
	}
}

func TestStatMissingReturns408(t *testing.T) {
	ts, _ := capture(t, `{"success":true,"data":{"files":[]}}`)
	c := dsmtest.NewClient(t, ts)
	_, err := Stat(context.Background(), c, "/missing")
	if err == nil || !strings.Contains(err.Error(), "408") {
		t.Fatalf("want 408, got %v", err)
	}
}

func TestStatOK(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{"files":[{"name":"a.mkv","path":"/v/a.mkv","isdir":false}]}}`)
	c := dsmtest.NewClient(t, ts)
	f, err := Stat(context.Background(), c, "/v/a.mkv")
	if err != nil {
		t.Fatal(err)
	}
	if f.Name != "a.mkv" {
		t.Errorf("name = %q", f.Name)
	}
	assertContainsAll(t, *body, "method=getinfo", "path=%2Fv%2Fa.mkv")
}

func TestCreateFolderParams(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{}}`)
	c := dsmtest.NewClient(t, ts)
	if err := CreateFolder(context.Background(), c, "/video", "incoming"); err != nil {
		t.Fatal(err)
	}
	assertContainsAll(t, *body,
		"api=SYNO.FileStation.CreateFolder", "method=create", "version=2",
		"folder_path=%2Fvideo", "name=incoming")
}

func TestDeleteParams(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{}}`)
	c := dsmtest.NewClient(t, ts)
	if err := Delete(context.Background(), c, "/video/x"); err != nil {
		t.Fatal(err)
	}
	assertContainsAll(t, *body,
		"api=SYNO.FileStation.Delete", "method=delete", "version=2",
		"path=%2Fvideo%2Fx")
}

func TestRenameParams(t *testing.T) {
	ts, body := capture(t, `{"success":true,"data":{}}`)
	c := dsmtest.NewClient(t, ts)
	if err := Rename(context.Background(), c, "/video/x", "y"); err != nil {
		t.Fatal(err)
	}
	assertContainsAll(t, *body,
		"api=SYNO.FileStation.Rename", "method=rename", "version=2",
		"path=%2Fvideo%2Fx", "name=y")
}

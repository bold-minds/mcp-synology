// SPDX-License-Identifier: MIT
package docker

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
		_, _ = io.WriteString(w, `{"success":true,"data":{"containers":[{"name":"plex","image":"linuxserver/plex","state":"running","status":"Up 3 hours","cpu":0.5,"memory":104857600}],"total":1}}`)
	}))
	defer ts.Close()

	c := dsmtest.NewClient(t, ts)
	cs, err := List(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 1 || cs[0].Name != "plex" || cs[0].State != "running" {
		t.Fatalf("bad containers: %+v", cs)
	}
	if !strings.Contains(body, "api=SYNO.Docker.Container") {
		t.Errorf("wrong api: %q", body)
	}
}

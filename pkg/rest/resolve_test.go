package rest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/GopeedLab/gopeed/pkg/base"
	"github.com/GopeedLab/gopeed/pkg/download"
	"github.com/GopeedLab/gopeed/pkg/rest/model"
)

func TestResolveAgainAfterRelease(t *testing.T) {
	const payload = "resolve preview test"
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(payload)))
		_, _ = w.Write([]byte(payload))
	}))
	defer source.Close()
	body, err := json.Marshal(model.ResolveTask{Req: &base.Request{URL: source.URL + "/preview.txt"}})
	if err != nil {
		t.Fatal(err)
	}

	port, err := Start(&model.StartConfig{Storage: model.StorageMem, StorageDir: t.TempDir(), TempDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	defer Stop()
	client := &http.Client{Timeout: 5 * time.Second}
	request := func(method, path string, body []byte) json.RawMessage {
		t.Helper()
		req, err := http.NewRequest(method, fmt.Sprintf("http://127.0.0.1:%d/api/v1%s", port, path), bytes.NewReader(body))
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		var result model.Result[json.RawMessage]
		if resp.StatusCode != http.StatusOK || json.Unmarshal(raw, &result) != nil || result.Code != model.CodeOk {
			t.Fatalf("%s %s returned HTTP %d: %s", method, path, resp.StatusCode, raw)
		}
		return result.Data
	}
	resolve := func() string {
		t.Helper()
		raw := request(http.MethodPost, "/resolve", body)
		var result download.ResolveResult
		if err := json.Unmarshal(raw, &result); err != nil || result.ID == "" || result.Res == nil {
			t.Fatalf("unexpected resolved resource: %s", raw)
		}
		return result.ID
	}
	for range 2 {
		id := resolve()
		request(http.MethodDelete, "/resolve/"+id, nil)
	}
	id := resolve()

	done := make(chan *download.Event, 1)
	Downloader.Listener(func(event *download.Event) {
		if event.Key == download.EventKeyDone || event.Key == download.EventKeyError {
			done <- event
		}
	})
	dir := t.TempDir()
	create, err := json.Marshal(model.CreateTask{Rid: id, Opts: &base.Options{Path: dir}})
	if err != nil {
		t.Fatal(err)
	}
	request(http.MethodPost, "/tasks", create)
	select {
	case event := <-done:
		if event.Key != download.EventKeyDone {
			t.Fatalf("download failed: %v", event.Err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("download did not finish after resolving the resource again")
	}
	data, err := os.ReadFile(filepath.Join(dir, "preview.txt"))
	if err != nil || string(data) != payload {
		t.Fatalf("downloaded payload = %q, err = %v", data, err)
	}
}

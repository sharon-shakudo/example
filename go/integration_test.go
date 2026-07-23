// Package main integration tests for the phone book service.
//
// P6a: workspace-local integration validation (no KIND per D13).
// Starts the real backend binary as a subprocess, exercises the full
// add/edit/delete flow via HTTP, and verifies data persists across a
// process restart (SQLite file on disk).
//
// Design decisions:
//   - D8: API-only testing (HTTP requests, no browser/Playwright).
//   - D9: no silent fallbacks — test fails visibly on any assertion.
//   - D10: kept under 500 lines.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// entry mirrors the API Entry JSON response for test decoding.
type entry struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Phone     string `json:"phone_number"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// errorBody mirrors the API error envelope.
type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// goBin returns the Go toolchain binary path.
func goBin(t *testing.T) string {
	t.Helper()
	if p, err := exec.LookPath("go"); err == nil {
		return p
	}
	return filepath.Join(runtime.GOROOT(), "bin", "go")
}

// freePort returns a TCP port that is currently free.
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("free port: %v", err)
	}
	defer l.Close()
	return fmt.Sprintf("%d", l.Addr().(*net.TCPAddr).Port)
}

// buildBinary compiles the phone book binary to a temp dir and returns
// its path. The temp dir is cleaned up on test completion.
func buildBinary(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	binary := filepath.Join(dir, "phonebook")
	goPath := goBin(t)
	build := exec.Command(goPath, "build", "-o", binary, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		t.Fatalf("go build: %v", err)
	}
	return binary
}

// startBinary starts the phone book binary as a subprocess with the
// given DB path. Returns the base URL and a stop function.
// The process is killed on test cleanup as a safety net.
func startBinary(t *testing.T, binary, dbPath string) (string, func()) {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	port := freePort(t)
	cmd := exec.Command(binary)
	cmd.Env = append(os.Environ(),
		"PORT="+port,
		"DB_PATH="+dbPath,
		"STATIC_DIR="+filepath.Join(wd, "static"),
	)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}

	var stopped bool
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		_ = cmd.Process.Signal(os.Interrupt)
		_ = cmd.Wait()
	}
	t.Cleanup(stop)

	base := "http://127.0.0.1:" + port
	waitForHealthy(t, base)
	return base, stop
}

// waitForHealthy polls /healthz until it returns 200 or times out.
func waitForHealthy(t *testing.T, base string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/healthz")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("server did not become healthy within 10s at %s", base)
}

// doRequest performs an HTTP request and returns the status code and
// response body bytes. If body is non-nil, it is JSON-encoded.
func doRequest(t *testing.T, method, url string, body any) (int, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, data
}

// assertError verifies the response is an error envelope with the
// expected status code and non-empty code/message fields.
func assertError(t *testing.T, code int, data []byte, expectedStatus int) {
	t.Helper()
	if code != expectedStatus {
		t.Fatalf("expected status %d, got %d: %s", expectedStatus, code, data)
	}
	var eb errorBody
	if err := json.Unmarshal(data, &eb); err != nil {
		t.Fatalf("unmarshal error body: %v", err)
	}
	if eb.Error.Code == "" || eb.Error.Message == "" {
		t.Fatalf("error envelope missing code/message: %s", data)
	}
}

// TestIntegration_CRUDAndPersistence exercises the full add/edit/delete
// flow via HTTP and verifies data survives a process restart (P6a).
func TestIntegration_CRUDAndPersistence(t *testing.T) {
	binary := buildBinary(t)
	dbPath := filepath.Join(t.TempDir(), "test.db")

	// === First instance: create, read, update ===
	base, stop := startBinary(t, binary, dbPath)

	// Create entry
	code, data := doRequest(t, http.MethodPost, base+"/entries",
		map[string]string{"name": "Alice", "phone_number": "555-0100"})
	if code != 201 {
		t.Fatalf("create: expected 201, got %d: %s", code, data)
	}
	var created entry
	if err := json.Unmarshal(data, &created); err != nil {
		t.Fatalf("unmarshal created: %v", err)
	}
	if created.Name != "Alice" || created.Phone != "555-0100" {
		t.Fatalf("created entry mismatch: %+v", created)
	}
	if created.ID == "" {
		t.Fatal("created entry has empty ID")
	}
	id := created.ID

	// List entries — expect 1
	code, data = doRequest(t, http.MethodGet, base+"/entries", nil)
	if code != 200 {
		t.Fatalf("list: expected 200, got %d: %s", code, data)
	}
	var list []entry
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(list) != 1 || list[0].ID != id {
		t.Fatalf("list mismatch: %+v", list)
	}

	// Get entry by ID
	code, data = doRequest(t, http.MethodGet, base+"/entries/"+id, nil)
	if code != 200 {
		t.Fatalf("get: expected 200, got %d: %s", code, data)
	}
	var got entry
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal get: %v", err)
	}
	if got.Name != "Alice" {
		t.Fatalf("get: expected name Alice, got %s", got.Name)
	}

	// Update entry
	code, data = doRequest(t, http.MethodPut, base+"/entries/"+id,
		map[string]string{"name": "Alice Smith", "phone_number": "555-0200"})
	if code != 200 {
		t.Fatalf("update: expected 200, got %d: %s", code, data)
	}
	var updated entry
	if err := json.Unmarshal(data, &updated); err != nil {
		t.Fatalf("unmarshal updated: %v", err)
	}
	if updated.Name != "Alice Smith" || updated.Phone != "555-0200" {
		t.Fatalf("updated entry mismatch: %+v", updated)
	}

	// === Restart: verify data persists across process restart ===
	stop()
	base2, stop2 := startBinary(t, binary, dbPath)

	// Entry persisted with updated values
	code, data = doRequest(t, http.MethodGet, base2+"/entries/"+id, nil)
	if code != 200 {
		t.Fatalf("persisted get: expected 200, got %d: %s", code, data)
	}
	var persisted entry
	if err := json.Unmarshal(data, &persisted); err != nil {
		t.Fatalf("unmarshal persisted: %v", err)
	}
	if persisted.Name != "Alice Smith" {
		t.Fatalf("persistence: expected name Alice Smith, got %s", persisted.Name)
	}
	if persisted.Phone != "555-0200" {
		t.Fatalf("persistence: expected phone 555-0200, got %s", persisted.Phone)
	}

	// === Delete ===
	code, _ = doRequest(t, http.MethodDelete, base2+"/entries/"+id, nil)
	if code != 204 {
		t.Fatalf("delete: expected 204, got %d", code)
	}

	// List — expect empty
	code, data = doRequest(t, http.MethodGet, base2+"/entries", nil)
	if code != 200 {
		t.Fatalf("list after delete: expected 200, got %d", code)
	}
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatalf("unmarshal list after delete: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("expected 0 entries after delete, got %d", len(list))
	}

	// === Error cases ===
	// Malformed UUID → 400
	code, data = doRequest(t, http.MethodGet, base2+"/entries/not-a-uuid", nil)
	assertError(t, code, data, 400)

	// Nonexistent UUID → 404
	code, data = doRequest(t, http.MethodGet,
		base2+"/entries/00000000-0000-0000-0000-000000000000", nil)
	assertError(t, code, data, 404)

	// Empty name → 400
	code, data = doRequest(t, http.MethodPost, base2+"/entries",
		map[string]string{"name": "", "phone_number": "555-9999"})
	assertError(t, code, data, 400)

	// === UI renders ===
	resp, err := http.Get(base2 + "/")
	if err != nil {
		t.Fatalf("UI request: %v", err)
	}
	uiBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("UI: expected 200, got %d: %s", resp.StatusCode, uiBody)
	}

	// === Healthz with DB-connected status ===
	code, data = doRequest(t, http.MethodGet, base2+"/healthz", nil)
	if code != 200 {
		t.Fatalf("healthz: expected 200, got %d: %s", code, data)
	}
	var hz map[string]any
	if err := json.Unmarshal(data, &hz); err != nil {
		t.Fatalf("unmarshal healthz: %v", err)
	}
	if hz["status"] != "ok" {
		t.Fatalf("healthz: expected status ok, got %v", hz["status"])
	}

	stop2()
}

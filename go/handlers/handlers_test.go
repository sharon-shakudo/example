package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/sharon-shakudo/example/logging"
	"github.com/sharon-shakudo/example/store"
)

// setupTestServer creates a real SQLite-backed store in a temp dir, wires the
// API routes onto a ServeMux, and returns an httptest.Server. The store and
// server are cleaned up automatically. Tests exercise the HTTP API boundary
// only (D8: API-only testing) using a real isolated database.
func setupTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	s, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	h := New(s, logging.New(logging.LevelInfo))
	mux := http.NewServeMux()
	h.Register(mux)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// doJSON sends a JSON request and returns the raw response.
func doJSON(t *testing.T, srv *httptest.Server, method, path string, body any) *http.Response {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, srv.URL+path, r)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

// decode reads and JSON-decodes the response body into v.
func decode(t *testing.T, resp *http.Response, v any) {
	t.Helper()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

// assertErrorEnvelope checks that the response is a JSON error envelope with
// the expected status code and error code string.
func assertErrorEnvelope(t *testing.T, resp *http.Response, wantStatus int, wantCode string) {
	t.Helper()
	if resp.StatusCode != wantStatus {
		t.Fatalf("status = %d, want %d", resp.StatusCode, wantStatus)
	}
	var body errorBody
	decode(t, resp, &body)
	if body.Error.Code != wantCode {
		t.Fatalf("error code = %q, want %q", body.Error.Code, wantCode)
	}
	if body.Error.Message == "" {
		t.Fatal("error message is empty")
	}
}

// --- entry struct for decoding API responses (mirrors store.Entry JSON tags) ---

type entryResp struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Phone     string `json:"phone_number"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func TestCreateEntry(t *testing.T) {
	srv := setupTestServer(t)
	resp := doJSON(t, srv, http.MethodPost, "/entries",
		map[string]string{"name": "Alice", "phone_number": "555-0100"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	var e entryResp
	decode(t, resp, &e)
	if e.ID == "" {
		t.Fatal("expected non-empty id")
	}
	if e.Name != "Alice" {
		t.Fatalf("name = %q, want Alice", e.Name)
	}
	if e.Phone != "555-0100" {
		t.Fatalf("phone_number = %q, want 555-0100", e.Phone)
	}
	if e.CreatedAt == "" || e.UpdatedAt == "" {
		t.Fatal("expected non-empty created_at and updated_at")
	}
	if e.CreatedAt != e.UpdatedAt {
		t.Fatalf("created_at %q != updated_at %q on create", e.CreatedAt, e.UpdatedAt)
	}
}

func TestCreateEntryBadInput(t *testing.T) {
	srv := setupTestServer(t)
	// Empty name.
	resp := doJSON(t, srv, http.MethodPost, "/entries",
		map[string]string{"name": "", "phone_number": "555-0100"})
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")

	// Empty phone_number.
	resp = doJSON(t, srv, http.MethodPost, "/entries",
		map[string]string{"name": "Bob", "phone_number": ""})
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

func TestCreateEntryInvalidJSON(t *testing.T) {
	srv := setupTestServer(t)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/entries",
		bytes.NewReader([]byte("{not json")))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

func TestListEntries(t *testing.T) {
	srv := setupTestServer(t)
	// Empty list returns [].
	resp := doJSON(t, srv, http.MethodGet, "/entries", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var empty []entryResp
	decode(t, resp, &empty)
	if len(empty) != 0 {
		t.Fatalf("expected empty array, got %d items", len(empty))
	}

	// Create two entries.
	doJSON(t, srv, http.MethodPost, "/entries", map[string]string{"name": "A", "phone_number": "1"})
	doJSON(t, srv, http.MethodPost, "/entries", map[string]string{"name": "B", "phone_number": "2"})

	resp = doJSON(t, srv, http.MethodGet, "/entries", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var list []entryResp
	decode(t, resp, &list)
	if len(list) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(list))
	}
}

func TestGetEntry(t *testing.T) {
	srv := setupTestServer(t)
	created := doJSON(t, srv, http.MethodPost, "/entries",
		map[string]string{"name": "Carol", "phone_number": "555-0200"})
	var e entryResp
	decode(t, created, &e)

	resp := doJSON(t, srv, http.MethodGet, "/entries/"+e.ID, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var got entryResp
	decode(t, resp, &got)
	if got.ID != e.ID {
		t.Fatalf("id = %q, want %q", got.ID, e.ID)
	}
	if got.Name != "Carol" {
		t.Fatalf("name = %q, want Carol", got.Name)
	}
}

func TestGetEntryNotFound(t *testing.T) {
	srv := setupTestServer(t)
	resp := doJSON(t, srv, http.MethodGet, "/entries/00000000-0000-0000-0000-000000000000", nil)
	assertErrorEnvelope(t, resp, http.StatusNotFound, "not_found")
}

func TestUpdateEntry(t *testing.T) {
	srv := setupTestServer(t)
	created := doJSON(t, srv, http.MethodPost, "/entries",
		map[string]string{"name": "Dave", "phone_number": "555-0300"})
	var e entryResp
	decode(t, created, &e)

	resp := doJSON(t, srv, http.MethodPut, "/entries/"+e.ID,
		map[string]string{"name": "David", "phone_number": "555-0999"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var updated entryResp
	decode(t, resp, &updated)
	if updated.Name != "David" {
		t.Fatalf("name = %q, want David", updated.Name)
	}
	if updated.Phone != "555-0999" {
		t.Fatalf("phone_number = %q, want 555-0999", updated.Phone)
	}
	if updated.UpdatedAt == "" {
		t.Fatal("expected non-empty updated_at")
	}
}

func TestUpdateEntryNotFound(t *testing.T) {
	srv := setupTestServer(t)
	resp := doJSON(t, srv, http.MethodPut, "/entries/00000000-0000-0000-0000-000000000000",
		map[string]string{"name": "X", "phone_number": "1"})
	assertErrorEnvelope(t, resp, http.StatusNotFound, "not_found")
}

func TestDeleteEntry(t *testing.T) {
	srv := setupTestServer(t)
	created := doJSON(t, srv, http.MethodPost, "/entries",
		map[string]string{"name": "Eve", "phone_number": "555-0400"})
	var e entryResp
	decode(t, created, &e)

	resp := doJSON(t, srv, http.MethodDelete, "/entries/"+e.ID, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}

	// Verify it is gone.
	resp = doJSON(t, srv, http.MethodGet, "/entries/"+e.ID, nil)
	assertErrorEnvelope(t, resp, http.StatusNotFound, "not_found")
}

func TestDeleteEntryNotFound(t *testing.T) {
	srv := setupTestServer(t)
	resp := doJSON(t, srv, http.MethodDelete, "/entries/00000000-0000-0000-0000-000000000000", nil)
	assertErrorEnvelope(t, resp, http.StatusNotFound, "not_found")
}

func TestHealthz(t *testing.T) {
	srv := setupTestServer(t)
	resp := doJSON(t, srv, http.MethodGet, "/healthz", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var body map[string]any
	decode(t, resp, &body)
	if body["status"] != "ok" {
		t.Fatalf("status = %v, want ok", body["status"])
	}
}

// TestCRUDRoundTrip exercises the full create -> get -> update -> delete cycle.
func TestCRUDRoundTrip(t *testing.T) {
	srv := setupTestServer(t)

	// Create.
	resp := doJSON(t, srv, http.MethodPost, "/entries",
		map[string]string{"name": "Frank", "phone_number": "555-0500"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}
	var e entryResp
	decode(t, resp, &e)

	// Get.
	resp = doJSON(t, srv, http.MethodGet, "/entries/"+e.ID, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get: status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	// Update.
	resp = doJSON(t, srv, http.MethodPut, "/entries/"+e.ID,
		map[string]string{"name": "Franklin", "phone_number": "555-0600"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update: status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
	var updated entryResp
	decode(t, resp, &updated)
	if updated.Name != "Franklin" {
		t.Fatalf("update: name = %q, want Franklin", updated.Name)
	}

	// List shows one entry.
	resp = doJSON(t, srv, http.MethodGet, "/entries", nil)
	var list []entryResp
	decode(t, resp, &list)
	if len(list) != 1 {
		t.Fatalf("list: expected 1 entry, got %d", len(list))
	}

	// Delete.
	resp = doJSON(t, srv, http.MethodDelete, "/entries/"+e.ID, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}

	// List is now empty.
	resp = doJSON(t, srv, http.MethodGet, "/entries", nil)
	decode(t, resp, &list)
	if len(list) != 0 {
		t.Fatalf("list after delete: expected 0 entries, got %d", len(list))
	}
}

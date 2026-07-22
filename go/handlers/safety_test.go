package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sharon-shakudo/example/store"
)

// --- P4a: Failure-injection tests ---

// doRaw sends a raw byte body with a given Content-Type and returns the
// response. Used for oversized-body and malformed-JSON tests.
func doRaw(t *testing.T, srv *httptest.Server, method, path, contentType string, body []byte) *http.Response {
	t.Helper()
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, srv.URL+path, r)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

// TestGetEntry_MalformedUUID verifies that a non-UUID path parameter produces
// a 400 error envelope, not a silent success or 404 (P4a checkpoint).
func TestGetEntry_MalformedUUID(t *testing.T) {
	srv := setupTestServer(t)
	resp := doJSON(t, srv, http.MethodGet, "/entries/not-a-uuid", nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

// TestUpdateEntry_MalformedUUID verifies PUT with a non-UUID path param -> 400.
func TestUpdateEntry_MalformedUUID(t *testing.T) {
	srv := setupTestServer(t)
	resp := doJSON(t, srv, http.MethodPut, "/entries/not-a-uuid", EntryInput{
		Name: "Alice", PhoneNumber: "555-0100",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

// TestDeleteEntry_MalformedUUID verifies DELETE with a non-UUID path param -> 400.
func TestDeleteEntry_MalformedUUID(t *testing.T) {
	srv := setupTestServer(t)
	resp := doJSON(t, srv, http.MethodDelete, "/entries/not-a-uuid", nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

// TestCreateEntry_NameTooLong verifies that a name exceeding MaxNameLen is
// rejected with a 400 error envelope (P4a input validation).
func TestCreateEntry_NameTooLong(t *testing.T) {
	srv := setupTestServer(t)
	longName := strings.Repeat("x", MaxNameLen+1)
	resp := doJSON(t, srv, http.MethodPost, "/entries", EntryInput{
		Name: longName, PhoneNumber: "555-0100",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

// TestCreateEntry_PhoneTooLong verifies that a phone exceeding MaxPhoneLen
// is rejected with a 400 error envelope (P4a input validation).
func TestCreateEntry_PhoneTooLong(t *testing.T) {
	srv := setupTestServer(t)
	longPhone := strings.Repeat("5", MaxPhoneLen+1)
	resp := doJSON(t, srv, http.MethodPost, "/entries", EntryInput{
		Name: "Alice", PhoneNumber: longPhone,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

// TestCreateEntry_OversizedBody verifies that a body exceeding the size limit
// is rejected with a 400 error envelope, not silently accepted (P4a safety).
func TestCreateEntry_OversizedBody(t *testing.T) {
	srv := setupTestServer(t)
	// Craft a JSON body that is valid JSON but exceeds maxBodyBytes.
	// We can't use httptest's built-in body limit, but the handler-level
	// MaxBytesReader will reject it. Build a large padding string.
	padding := strings.Repeat("a", maxBodyBytes+100)
	body, _ := json.Marshal(map[string]string{
		"name":         "Alice",
		"phone_number": "555-" + padding,
	})
	resp := doRaw(t, srv, http.MethodPost, "/entries", "application/json", body)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d (body should be rejected)", resp.StatusCode, http.StatusBadRequest)
	}
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

// TestCreateEntry_MalformedJSON verifies that a malformed JSON body produces a
// 400 error envelope (P4a: fail visibly, no silent fallbacks).
func TestCreateEntry_MalformedJSON(t *testing.T) {
	srv := setupTestServer(t)
	resp := doRaw(t, srv, http.MethodPost, "/entries", "application/json", []byte("{not json"))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

// TestUpdateEntry_NameTooLong verifies field length validation on update.
func TestUpdateEntry_NameTooLong(t *testing.T) {
	srv := setupTestServer(t)
	// First create a valid entry.
	resp := doJSON(t, srv, http.MethodPost, "/entries", EntryInput{
		Name: "Alice", PhoneNumber: "555-0100",
	})
	var e entryResp
	decode(t, resp, &e)

	// Then try to update with an oversized name.
	longName := strings.Repeat("x", MaxNameLen+1)
	resp = doJSON(t, srv, http.MethodPut, "/entries/"+e.ID, EntryInput{
		Name: longName, PhoneNumber: "555-0100",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusBadRequest)
	}
	assertErrorEnvelope(t, resp, http.StatusBadRequest, "bad_request")
}

// TestIdempotency_DeleteByVerifyingDoubleDelete verifies that DELETE is
// idempotent by id: deleting a non-existent (but valid UUID) id returns 404,
// not 500 (P4a idempotency requirement).
func TestIdempotency_DeleteByVerifyingDoubleDelete(t *testing.T) {
	srv := setupTestServer(t)
	// Create then delete.
	resp := doJSON(t, srv, http.MethodPost, "/entries", EntryInput{
		Name: "Alice", PhoneNumber: "555-0100",
	})
	var e entryResp
	decode(t, resp, &e)

	resp = doJSON(t, srv, http.MethodDelete, "/entries/"+e.ID, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("first delete: status = %d, want %d", resp.StatusCode, http.StatusNoContent)
	}

	// Second delete of same id: should get 404, not 500 (idempotent by id).
	resp = doJSON(t, srv, http.MethodDelete, "/entries/"+e.ID, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("second delete: status = %d, want %d (idempotent 404)", resp.StatusCode, http.StatusNotFound)
	}
	assertErrorEnvelope(t, resp, http.StatusNotFound, "not_found")
}

// TestIdempotency_PutSameValues verifies that PUT with the same values
// returns 200 (idempotent), not an error (P4a idempotency requirement).
func TestIdempotency_PutSameValues(t *testing.T) {
	srv := setupTestServer(t)
	input := EntryInput{Name: "Alice", PhoneNumber: "555-0100"}
	resp := doJSON(t, srv, http.MethodPost, "/entries", input)
	var e entryResp
	decode(t, resp, &e)

	// First update.
	resp = doJSON(t, srv, http.MethodPut, "/entries/"+e.ID, input)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first put: status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	// Second update with same values: should still be 200 (idempotent).
	resp = doJSON(t, srv, http.MethodPut, "/entries/"+e.ID, input)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("second put same values: status = %d, want %d (idempotent)", resp.StatusCode, http.StatusOK)
	}
}

// TestOpen_MissingDB verifies that store.Open fails fast when the DB path is
// in a non-existent directory (P4a: D9 fail-fast, no silent fallbacks).
func TestOpen_MissingDB(t *testing.T) {
	_, err := store.Open("/nonexistent/path/that/does/not/exist/test.db")
	if err == nil {
		t.Fatal("expected error opening store in non-existent directory, got nil")
	}
}

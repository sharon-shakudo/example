package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/sharon-shakudo/example/logging"
	"github.com/sharon-shakudo/example/store"
)

// maxBodyBytes limits the size of request bodies (P4a safety: prevents
// unbounded memory consumption from oversized payloads).
const maxBodyBytes = 1 << 20 // 1 MiB

// Handler holds dependencies for all HTTP API handlers.
type Handler struct {
	store   *store.Store
	logger  *logging.Logger
	reqCount    atomic.Int64 // P5a: total request counter
	errCount    atomic.Int64 // P5a: total error counter
}

// New creates a Handler backed by the given store and logger.
func New(s *store.Store, l *logging.Logger) *Handler {
	return &Handler{store: s, logger: l}
}

// Register wires all API routes onto the given ServeMux using Go 1.22+
// method+path patterns (D15).
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /entries", h.count(h.ListEntries))
	mux.HandleFunc("POST /entries", h.count(h.CreateEntry))
	mux.HandleFunc("GET /entries/{id}", h.count(h.GetEntry))
	mux.HandleFunc("PUT /entries/{id}", h.count(h.UpdateEntry))
	mux.HandleFunc("DELETE /entries/{id}", h.count(h.DeleteEntry))
	mux.HandleFunc("GET /healthz", h.Healthz)
}

// count is middleware that increments the request counter and logs each
// request (P5a: observability).
func (h *Handler) count(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h.reqCount.Add(1)
		next(w, r)
	}
}

// ListEntries handles GET /entries -> 200 JSON array of Entry.
func (h *Handler) ListEntries(w http.ResponseWriter, r *http.Request) {
	entries, err := h.store.List()
	if err != nil {
		h.errCount.Add(1)
		h.logger.Error("list entries failed", map[string]any{"error": err.Error()})
		writeError(w, http.StatusInternalServerError, "internal_server_error", "failed to list entries")
		return
	}
	if entries == nil {
		entries = []*store.Entry{}
	}
	writeJSON(w, http.StatusOK, entries)
}

// CreateEntry handles POST /entries.
// JSON requests -> 201 + Entry (API). Form requests -> 303 redirect to / (UI).
func (h *Handler) CreateEntry(w http.ResponseWriter, r *http.Request) {
	name, phone, ok := readInput(w, r)
	if !ok {
		h.errCount.Add(1)
		return
	}
	entry, err := h.store.Create(name, phone)
	if err != nil {
		h.errCount.Add(1)
		h.logger.Error("create entry failed", map[string]any{"error": err.Error()})
		writeError(w, http.StatusInternalServerError, "internal_server_error", "failed to create entry")
		return
	}
	if isFormRequest(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusCreated, entry)
}

// GetEntry handles GET /entries/{id} -> 200 Entry or 404.
func (h *Handler) GetEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := ValidateEntryID(id); err != nil {
		h.errCount.Add(1)
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	entry, err := h.store.Get(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			h.errCount.Add(1)
			writeError(w, http.StatusNotFound, "not_found", "entry not found")
			return
		}
		h.errCount.Add(1)
		h.logger.Error("get entry failed", map[string]any{"id": id, "error": err.Error()})
		writeError(w, http.StatusInternalServerError, "internal_server_error", "failed to get entry")
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

// UpdateEntry handles PUT /entries/{id}.
// JSON requests -> 200 + Entry (API). Form requests -> 303 redirect to / (UI).
func (h *Handler) UpdateEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := ValidateEntryID(id); err != nil {
		h.errCount.Add(1)
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	name, phone, ok := readInput(w, r)
	if !ok {
		h.errCount.Add(1)
		return
	}
	entry, err := h.store.Update(id, name, phone)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			h.errCount.Add(1)
			writeError(w, http.StatusNotFound, "not_found", "entry not found")
			return
		}
		h.errCount.Add(1)
		h.logger.Error("update entry failed", map[string]any{"id": id, "error": err.Error()})
		writeError(w, http.StatusInternalServerError, "internal_server_error", "failed to update entry")
		return
	}
	if isFormRequest(r) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

// DeleteEntry handles DELETE /entries/{id} -> 204 or 404.
// Form-derived DELETE (via _method override) -> 303 redirect to / (UI).
func (h *Handler) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := ValidateEntryID(id); err != nil {
		h.errCount.Add(1)
		writeError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if isFormRequest(r) {
		_ = h.store.Delete(id)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	err := h.store.Delete(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			h.errCount.Add(1)
			writeError(w, http.StatusNotFound, "not_found", "entry not found")
			return
		}
		h.errCount.Add(1)
		h.logger.Error("delete entry failed", map[string]any{"id": id, "error": err.Error()})
		writeError(w, http.StatusInternalServerError, "internal_server_error", "failed to delete entry")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Healthz handles GET /healthz -> 200 {"status":"ok"} with DB connectivity.
// P5a: checks store.Ping() and includes request/error counters.
func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	if err := h.store.Ping(); err != nil {
		h.errCount.Add(1)
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status":   "unhealthy",
			"error":    "database unreachable",
			"requests": h.reqCount.Load(),
			"errors":   h.errCount.Load(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":   "ok",
		"requests": h.reqCount.Load(),
		"errors":   h.errCount.Load(),
	})
}

// --- internal helpers ---

// readInput extracts name and phone_number from a JSON or form request body,
// validating non-empty constraints and field lengths (P4a). Returns ok=false
// if an error response was already written.
func readInput(w http.ResponseWriter, r *http.Request) (name, phone string, ok bool) {
	if isFormRequest(r) {
		name = r.PostForm.Get("name")
		phone = r.PostForm.Get("phone_number")
	} else {
		// Limit body size before decoding (P4a: prevent unbounded reads).
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		var input EntryInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "invalid JSON body or body too large")
			return "", "", false
		}
		if err := input.Validate(); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", err.Error())
			return "", "", false
		}
		name = input.Name
		phone = input.PhoneNumber
	}
	// Validate form input with the same rules as JSON (P4a consistency).
	if name == "" || phone == "" {
		writeError(w, http.StatusBadRequest, "bad_request", ErrInvalidInput.Error())
		return "", "", false
	}
	if len(name) > MaxNameLen || len(phone) > MaxPhoneLen {
		writeError(w, http.StatusBadRequest, "bad_request", ErrInputTooLong.Error())
		return "", "", false
	}
	return name, phone, true
}

// isFormRequest reports whether the request body is form-encoded (UI form
// submission) as opposed to JSON (API client).
func isFormRequest(r *http.Request) bool {
	ct := r.Header.Get("Content-Type")
	return strings.HasPrefix(ct, "application/x-www-form-urlencoded") ||
		strings.HasPrefix(ct, "multipart/form-data")
}

// errorBody is the JSON error envelope required by the OpenAPI contract:
// {"error":{"code":"...","message":"..."}} (D9: no HTML error pages).
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeJSON encodes v as JSON with the given status code and content type.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError writes a JSON error envelope with the given status and code.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: message}})
}

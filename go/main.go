// Package main is the entrypoint for the phone book service.
//
// P3b: wires the SQLite store, HTTP API handlers, SSR UI, static assets,
// method-override middleware, and starts the HTTP server.
//
// Design decisions (see plans/phone-book-backend-implementation-plan.md):
//   - D4/D5: pure-Go SQLite, single connection, WAL mode.
//   - D9:    fail-fast on missing DB / failed migration (no silent fallbacks).
//   - D15:   net/http + ServeMux Go 1.22+ patterns, no web framework.
package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/sharon-shakudo/example/handlers"
	"github.com/sharon-shakudo/example/store"
	"github.com/sharon-shakudo/example/ui"
)

func main() {
	port := envOrDefault("PORT", "8080")
	dbPath := envOrDefault("DB_PATH", "./phonebook.db")
	staticDir := envOrDefault("STATIC_DIR", "./static")

	// Open store -- fail fast on DB/migration errors (D9).
	s, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open store: %v", err)
	}
	defer s.Close()

	api := handlers.New(s)
	pages, err := ui.New(s)
	if err != nil {
		log.Fatalf("failed to init UI: %v", err)
	}

	mux := http.NewServeMux()

	// API routes (D15: method+path patterns).
	api.Register(mux)

	// SSR UI route (D7) -- exact match on "/".
	mux.HandleFunc("GET /", pages.Index)

	// Static assets -- CSS only (D10: separate file; D6: no go:embed).
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))

	// Method-override middleware wraps the mux so HTML forms can submit
	// PUT/DELETE via a hidden _method field (D10: no inline JS).
	server := &http.Server{
		Addr:         ":" + strings.TrimPrefix(port, ":"),
		Handler:      methodOverride(mux),
		ReadTimeout:  readWriteTimeout,
		WriteTimeout: readWriteTimeout,
		IdleTimeout:  idleTimeout,
	}

	log.Printf("phone-book: listening on %s (DB: %s)", server.Addr, dbPath)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

// envOrDefault returns the env var value or fallback if unset/empty.
func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

const (
	readWriteTimeout = 15 * time.Second
	idleTimeout      = 60 * time.Second
)

// methodOverride converts POST form submissions with a hidden _method field
// into the corresponding HTTP method (PUT or DELETE), enabling HTML forms to
// trigger update and delete actions without JavaScript (D10: no inline JS).
func methodOverride(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			ct := r.Header.Get("Content-Type")
			if strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
				if err := r.ParseForm(); err == nil {
					if m := strings.ToLower(r.PostForm.Get("_method")); m != "" {
						r.Method = strings.ToUpper(m)
					}
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

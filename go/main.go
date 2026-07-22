// Package main is the entrypoint for the phone book service.
//
// P3b: wires the SQLite store, HTTP API handlers, SSR UI, static assets,
// method-override middleware, and starts the HTTP server.
// P4a: adds graceful shutdown, ReadHeaderTimeout, and body size limiting.
//
// Design decisions (see plans/phone-book-backend-implementation-plan.md):
//   - D4/D5: pure-Go SQLite, single connection, WAL mode.
//   - D9:    fail-fast on missing DB / failed migration (no silent fallbacks).
//   - D15:   net/http + ServeMux Go 1.22+ patterns, no web framework.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/sharon-shakudo/example/handlers"
	"github.com/sharon-shakudo/example/store"
	"github.com/sharon-shakudo/example/ui"
)

// maxBodyBytes limits request body size for all routes (P4a safety).
const maxBodyBytes = 1 << 20 // 1 MiB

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

	// Build the middleware chain: body size limit -> method override -> mux.
	handler := limitBodySize(methodOverride(mux))

	server := &http.Server{
		Addr:              ":" + strings.TrimPrefix(port, ":"),
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout, // P4a: prevent slowloris
		ReadTimeout:       readWriteTimeout,
		WriteTimeout:      readWriteTimeout,
		IdleTimeout:       idleTimeout,
	}

	// P4a: graceful shutdown on SIGINT/SIGTERM.
	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("phone-book: listening on %s (DB: %s)", server.Addr, dbPath)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-shutdownCtx.Done()
	log.Println("phone-book: shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("phone-book: forced shutdown: %v", err)
	}
	log.Println("phone-book: stopped")
}

const (
	readWriteTimeout = 15 * time.Second
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
)

// envOrDefault returns the env var value or fallback if unset/empty.
func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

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

// limitBodySize wraps the handler with http.MaxBytesReader to cap request
// body size on all routes (P4a safety: prevents unbounded memory consumption).
func limitBodySize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
	})
}

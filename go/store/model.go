// Package store implements the SQLite persistence layer for phone book entries.
//
// Design decisions (see plans/phone-book-backend-implementation-plan.md):
//   - D4: pure-Go modernc.org/sqlite (no CGo, no C compiler).
//   - D5: single connection, no connection pool.
//   - WAL mode for better read/write concurrency on a single file.
package store

import "time"

// Entry is a phone book entry persisted in SQLite.
// JSON tags drive both the API serialization and the server-side rendered UI (D7).
type Entry struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone_number"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

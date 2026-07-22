package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite" // pure-Go SQLite driver (D4)
)

// ErrNotFound is returned when an entry does not exist.
var ErrNotFound = errors.New("entry not found")

// Store wraps a single SQLite connection (D5: no connection pool).
type Store struct {
	db *sql.DB
}

// schemaSQL is the migration applied on every Open. It is idempotent
// (CREATE TABLE IF NOT EXISTS) so it is safe to run on startup.
const schemaSQL = `
CREATE TABLE IF NOT EXISTS phone_book_entries (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    phone_number TEXT NOT NULL,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);`

// pragmasSQL sets WAL mode and enforces foreign keys.
// D4: WAL mode for better concurrency on a single file.
const pragmasSQL = `
PRAGMA journal_mode=WAL;
PRAGMA foreign_keys=ON;`

// Open creates (or opens) a SQLite database at path, applies pragmas and
// the schema migration, then returns a Store backed by a single connection.
// Failures are returned explicitly — no silent fallbacks (D9).
func Open(path string) (*Store, error) {
	// D5: single connection. modernc.org/sqlite uses "file:" DSN form.
	// SetMaxOpenConns(1) guarantees no concurrent writers from the pool.
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)

	// Verify connectivity immediately (fail fast, D9).
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite %s: %w", path, err)
	}

	// Apply pragmas + schema migration on startup.
	if _, err := db.Exec(pragmasSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply pragmas: %w", err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema migration: %w", err)
	}

	return &Store{db: db}, nil
}

// Close releases the underlying database connection.
func (s *Store) Close() error {
	return s.db.Close()
}
// Ping verifies the database connection is alive (P5a: healthz).
func (s *Store) Ping() error {
	return s.db.Ping()
}

// Create inserts a new entry with a server-generated UUID and timestamps.
func (s *Store) Create(name, phone string) (*Entry, error) {
	now := time.Now().UTC()
	e := &Entry{
		ID:        uuid.NewString(),
		Name:      name,
		Phone:     phone,
		CreatedAt: now,
		UpdatedAt: now,
	}
	_, err := s.db.Exec(
		`INSERT INTO phone_book_entries (id, name, phone_number, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		e.ID, e.Name, e.Phone, e.CreatedAt.Format(time.RFC3339Nano), e.UpdatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return nil, fmt.Errorf("create entry: %w", err)
	}
	return e, nil
}

// Get retrieves a single entry by ID. Returns ErrNotFound if missing.
func (s *Store) Get(id string) (*Entry, error) {
	row := s.db.QueryRow(
		`SELECT id, name, phone_number, created_at, updated_at FROM phone_book_entries WHERE id = ?`, id,
	)
	e, err := scanEntry(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get entry %s: %w", id, err)
	}
	return e, nil
}

// List returns all entries ordered by creation time descending.
func (s *Store) List() ([]*Entry, error) {
	rows, err := s.db.Query(
		`SELECT id, name, phone_number, created_at, updated_at FROM phone_book_entries ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()

	var entries []*Entry
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan entry: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate entries: %w", err)
	}
	return entries, nil
}

// Update modifies an existing entry's name and phone, bumping updated_at.
// Returns ErrNotFound if the entry does not exist.
func (s *Store) Update(id, name, phone string) (*Entry, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := s.db.Exec(
		`UPDATE phone_book_entries SET name = ?, phone_number = ?, updated_at = ? WHERE id = ?`,
		name, phone, now, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update entry %s: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("update entry %s rows affected: %w", id, err)
	}
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.Get(id)
}

// Delete removes an entry by ID. Returns ErrNotFound if it does not exist.
func (s *Store) Delete(id string) error {
	res, err := s.db.Exec(`DELETE FROM phone_book_entries WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete entry %s: %w", id, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete entry %s rows affected: %w", id, err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// scanner abstracts *sql.Row and *sql.Rows for shared scan logic.
type scanner interface {
	Scan(dest ...any) error
}

func scanEntry(sc scanner) (*Entry, error) {
	var e Entry
	var createdStr, updatedStr string
	if err := sc.Scan(&e.ID, &e.Name, &e.Phone, &createdStr, &updatedStr); err != nil {
		return nil, err
	}
	created, err := time.Parse(time.RFC3339Nano, createdStr)
	if err != nil {
		return nil, fmt.Errorf("parse created_at %q: %w", createdStr, err)
	}
	updated, err := time.Parse(time.RFC3339Nano, updatedStr)
	if err != nil {
		return nil, fmt.Errorf("parse updated_at %q: %w", updatedStr, err)
	}
	e.CreatedAt = created
	e.UpdatedAt = updated
	return &e, nil
}

package store

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

// newTestStore opens a Store backed by a temp-file SQLite database and
// returns it with a cleanup function that closes the connection.
// Teardown removes the DB file (and WAL/SHM sidecars) on completion.
func newTestStore(t *testing.T) (*Store, func()) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")

	st, err := Open(path)
	if err != nil {
		t.Fatalf("Open(%s): %v", path, err)
	}
	cleanup := func() {
		if err := st.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}
	return st, cleanup
}

func TestOpen_RunsMigration(t *testing.T) {
	// Opening a fresh DB should create the phone_book_entries table.
	st, cleanup := newTestStore(t)
	defer cleanup()

	var name string
	err := st.db.QueryRow(
		`SELECT name FROM sqlite_master WHERE type='table' AND name='phone_book_entries'`,
	).Scan(&name)
	if err != nil {
		t.Fatalf("migration did not create table: %v", err)
	}
	if name != "phone_book_entries" {
		t.Fatalf("unexpected table name: %s", name)
	}
}

func TestOpen_WALMode(t *testing.T) {
	// D4: WAL mode must be enabled on open.
	st, cleanup := newTestStore(t)
	defer cleanup()

	var mode string
	err := st.db.QueryRow(`PRAGMA journal_mode`).Scan(&mode)
	if err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if mode != "wal" {
		t.Fatalf("expected journal_mode=wal, got %s", mode)
	}
}

func TestOpen_SingleConnection(t *testing.T) {
	// D5: the connection pool must be limited to 1 open connection.
	st, cleanup := newTestStore(t)
	defer cleanup()

	stats := st.db.Stats()
	if stats.MaxOpenConnections != 1 {
		t.Fatalf("expected MaxOpenConnections=1, got %d", stats.MaxOpenConnections)
	}

	// Sequential CRUD on the single connection must work.
	e, err := st.Create("Alice", "555-0001")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := st.Get(e.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Name != "Alice" {
		t.Fatalf("expected name Alice, got %s", got.Name)
	}
}
func TestCreate_AssignsUUIDAndTimestamps(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	e, err := st.Create("Bob", "555-1234")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if e.ID == "" {
		t.Fatal("ID should be non-empty UUID")
	}
	if e.Name != "Bob" {
		t.Fatalf("Name = %q, want Bob", e.Name)
	}
	if e.Phone != "555-1234" {
		t.Fatalf("Phone = %q, want 555-1234", e.Phone)
	}
	if e.CreatedAt.IsZero() {
		t.Fatal("CreatedAt should be set")
	}
	if e.UpdatedAt.IsZero() {
		t.Fatal("UpdatedAt should be set")
	}
	if !e.CreatedAt.Equal(e.UpdatedAt) {
		t.Fatalf("CreatedAt (%v) != UpdatedAt (%v) on create", e.CreatedAt, e.UpdatedAt)
	}
}

func TestGet_RoundTrip(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	created, err := st.Create("Carol", "555-5678")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := st.Get(created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("ID = %q, want %q", got.ID, created.ID)
	}
	if got.Name != "Carol" {
		t.Fatalf("Name = %q, want Carol", got.Name)
	}
	if got.Phone != "555-5678" {
		t.Fatalf("Phone = %q, want 555-5678", got.Phone)
	}
}

func TestGet_NotFound(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	_, err := st.Get("nonexistent-uuid")
	if err == nil {
		t.Fatal("Get with nonexistent ID should error")
	}
	if err != ErrNotFound {
		t.Fatalf("Get nonexistent = %v, want ErrNotFound", err)
	}
}

func TestList_OrdersByCreatedAtDesc(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	// Create two entries with a gap so ordering is deterministic.
	first, err := st.Create("First", "555-1111")
	if err != nil {
		t.Fatalf("Create first: %v", err)
	}
	time.Sleep(10 * time.Millisecond)
	second, err := st.Create("Second", "555-2222")
	if err != nil {
		t.Fatalf("Create second: %v", err)
	}

	entries, err := st.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("List returned %d entries, want 2", len(entries))
	}
	// DESC order: most recent first.
	if entries[0].ID != second.ID {
		t.Fatalf("entries[0].ID = %q, want %q (Second)", entries[0].ID, second.ID)
	}
	if entries[1].ID != first.ID {
		t.Fatalf("entries[1].ID = %q, want %q (First)", entries[1].ID, first.ID)
	}
}

func TestList_Empty(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	entries, err := st.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if entries != nil && len(entries) != 0 {
		t.Fatalf("List on empty DB = %v, want nil/empty", entries)
	}
}

func TestUpdate_ModifiesFieldsAndBumpsTimestamp(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	created, err := st.Create("Dave", "555-9999")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	time.Sleep(10 * time.Millisecond)

	updated, err := st.Update(created.ID, "David", "555-0000")
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "David" {
		t.Fatalf("Name = %q, want David", updated.Name)
	}
	if updated.Phone != "555-0000" {
		t.Fatalf("Phone = %q, want 555-0000", updated.Phone)
	}
	// updated_at must be strictly after created_at.
	if !updated.UpdatedAt.After(created.CreatedAt) {
		t.Fatalf("UpdatedAt (%v) not after CreatedAt (%v)", updated.UpdatedAt, created.CreatedAt)
	}
	// created_at must be unchanged.
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("CreatedAt changed: was %v, now %v", created.CreatedAt, updated.CreatedAt)
	}
}

func TestUpdate_NotFound(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	_, err := st.Update("nonexistent-uuid", "X", "Y")
	if err == nil {
		t.Fatal("Update nonexistent should error")
	}
	if err != ErrNotFound {
		t.Fatalf("Update nonexistent = %v, want ErrNotFound", err)
	}
}

func TestDelete_RemovesRow(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	e, err := st.Create("Eve", "555-3333")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := st.Delete(e.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	// Confirm it's gone.
	_, err = st.Get(e.ID)
	if err != ErrNotFound {
		t.Fatalf("Get after Delete = %v, want ErrNotFound", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	err := st.Delete("nonexistent-uuid")
	if err == nil {
		t.Fatal("Delete nonexistent should error")
	}
	if err != ErrNotFound {
		t.Fatalf("Delete nonexistent = %v, want ErrNotFound", err)
	}
}

func TestCRUD_FullRoundTrip(t *testing.T) {
	st, cleanup := newTestStore(t)
	defer cleanup()

	// Create
	e, err := st.Create("Frank", "555-4444")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Read
	got, err := st.Get(e.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Name != "Frank" {
		t.Fatalf("Name = %q, want Frank", got.Name)
	}

	// Update
	_, err = st.Update(e.ID, "Frankie", "555-5555")
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	// Verify update persisted
	got, err = st.Get(e.ID)
	if err != nil {
		t.Fatalf("Get after Update: %v", err)
	}
	if got.Name != "Frankie" || got.Phone != "555-5555" {
		t.Fatalf("after Update: Name=%q Phone=%q, want Frankie/555-5555", got.Name, got.Phone)
	}

	// Delete
	if err := st.Delete(e.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	// Verify delete persisted
	_, err = st.Get(e.ID)
	if err != ErrNotFound {
		t.Fatalf("Get after Delete = %v, want ErrNotFound", err)
	}
}

// Ensure sql.DB is used (avoids unused import in certain build configs).
var _ = sql.ErrNoRows

package sqlite

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestMigrateTwice(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	files := os.DirFS("../migrations/sqlite")

	if err := Migrate(db, files); err != nil {
		t.Fatalf("first migration failed: %v", err)
	}

	if err := Migrate(db, files); err != nil {
		t.Fatalf("second migration failed: %v", err)
	}
}

func TestForeignKeys(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	var enabled int

	err = db.QueryRow("PRAGMA foreign_keys").Scan(&enabled)
	if err != nil {
		t.Fatalf("query foreign keys: %v", err)
	}

	if enabled != 1 {
		t.Fatalf("expected foreign_keys=1, got %d", enabled)
	}
}

func TestConcurrentWrites(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE test_writes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make(chan error, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			_, err := db.Exec(
				"INSERT INTO test_writes (value) VALUES (?)",
				"test",
			)
			errs <- err
		}()
	}

	close(start)
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Errorf("concurrent write failed: %v", err)
		}
	}

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM test_writes").Scan(&count)
	if err != nil {
		t.Fatalf("count rows: %v", err)
	}

	if count != 2 {
		t.Fatalf("expected 2 rows, got %d", count)
	}
}

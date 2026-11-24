package sqlite

import (
	"io/fs"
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

	upFiles, err := fs.Glob(files, "*.up.sql")
	if err != nil {
		t.Fatalf("list migration files: %v", err)
	}

	var version int
	var dirty bool

	err = db.QueryRow(
		"SELECT version, dirty FROM schema_migrations",
	).Scan(&version, &dirty)
	if err != nil {
		t.Fatalf("query schema_migrations: %v", err)
	}

	if version != len(upFiles) || dirty {
		t.Fatalf(
			"expected version %d and dirty false, got %d and %v",
			len(upFiles), version, dirty,
		)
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
	const (
		goroutines         = 20
		writesPerGoroutine = 50
	)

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
	errs := make(chan error, goroutines)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			<-start

			for j := 0; j < writesPerGoroutine; j++ {
				_, err := db.Exec(
					"INSERT INTO test_writes (value) VALUES (?)",
					"test",
				)
				if err != nil {
					errs <- err
					return
				}
			}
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

	if want := goroutines * writesPerGoroutine; count != want {
		t.Fatalf("expected %d rows, got %d", want, count)
	}
}

package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	_ "github.com/mattn/go-sqlite3"
)

// Open initializes a SQLite database connection.
func Open(path string) (*sql.DB, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}

	params := url.Values{}
	params.Set("_foreign_keys", "on")
	params.Set("_busy_timeout", "5000")
	params.Set("_journal_mode", "WAL")

	uri := url.URL{
		Scheme:   "file",
		Path:     absPath,
		RawQuery: params.Encode(),
	}

	dsn := uri.String()

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite database: %w", err)
	}

	return db, nil
}

// Migrate applies all pending database migrations.
// The caller retains ownership of the database and filesystem.
func Migrate(db *sql.DB, files fs.FS) error {
	source, err := iofs.New(files, ".")
	if err != nil {
		return fmt.Errorf("initialize migration source: %w", err)
	}

	driver, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		return fmt.Errorf("initialize migration driver: %w", err)
	}

	m, err := migrate.NewWithInstance(
		"iofs", source, "sqlite3", driver,
	)
	if err != nil {
		return fmt.Errorf("initialize migrator: %w", err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			return nil
		}

		version, dirty, versionErr := m.Version()
		if versionErr != nil {
			return fmt.Errorf(
				"migration failed (version unavailable: %v): %w",
				versionErr, err,
			)
		}

		return fmt.Errorf(
			"migration failed at version %d (dirty=%t): %w",
			version, dirty, err,
		)
	}

	return nil
}

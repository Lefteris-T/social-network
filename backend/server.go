package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"social-network/internal/db/sqlite"
)

//go:embed internal/db/migrations/sqlite/*.sql
var migrations embed.FS

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	port := getEnv("PORT", "8080")
	dataDir := getEnv("DATA_DIR", "data")
	dbPath := filepath.Join(dataDir, "social-network.db")
	uploadsDir := filepath.Join(dataDir, "uploads")

	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		return fmt.Errorf("create uploads directory: %w", err)
	}

	db, err := sqlite.Open(dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	migrationFiles, err := fs.Sub(
		migrations, "internal/db/migrations/sqlite",
	)
	if err != nil {
		return fmt.Errorf("locate migrations: %w", err)
	}

	if err := sqlite.Migrate(db, migrationFiles); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", health)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	if ctx.Err() != nil {
		return nil
	}

	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen on port %s: %w", port, err)
	}

	serverErr := make(chan error, 1)

	log.Printf("listening on :%s, database: %s", port, dbPath)

	go func() {
		serverErr <- server.Serve(listener)
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server: %w", err)
		}
		return nil

	case <-ctx.Done():
		log.Println("shutting down server")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		server.Close()
		return fmt.Errorf("graceful shutdown: %w", err)
	}

	log.Println("server stopped successfully")

	return nil
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// getEnv returns an environment variable or its fallback value.
func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

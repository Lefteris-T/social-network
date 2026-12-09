package app

import (
	"bytes"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	maxFormSize  = 11 << 20 // 11 MiB
	maxImageSize = 10 << 20 // 10 MiB
)

// After a successful parse, the caller must defer r.MultipartForm.RemoveAll().
func readForm(w http.ResponseWriter, r *http.Request) bool {
	limited := http.MaxBytesReader(w, r.Body, maxFormSize)
	defer limited.Close()
	body, err := io.ReadAll(limited)
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "Request body is too large.", nil)
		} else {
			writeError(w, http.StatusBadRequest, "Invalid multipart form.", nil)
		}
		return false
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	if err := r.ParseMultipartForm(maxFormSize); err != nil {
		if r.MultipartForm != nil {
			if cleanupErr := r.MultipartForm.RemoveAll(); cleanupErr != nil {
				log.Printf("remove multipart temporary files: %v", cleanupErr)
			}
		}
		writeError(w, http.StatusBadRequest, "Invalid multipart form.", nil)
		return false
	}

	return true
}

// imageSave stores an optional image and returns false after an error response.
func imageSave(w http.ResponseWriter, r *http.Request, field string) (string, bool) {
	file, _, err := r.FormFile(field)

	if errors.Is(err, http.ErrMissingFile) {
		return "", true
	}

	if err != nil {
		msg := "Invalid image upload."
		writeError(w, http.StatusBadRequest, msg, map[string]string{field: msg})
		return "", false
	}
	defer file.Close()

	// Read at most 10 MiB plus one byte.
	content, err := io.ReadAll(io.LimitReader(file, maxImageSize+1))
	if err != nil {
		log.Printf("read uploaded image: %v", err)
		writeError(w, http.StatusInternalServerError,
			"Failed to read uploaded image.", nil)
		return "", false
	}

	if len(content) > maxImageSize {
		msg := "Image is too large."
		writeError(w, http.StatusRequestEntityTooLarge, msg, map[string]string{field: msg})
		return "", false
	}

	// Detect the file type from its content.
	var extension string

	switch http.DetectContentType(content) {
	case "image/jpeg":
		extension = ".jpg"
	case "image/png":
		extension = ".png"
	case "image/gif":
		extension = ".gif"
	default:
		msg := "Only JPEG, PNG and GIF images are allowed."
		writeError(w, http.StatusUnsupportedMediaType, msg, map[string]string{field: msg})
		return "", false
	}

	// Generate a server-controlled filename.
	name := uuid.NewString() + extension
	path := filepath.Join(dataDir, "uploads", name)

	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		log.Printf("create uploaded image: %v", err)
		writeError(w, http.StatusInternalServerError,
			"Failed to save uploaded image.", nil)
		return "", false
	}
	n, writeErr := out.Write(content)
	closeErr := out.Close()
	if writeErr != nil || n != len(content) || closeErr != nil {
		if writeErr != nil {
			log.Printf("write uploaded image: %v", writeErr)
		} else if n != len(content) {
			log.Printf("write uploaded image: %v", io.ErrShortWrite)
		}
		if closeErr != nil {
			log.Printf("close uploaded image: %v", closeErr)
		}
		if cleanupErr := os.Remove(path); cleanupErr != nil {
			log.Printf("remove incomplete image: %v", cleanupErr)
		}
		writeError(w, http.StatusInternalServerError,
			"Failed to save uploaded image.", nil)
		return "", false
	}

	return name, true
}

// validImageName accepts canonical generated UUID filenames and image extensions.
func validImageName(name string) bool {
	extension := filepath.Ext(name)

	switch extension {
	case ".jpg", ".png", ".gif":
	default:
		return false
	}

	id := strings.TrimSuffix(name, extension)

	parsed, err := uuid.Parse(id)
	if err != nil {
		return false
	}

	return parsed.String() == id && parsed.Version() == 4
}

// imageDelete removes an image; a missing or empty filename needs no cleanup.
func imageDelete(name string) error {
	if name == "" {
		return nil
	}

	if !validImageName(name) {
		return errors.New("invalid image filename")
	}

	path := filepath.Join(dataDir, "uploads", name)

	err := os.Remove(path)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return err
}

// imageCleanup removes uploads that are no longer referenced by any database row.
// Very recent files are left alone because an upload may have been saved just before
// its owning row is inserted by another request.
func imageCleanup() {
	used := make(map[string]struct{})
	rows, err := db.Query(`
		SELECT avatar FROM users WHERE avatar IS NOT NULL
		UNION
		SELECT image FROM posts WHERE image IS NOT NULL
		UNION
		SELECT image FROM comments WHERE image IS NOT NULL`)
	if err != nil {
		log.Printf("image cleanup: list used images: %v", err)
		return
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			log.Printf("image cleanup: scan used image: %v", err)
			rows.Close()
			return
		}
		used[name] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		log.Printf("image cleanup: read used images: %v", err)
		rows.Close()
		return
	}
	if err := rows.Close(); err != nil {
		log.Printf("image cleanup: close used images: %v", err)
		return
	}

	uploads := filepath.Join(dataDir, "uploads")
	entries, err := os.ReadDir(uploads)
	if err != nil {
		log.Printf("image cleanup: read uploads: %v", err)
		return
	}
	cutoff := time.Now().Add(-time.Minute)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if _, ok := used[entry.Name()]; ok {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			log.Printf("image cleanup: stat %q: %v", entry.Name(), err)
			continue
		}
		if !info.Mode().IsRegular() || info.ModTime().After(cutoff) {
			continue
		}
		if err := os.Remove(filepath.Join(uploads, entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("image cleanup: remove %q: %v", entry.Name(), err)
		}
	}
}

// imageContentWriter converts ServeContent's errors before they are committed.
type imageContentWriter struct {
	http.ResponseWriter
	errorWritten bool
	committed    bool
}

func (w *imageContentWriter) WriteHeader(status int) {
	if w.committed {
		return
	}
	if status >= 400 {
		w.errorWritten = true
		w.committed = true
		message := http.StatusText(status)
		w.Header().Del("Content-Length")
		writeError(w.ResponseWriter, status, message, nil)
		return
	}
	if status >= 200 || status == http.StatusSwitchingProtocols {
		w.committed = true
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *imageContentWriter) Write(p []byte) (int, error) {
	if w.errorWritten {
		return len(p), nil
	}
	w.committed = true
	return w.ResponseWriter.Write(p)
}

// imageServe sends a named image or a JSON error.
func imageServe(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	if !validImageName(name) {
		writeError(w, http.StatusNotFound,
			"Image not found.", nil)
		return
	}

	// Same answer as a missing file: the viewer cannot tell
	// whether a hidden image exists.
	if !canSeeImage(sessionUserID(r), name) {
		writeError(w, http.StatusNotFound,
			"Image not found.", nil)
		return
	}

	path := filepath.Join(dataDir, "uploads", name)

	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		writeError(w, http.StatusNotFound,
			"Image not found.", nil)
		return
	}

	if err != nil {
		log.Printf("open image: %v", err)
		writeError(w, http.StatusInternalServerError,
			"Failed to open image.", nil)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		log.Printf("stat image: %v", err)
		writeError(w, http.StatusInternalServerError,
			"Failed to read image information.", nil)
		return
	}

	if !info.Mode().IsRegular() {
		writeError(w, http.StatusNotFound,
			"Image not found.", nil)
		return
	}

	switch filepath.Ext(name) {
	case ".jpg":
		w.Header().Set("Content-Type", "image/jpeg")
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".gif":
		w.Header().Set("Content-Type", "image/gif")
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")

	http.ServeContent(&imageContentWriter{ResponseWriter: w}, r, name, info.ModTime(), file)
}

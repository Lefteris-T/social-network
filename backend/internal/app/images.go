package app

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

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
			_ = r.MultipartForm.RemoveAll()
		}
		writeError(w, http.StatusBadRequest, "Invalid multipart form.", nil)
		return false
	}

	return true
}
func imageSave(w http.ResponseWriter, r *http.Request, field string) (string, bool) {
	file, _, err := r.FormFile(field)

	if errors.Is(err, http.ErrMissingFile) {
		return "", true
	}

	if err != nil {
		writeError(w, http.StatusBadRequest,
			"Invalid image upload.", nil)
		return "", false
	}
	defer file.Close()

	// Read at most 10 MiB plus one byte.
	content, err := io.ReadAll(io.LimitReader(file, maxImageSize+1))
	if err != nil {
		writeError(w, http.StatusInternalServerError,
			"Failed to read uploaded image.", nil)
		return "", false
	}

	if len(content) > maxImageSize {
		writeError(w, http.StatusRequestEntityTooLarge,
			"Image is too large.", nil)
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
		writeError(w, http.StatusUnsupportedMediaType,
			"Only JPEG, PNG and GIF images are allowed.", nil)
		return "", false
	}

	// Generate a server-controlled filename.
	name := uuid.NewString() + extension
	path := filepath.Join(dataDir, "uploads", name)

	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		writeError(w, http.StatusInternalServerError,
			"Failed to save uploaded image.", nil)
		return "", false
	}
	n, writeErr := out.Write(content)
	closeErr := out.Close()
	if writeErr != nil || n != len(content) || closeErr != nil {
		_ = os.Remove(path)
		writeError(w, http.StatusInternalServerError,
			"Failed to save uploaded image.", nil)
		return "", false
	}

	return name, true
}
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

func imageServe(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	if !validImageName(name) {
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
		writeError(w, http.StatusInternalServerError,
			"Failed to open image.", nil)
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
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

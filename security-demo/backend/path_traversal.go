package backend

import (
	"net/http"
	"os"
	"path/filepath"
)

// ReadFileHandler allows path traversal via unsanitized file parameter.
func ReadFileHandler(baseDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filename := r.URL.Query().Get("file")
		fullPath := filepath.Join(baseDir, filename)

		content, err := os.ReadFile(fullPath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Write(content)
	}
}

// DownloadConfig serves arbitrary files without path validation.
func DownloadConfig(w http.ResponseWriter, r *http.Request) {
	path := r.FormValue("path")
	data, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Disposition", "attachment; filename=config")
	w.Write(data)
}

package app

import (
	"mime"
	"path/filepath"
	"strings"
)

func fileIcon(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".txt", ".rtf":
		return "file-text"
	case ".js", ".ts", ".py", ".go", ".html", ".css", ".json", ".sh", ".java", ".kt", ".swift", ".rs", ".c", ".cpp":
		return "file-code"
	case ".csv", ".tsv":
		return "database"
	}
	return "file"
}

func mimeOf(name string) string {
	if t := mime.TypeByExtension(filepath.Ext(name)); t != "" {
		return t
	}
	return "text/plain"
}

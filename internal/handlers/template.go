package handlers

import (
	"path/filepath"
	"runtime"
)

func templatePath(file string) string {
	_, currentFile, _, _ := runtime.Caller(0)

	root := filepath.Join(
		filepath.Dir(currentFile),
		"..",
		"..",
		"templates",
	)

	return filepath.Join(root, file)
}

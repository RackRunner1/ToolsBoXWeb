package files

import (
	"os"
	"path/filepath"
)

func openedFilePathFallback(f *os.File) (string, error) {
	resolved, err := filepath.EvalSymlinks(f.Name())
	if err != nil {
		return "", err
	}
	openedInfo, err := f.Stat()
	if err != nil {
		return "", err
	}
	resolvedInfo, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if !os.SameFile(openedInfo, resolvedInfo) {
		return "", errOpenedChange
	}
	return resolved, nil
}

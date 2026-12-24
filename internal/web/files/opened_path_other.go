//go:build !linux

package files

import "os"

func openedFilePath(f *os.File) (string, error) {
	return openedFilePathFallback(f)
}

//go:build linux

package files

import (
	"os"
	"strconv"
)

func openedFilePath(f *os.File) (string, error) {
	path, err := os.Readlink("/proc/self/fd/" + strconv.FormatUint(uint64(f.Fd()), 10))
	if err == nil {
		return path, nil
	}
	return openedFilePathFallback(f)
}

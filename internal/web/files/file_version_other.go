//go:build !linux

package files

import "os"

type fileVersion struct {
	ctime int64
	ino   uint64
	dev   uint64
}

func versionOf(os.FileInfo) fileVersion {
	return fileVersion{}
}

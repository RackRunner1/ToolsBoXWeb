//go:build linux

package files

import (
	"os"
	"syscall"
)

type fileVersion struct {
	ctime int64
	ino   uint64
	dev   uint64
}

func versionOf(info os.FileInfo) fileVersion {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fileVersion{}
	}
	return fileVersion{
		ctime: stat.Ctim.Nano(),
		ino:   uint64(stat.Ino),
		dev:   uint64(stat.Dev),
	}
}

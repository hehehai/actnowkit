//go:build windows

package hfhub

import (
	"math"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// freeBytes is the space available to the user on the volume of dir (or
// of its nearest existing parent), -1 when unknown.
func freeBytes(dir string) int64 {
	if dir == "" {
		return -1
	}
	for p := filepath.Clean(dir); p != ""; {
		ptr, err := windows.UTF16PtrFromString(p)
		if err != nil {
			return -1
		}
		var avail, tot, totFree uint64
		if windows.GetDiskFreeSpaceEx(ptr, &avail, &tot, &totFree) == nil {
			if avail > math.MaxInt64 {
				return math.MaxInt64
			}
			return int64(avail)
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		p = parent
	}
	return -1
}

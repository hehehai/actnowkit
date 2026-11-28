//go:build windows

package hfhub

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

func isSharingError(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_ACCESS_DENIED)
}

// renameReplace renames src to dst, retrying briefly on transient Windows
// sharing violations (e.g. a concurrent reader checking .incomplete.parts or
// an indexer briefly inspecting the file).
func renameReplace(src, dst string) error {
	delay := 5 * time.Millisecond
	var err error
	for i := range 6 {
		err = os.Rename(src, dst)
		if err == nil || !isSharingError(err) {
			return err
		}
		if i < 5 {
			time.Sleep(delay)
			delay *= 2
		}
	}
	return err
}

func removeFile(path string) error {
	delay := 5 * time.Millisecond
	var err error
	for i := range 6 {
		err = os.Remove(path)
		if err == nil || os.IsNotExist(err) || !isSharingError(err) {
			return err
		}
		if i < 5 {
			time.Sleep(delay)
			delay *= 2
		}
	}
	return err
}

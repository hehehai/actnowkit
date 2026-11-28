//go:build !windows

package hfhub

import "os"

func renameReplace(src, dst string) error {
	return os.Rename(src, dst)
}

func removeFile(path string) error {
	return os.Remove(path)
}

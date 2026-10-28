//go:build linux

package main

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func canonicalPathKey(path string) string { return path }

func lockCatalogFile(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return func() { unix.Flock(int(f.Fd()), unix.LOCK_UN); f.Close() }, nil
}

func replaceCatalogFile(source, target string) error {
	if err := os.Rename(source, target); err != nil {
		return err
	}
	return syncCatalogDirectory(filepath.Dir(target))
}

func isCatalogReparse(_ string, info os.FileInfo) bool { return info.Mode()&os.ModeSymlink != 0 }

func syncCatalogDirectory(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var catalogHeldLocks = struct {
	sync.Mutex
	paths map[string]bool
}{paths: map[string]bool{}}

func updateLockPath(kind, path string) string {
	key := canonicalPathKey(path)
	hash := sha256.Sum256([]byte(kind + ":" + key))
	return filepath.Join(os.TempDir(), fmt.Sprintf("das-i18n-catalog-%x.lock", hash))
}

// Lock files stay in the OS temporary directory. Kernel locks are released on
// process exit, and -check creates no files inside the repository.
func acquireUpdateLocks(root, destination string, check bool) (func(), error) {
	root, err := cleanAbsolute(root)
	if err != nil {
		return nil, err
	}
	destination, err = cleanAbsolute(destination)
	if err != nil {
		return nil, err
	}
	var releases []func()
	for _, path := range []string{updateLockPath("workspace", root), updateLockPath("destination", destination)} {
		release, err := acquireCatalogLock(path)
		if err != nil {
			for i := len(releases) - 1; i >= 0; i-- {
				releases[i]()
			}
			return nil, fmt.Errorf("目录生成任务正在运行，或无法取得锁：%w", err)
		}
		releases = append(releases, release)
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			for i := len(releases) - 1; i >= 0; i-- {
				releases[i]()
			}
		})
	}, nil
}

func acquireCatalogLock(path string) (func(), error) {
	catalogHeldLocks.Lock()
	defer catalogHeldLocks.Unlock()
	if catalogHeldLocks.paths[path] {
		return nil, fmt.Errorf("锁已占用：%s", path)
	}
	unlock, err := lockCatalogFile(path)
	if err != nil {
		return nil, err
	}
	catalogHeldLocks.paths[path] = true
	var once sync.Once
	return func() {
		once.Do(func() {
			catalogHeldLocks.Lock()
			defer catalogHeldLocks.Unlock()
			unlock()
			delete(catalogHeldLocks.paths, path)
		})
	}, nil
}

func lockRecoveryDestination(destination string) (func(), error) {
	path := updateLockPath("destination", destination)
	catalogHeldLocks.Lock()
	held := catalogHeldLocks.paths[path]
	catalogHeldLocks.Unlock()
	if held {
		return func() {}, nil
	}
	return acquireCatalogLock(path)
}

func cleanAbsolute(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}

func validDigest(s string) bool {
	if len(s) != 64 {
		return false
	}
	return strings.IndexFunc(s, func(r rune) bool { return !(r >= '0' && r <= '9') && !(r >= 'a' && r <= 'f') }) == -1
}

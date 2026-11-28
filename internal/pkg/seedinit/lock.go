package seedinit

import (
	"fmt"
	"os"
	"path/filepath"

	"gorm.io/gorm"
)

// LockDatabase uses SQLite's resolved main filename, not the unparsed configuration.
// The sidecar is intentionally retained: unlinking it would permit two live locks.
func LockDatabase(db *gorm.DB) (func(), error) {
	var databases []struct {
		Name string
		File string
	}
	if err := db.Raw("PRAGMA database_list").Scan(&databases).Error; err != nil {
		return nil, err
	}
	filename := ""
	for _, d := range databases {
		if d.Name == "main" {
			filename = d.File
		}
	}
	if filename == "" {
		return nil, fmt.Errorf("seed initialization: initialization requires a file-backed SQLite database")
	}
	path, err := filepath.EvalSymlinks(filename)
	if err != nil {
		return nil, err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path+".seed.lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(f); err != nil {
		f.Close()
		return nil, fmt.Errorf("seed initialization: another initializer holds the database lock: %w", err)
	}
	return func() { unlockFile(f); f.Close() }, nil
}

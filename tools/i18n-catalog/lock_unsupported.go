//go:build !windows && !linux

package main

import (
	"fmt"
	"os"
	"runtime"
)

func canonicalPathKey(path string) string { return path }
func lockCatalogFile(string) (func(), error) {
	return nil, fmt.Errorf("目录安全更新暂不支持 %s；请使用 Windows 或 Linux", runtime.GOOS)
}
func replaceCatalogFile(string, string) error {
	return fmt.Errorf("目录安全更新暂不支持 %s", runtime.GOOS)
}
func isCatalogReparse(_ string, info os.FileInfo) bool { return info.Mode()&os.ModeSymlink != 0 }
func syncCatalogDirectory(string) error {
	return fmt.Errorf("目录安全更新暂不支持 %s", runtime.GOOS)
}

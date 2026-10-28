package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"git.utapp.cn/das-go/internal/pkg/i18n"
)

// Export into a new sibling staging directory and rename the complete directory.
// Refusing replacement prevents accidentally rewriting a mounted candidate set.
func exportServiceManifests(catalog *i18n.Catalog, services []string, revision, destination string, check bool) error {
	files := make(map[string][]byte, len(services))
	for _, service := range services {
		manifest, err := i18n.NewServiceManifest(catalog, service, revision)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return err
		}
		data = append(data, '\n')
		if _, err := i18n.ParseServiceManifest(data, service); err != nil {
			return err
		}
		files[service+".json"] = data
	}
	if check {
		for name, expected := range files {
			actual, err := os.ReadFile(filepath.Join(destination, name))
			if err != nil || !bytes.Equal(actual, expected) {
				return fmt.Errorf("service catalog differs: %s", name)
			}
		}
		return nil
	}
	if _, err := os.Stat(destination); err == nil {
		return fmt.Errorf("export directory already exists; use a new staging directory or -check: %s", destination)
	} else if !os.IsNotExist(err) {
		return err
	}
	parent := filepath.Dir(destination)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".i18n-catalog-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(stage, name), data, 0644); err != nil {
			return err
		}
	}
	return os.Rename(stage, destination)
}

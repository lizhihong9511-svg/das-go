package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"git.utapp.cn/das-go/internal/pkg/i18n"
	"git.utapp.cn/das-go/tools/i18n-catalog/scanner"
)

const embeddedRelativePath = "internal/pkg/i18n/catalog_data.json.gz"

func runCatalogUpdate(root, destination string, services []string, revision string, check bool, stdout io.Writer, scan func(string) (*scanner.Catalog, error)) error {
	var err error
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	if !filepath.IsAbs(destination) {
		destination = filepath.Join(root, destination)
	}
	destination = filepath.Clean(destination)
	// Validate the selection before acquiring locks or inspecting source.
	seen := map[string]bool{}
	for _, service := range services {
		known := false
		for _, candidate := range i18n.CatalogServiceCodes() {
			known = known || service == candidate
		}
		if !known || seen[service] {
			return fmt.Errorf("invalid or duplicate service: %q", service)
		}
		seen[service] = true
	}
	if len(services) == 0 {
		return fmt.Errorf("at least one service is required")
	}
	release, err := acquireUpdateLocks(root, destination, check)
	if err != nil {
		return err
	}
	defer release()
	if err := recoverCatalogUpdate(root, check); err != nil {
		return err
	}
	if revision == "" && !check {
		revision, err = sourceRevision(root)
		if err != nil {
			return err
		}
	}
	scanned, err := scan(root)
	if err != nil {
		return fmt.Errorf("scan catalog: %w", err)
	}
	data, err := json.MarshalIndent(scanned, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	var catalog i18n.Catalog
	if err := json.Unmarshal(data, &catalog); err != nil {
		return err
	}
	files, revisions, err := prepareUpdateFiles(root, destination, &catalog, data, services, revision, check)
	if err != nil {
		return err
	}
	if check {
		for _, file := range files {
			actual, err := readLimitedFile(file.Path, 32<<20)
			if err != nil || !bytes.Equal(actual, file.Data) {
				return fmt.Errorf("catalog differs from current source: %s", file.Path)
			}
		}
	} else if err := commitCatalogUpdate(root, files); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "内嵌目录校验成功；path=%s bytes=%d checked=%t\n", files[0].Path, len(files[0].Data), check)
	for index, service := range services {
		file := files[index+1]
		fmt.Fprintf(stdout, "服务目录校验成功；service=%s path=%s buildRevision=%s bytes=%d checked=%t\n", service, file.Path, revisions[service], len(file.Data), check)
	}
	return nil
}

func prepareUpdateFiles(root, destination string, catalog *i18n.Catalog, embedded []byte, services []string, revision string, check bool) ([]updateFile, map[string]string, error) {
	if len(embedded) > 32<<20 {
		return nil, nil, fmt.Errorf("embedded catalog exceeds 32 MiB uncompressed limit")
	}
	canonical, err := i18n.CanonicalCatalog(catalog)
	if err != nil || canonical.Version != catalog.Version {
		return nil, nil, fmt.Errorf("invalid scanned catalog content or version: %v", err)
	}
	var unpacked i18n.Catalog
	if err := json.Unmarshal(embedded, &unpacked); err != nil {
		return nil, nil, err
	}
	parsedEmbedded, err := i18n.CanonicalCatalog(&unpacked)
	if err != nil || parsedEmbedded.Version != canonical.Version || unpacked.Version != canonical.Version {
		return nil, nil, fmt.Errorf("embedded content does not match scanned catalog")
	}
	var packed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&packed, gzip.BestCompression)
	if err != nil {
		return nil, nil, err
	}
	if _, err := writer.Write(embedded); err != nil {
		return nil, nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, nil, err
	}
	files := []updateFile{{Path: filepath.Join(root, filepath.FromSlash(embeddedRelativePath)), Data: packed.Bytes()}}
	revisions := make(map[string]string, len(services))
	combined := &i18n.Catalog{Routes: []i18n.CatalogRoute{}}
	selected := map[string]bool{}
	total := 0
	for _, service := range services {
		selected[service] = true
		target := filepath.Join(destination, service+".json")
		currentRevision := revision
		if check && currentRevision == "" {
			actual, err := readLimitedFile(target, 32<<20)
			if err != nil {
				return nil, nil, err
			}
			if _, err := i18n.ParseServiceManifest(actual, service); err != nil {
				return nil, nil, fmt.Errorf("invalid existing manifest %s: %w", target, err)
			}
			var existing i18n.ServiceManifest
			if err := json.Unmarshal(actual, &existing); err != nil {
				return nil, nil, err
			}
			currentRevision = existing.BuildRevision
		}
		manifest, err := i18n.NewServiceManifest(catalog, service, currentRevision)
		if err != nil {
			return nil, nil, err
		}
		data, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return nil, nil, err
		}
		data = append(data, '\n')
		parsed, err := i18n.ParseServiceManifest(data, service)
		if err != nil {
			return nil, nil, err
		}
		if i18n.ServiceCatalogVersion(parsed, service) != i18n.ServiceCatalogVersion(parsedEmbedded, service) {
			return nil, nil, fmt.Errorf("service manifest differs from embedded contract: %s", service)
		}
		combined.Routes = append(combined.Routes, parsed.Routes...)
		files = append(files, updateFile{Path: target, Data: data})
		revisions[service] = currentRevision
		total += len(data)
	}
	if len(selected) == len(i18n.CatalogServiceCodes()) {
		merged, err := i18n.CanonicalCatalog(combined)
		if err != nil || merged.Version != canonical.Version {
			return nil, nil, fmt.Errorf("combined service manifests differ from embedded catalog")
		}
	}
	// Preserve unselected versions, while preventing a locally generated set
	// that the provider would reject solely because of its size.
	for _, service := range i18n.CatalogServiceCodes() {
		if selected[service] {
			continue
		}
		info, err := os.Lstat(filepath.Join(destination, service+".json"))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		if !info.Mode().IsRegular() || info.Size() > 32<<20 {
			return nil, nil, fmt.Errorf("invalid unselected manifest file: %s", service)
		}
		total += int(info.Size())
	}
	if total > 64<<20 {
		return nil, nil, fmt.Errorf("combined service manifests exceed 64 MiB limit")
	}
	return files, revisions, nil
}

func sourceRevision(root string) (string, error) {
	command := exec.Command("git", "-C", root, "rev-parse", "--verify", "HEAD")
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("cannot determine build revision; supply -build-revision: %w", err)
	}
	revision := strings.TrimSpace(string(output))
	command = exec.Command("git", "-C", root, "status", "--porcelain", "--untracked-files=normal")
	output, err = command.Output()
	if err != nil {
		return "", fmt.Errorf("cannot inspect build worktree: %w", err)
	}
	if len(bytes.TrimSpace(output)) > 0 {
		revision += "-dirty"
	}
	return revision, nil
}

func readLimitedFile(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("not a regular file or size limit exceeded: %s", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	data, readErr := io.ReadAll(io.LimitReader(file, limit+1))
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file size limit exceeded: %s", path)
	}
	return data, nil
}

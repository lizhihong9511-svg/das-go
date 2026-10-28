package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

type updateFile struct {
	Path string
	Data []byte
}

type catalogUpdateEntry struct {
	Path      string `json:"path"`
	OldExists bool   `json:"oldExists"`
	OldHash   string `json:"oldHash,omitempty"`
	NewHash   string `json:"newHash"`
}

type catalogUpdateJournal struct {
	Version     int                  `json:"version"`
	ID          string               `json:"id"`
	Root        string               `json:"root"`
	Destination string               `json:"destination"`
	State       string               `json:"state"`
	Files       []catalogUpdateEntry `json:"files"`
}

// Tests inject failures without global hooks or changes to production paths.
type catalogTransactionOps struct {
	replace        func(string, string) error
	afterPrepared  func(*catalogUpdateJournal) error
	afterCommitted func(*catalogUpdateJournal) error
}

func catalogStateDirectory(root string) string {
	return filepath.Join(root, "output", ".i18n-catalog-update")
}
func catalogJournalPath(root string) string {
	return filepath.Join(catalogStateDirectory(root), "journal.json")
}
func catalogHash(data []byte) string { hash := sha256.Sum256(data); return hex.EncodeToString(hash[:]) }

func transactionArtifact(j *catalogUpdateJournal, index int, suffix string) string {
	return filepath.Join(filepath.Dir(j.Files[index].Path), fmt.Sprintf(".i18n-catalog-%s-%d.%s", j.ID, index, suffix))
}

// Reject symbolic links and Windows reparse points in every existing component,
// including parent directories, before trusting paths recorded by a journal.
func safeCatalogPath(path string) error {
	abs, err := cleanAbsolute(path)
	if err != nil {
		return err
	}
	for p := abs; ; p = filepath.Dir(p) {
		info, err := os.Lstat(p)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil && isCatalogReparse(p, info) {
			return fmt.Errorf("目录更新拒绝符号链接或重解析点：%s", p)
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
	}
	return nil
}

func readCatalogRegular(path string) ([]byte, bool, error) {
	if err := safeCatalogPath(path); err != nil {
		return nil, false, err
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !info.Mode().IsRegular() {
		return nil, false, fmt.Errorf("不是普通文件：%s", path)
	}
	data, err := os.ReadFile(path)
	return data, true, err
}

func allowedCatalogJSON(name string) bool {
	switch name {
	case "das-basic-server.json", "das-config-server.json", "das-dispatch-server.json", "das-fault-server.json", "das-forecast-server.json", "das-graph-server.json":
		return true
	}
	return false
}

func validateCatalogJournal(j *catalogUpdateJournal, root string) error {
	if j.Version != 1 || j.Root != root || len(j.ID) != 32 || strings.IndexFunc(j.ID, func(r rune) bool { return !(r >= '0' && r <= '9') && !(r >= 'a' && r <= 'f') }) != -1 {
		return errors.New("目录更新恢复记录格式或工作区不匹配")
	}
	if j.State != "PREPARING" && j.State != "PREPARED" && j.State != "COMMITTED" {
		return errors.New("目录更新恢复记录状态无效")
	}
	destination, err := cleanAbsolute(j.Destination)
	if err != nil || destination != j.Destination || destination == root || len(j.Files) == 0 || len(j.Files) > 7 {
		return errors.New("目录更新恢复目标无效")
	}
	if err := safeCatalogPath(destination); err != nil {
		return err
	}
	embedded := filepath.Join(root, "internal", "pkg", "i18n", "catalog_data.json.gz")
	seen := map[string]bool{}
	for _, entry := range j.Files {
		path, err := cleanAbsolute(entry.Path)
		if err != nil || path != entry.Path || seen[canonicalPathKey(path)] || !validDigest(entry.NewHash) || (entry.OldExists && !validDigest(entry.OldHash)) || (!entry.OldExists && entry.OldHash != "") {
			return errors.New("目录更新恢复文件记录无效")
		}
		if path != embedded && (filepath.Dir(path) != destination || !allowedCatalogJSON(filepath.Base(path))) {
			return fmt.Errorf("目录更新恢复文件不在允许范围：%s", path)
		}
		if err := safeCatalogPath(path); err != nil {
			return err
		}
		seen[canonicalPathKey(path)] = true
	}
	return nil
}

func loadCatalogJournal(root string) (*catalogUpdateJournal, error) {
	return loadCatalogJournalFile(root, catalogJournalPath(root))
}

func loadCatalogJournalFile(root, path string) (*catalogUpdateJournal, error) {
	data, exists, err := readCatalogRegular(path)
	if err != nil || !exists {
		return nil, err
	}
	if len(data) > 64*1024 {
		return nil, errors.New("目录更新恢复记录过大")
	}
	var j catalogUpdateJournal
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&j); err != nil {
		return nil, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, errors.New("目录更新恢复记录包含额外内容")
	}
	if err := validateCatalogJournal(&j, root); err != nil {
		return nil, err
	}
	return &j, nil
}

func writeCatalogExclusive(path string, data []byte, mode os.FileMode) error {
	if err := safeCatalogPath(path); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

func saveCatalogJournal(j *catalogUpdateJournal) error {
	directory := catalogStateDirectory(j.Root)
	if err := safeCatalogPath(directory); err != nil {
		return err
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return err
	}
	temp := filepath.Join(directory, "journal.new")
	if _, exists, err := readCatalogRegular(temp); err != nil {
		return err
	} else if exists {
		return errors.New("存在未清理的目录更新记录临时文件")
	}
	if err := writeCatalogExclusive(temp, append(data, '\n'), 0600); err != nil {
		return err
	}
	if err := replaceCatalogFile(temp, catalogJournalPath(j.Root)); err != nil {
		return err
	}
	return syncCatalogDirectory(directory)
}

func commitCatalogUpdate(root string, files []updateFile) error {
	return commitCatalogUpdateWithOps(root, files, catalogTransactionOps{replace: replaceCatalogFile})
}

func commitCatalogUpdateWithOps(root string, files []updateFile, ops catalogTransactionOps) error {
	root, err := cleanAbsolute(root)
	if err != nil {
		return err
	}
	if existing, err := loadCatalogJournal(root); err != nil {
		return err
	} else if existing != nil {
		return errors.New("存在未完成的目录更新，请先恢复")
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return err
	}
	j := &catalogUpdateJournal{Version: 1, ID: hex.EncodeToString(id), Root: root, State: "PREPARING"}
	var oldData [][]byte
	for _, file := range files {
		path, err := cleanAbsolute(file.Path)
		if err != nil {
			return err
		}
		if allowedCatalogJSON(filepath.Base(path)) {
			if j.Destination != "" && j.Destination != filepath.Dir(path) {
				return errors.New("JSON 文件必须位于同一个输出目录")
			}
			j.Destination = filepath.Dir(path)
		}
		old, exists, err := readCatalogRegular(path)
		if err != nil {
			return err
		}
		entry := catalogUpdateEntry{Path: path, OldExists: exists, NewHash: catalogHash(file.Data)}
		if exists {
			entry.OldHash = catalogHash(old)
		}
		j.Files = append(j.Files, entry)
		oldData = append(oldData, old)
	}
	if j.Destination == "" {
		return errors.New("目录更新至少需要一个服务 JSON")
	}
	if err := validateCatalogJournal(j, root); err != nil {
		return err
	}
	if err := saveCatalogJournal(j); err != nil {
		return err
	}
	rollback := func(cause error) error {
		if err := rollbackCatalogUpdate(j); err != nil {
			return fmt.Errorf("目录更新失败：%v；恢复失败，已保留备份及记录：%w", cause, err)
		}
		return fmt.Errorf("目录更新失败，旧文件已保留：%w", cause)
	}
	for i, entry := range j.Files {
		if err := os.MkdirAll(filepath.Dir(entry.Path), 0755); err != nil {
			return rollback(err)
		}
		if entry.OldExists {
			if err := writeCatalogExclusive(transactionArtifact(j, i, "backup"), oldData[i], 0600); err != nil {
				return rollback(err)
			}
		}
		if err := writeCatalogExclusive(transactionArtifact(j, i, "new"), files[i].Data, 0644); err != nil {
			return rollback(err)
		}
		if err := syncCatalogDirectory(filepath.Dir(entry.Path)); err != nil {
			return rollback(err)
		}
	}
	j.State = "PREPARED"
	if err := saveCatalogJournal(j); err != nil {
		return rollback(err)
	}
	if ops.afterPrepared != nil {
		if err := ops.afterPrepared(j); err != nil {
			return rollback(err)
		}
	}
	if ops.replace == nil {
		ops.replace = replaceCatalogFile
	}
	for i, entry := range j.Files {
		if err := requireCatalogHash(entry.Path, entry.OldExists, entry.OldHash); err != nil {
			return rollback(err)
		}
		if err := safeCatalogPath(entry.Path); err != nil {
			return rollback(err)
		}
		if err := requireCatalogHash(transactionArtifact(j, i, "new"), true, entry.NewHash); err != nil {
			return rollback(err)
		}
		if err := ops.replace(transactionArtifact(j, i, "new"), entry.Path); err != nil {
			return rollback(err)
		}
	}
	for _, entry := range j.Files {
		if err := requireCatalogHash(entry.Path, true, entry.NewHash); err != nil {
			return rollback(err)
		}
	}
	j.State = "COMMITTED"
	if err := saveCatalogJournal(j); err != nil {
		// A rename can succeed before its directory sync reports an error. Never
		// roll back a durable COMMITTED marker; recovery will finish cleanup.
		if stored, readErr := loadCatalogJournal(root); readErr == nil && stored != nil && stored.ID == j.ID && stored.State == "COMMITTED" {
			return fmt.Errorf("目录文件已提交，提交记录同步或清理待恢复：%w", err)
		}
		j.State = "PREPARED"
		return rollback(err)
	}
	if ops.afterCommitted != nil {
		if err := ops.afterCommitted(j); err != nil {
			return err
		}
	}
	if err := cleanupCatalogUpdate(j); err != nil {
		return fmt.Errorf("目录文件已提交，清理未完成；下次更新将恢复清理：%w", err)
	}
	return nil
}

func requireCatalogHash(path string, exists bool, expected string) error {
	data, actualExists, err := readCatalogRegular(path)
	if err != nil {
		return err
	}
	if actualExists != exists || (exists && catalogHash(data) != expected) {
		return fmt.Errorf("文件已被第三方修改，停止更新或恢复：%s", path)
	}
	return nil
}

func recoverCatalogUpdate(root string, check bool) error {
	root, err := cleanAbsolute(root)
	if err != nil {
		return err
	}
	j, err := loadCatalogJournal(root)
	if err != nil {
		return err
	}
	pending, err := loadCatalogJournalFile(root, filepath.Join(catalogStateDirectory(root), "journal.new"))
	if err != nil {
		return fmt.Errorf("目录更新临时记录无效，已保留供检查：%w", err)
	}
	if pending != nil {
		if j == nil {
			if pending.State != "PREPARING" {
				return errors.New("无主记录的目录更新临时记录状态无效")
			}
			j = pending
		} else if !sameCatalogTransaction(j, pending) {
			return errors.New("目录更新主记录与临时记录不匹配，已保留供检查")
		}
	}
	if j == nil {
		return checkOrphanCatalogState(root)
	}
	if check {
		return errors.New("存在未完成的目录更新；只读检查不执行恢复，请运行 -update")
	}
	release, err := lockRecoveryDestination(j.Destination)
	if err != nil {
		return fmt.Errorf("历史输出目录正在使用，不能恢复：%w", err)
	}
	defer release()
	if pending != nil {
		// A complete journal.new is either the initial PREPARING record (no
		// replacements have begun) or an interrupted transition of this same
		// transaction. The published journal remains authoritative.
		if j == pending {
			if err := replaceCatalogFile(filepath.Join(catalogStateDirectory(root), "journal.new"), catalogJournalPath(root)); err != nil {
				return err
			}
		} else if err := os.Remove(filepath.Join(catalogStateDirectory(root), "journal.new")); err != nil {
			return err
		}
	}
	if j.State == "COMMITTED" {
		for _, entry := range j.Files {
			if err := requireCatalogHash(entry.Path, true, entry.NewHash); err != nil {
				return err
			}
		}
		return cleanupCatalogUpdate(j)
	}
	return rollbackCatalogUpdate(j)
}

func sameCatalogTransaction(a, b *catalogUpdateJournal) bool {
	ranks := map[string]int{"PREPARING": 0, "PREPARED": 1, "COMMITTED": 2}
	return a.Version == b.Version && a.ID == b.ID && a.Root == b.Root && a.Destination == b.Destination && reflect.DeepEqual(a.Files, b.Files) && ranks[b.State] >= ranks[a.State] && ranks[b.State] <= ranks[a.State]+1
}

func checkOrphanCatalogState(root string) error {
	if err := safeCatalogPath(catalogStateDirectory(root)); err != nil {
		return err
	}
	entries, err := os.ReadDir(catalogStateDirectory(root))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(entries) > 0 {
		return errors.New("目录更新状态目录含有未知或未完成记录，已保留文件，请检查后恢复")
	}
	return nil
}

func rollbackCatalogUpdate(j *catalogUpdateJournal) error {
	// Preflight every target and artifact before changing any file. Recovery must
	// never overwrite a file with content outside this transaction's old/new set.
	for i, entry := range j.Files {
		data, exists, err := readCatalogRegular(entry.Path)
		if err != nil {
			return err
		}
		hash := catalogHash(data)
		isOld := exists == entry.OldExists && (!exists || hash == entry.OldHash)
		isNew := exists && hash == entry.NewHash
		if !isOld && !isNew {
			return fmt.Errorf("文件已被第三方修改，停止恢复：%s", entry.Path)
		}
		if !isOld && entry.OldExists {
			if err := requireCatalogHash(transactionArtifact(j, i, "backup"), true, entry.OldHash); err != nil {
				return err
			}
		}
		if err := validateCatalogArtifacts(j, i); err != nil {
			return err
		}
	}
	for i := len(j.Files) - 1; i >= 0; i-- {
		entry := j.Files[i]
		data, exists, err := readCatalogRegular(entry.Path)
		if err != nil {
			return err
		}
		if exists == entry.OldExists && (!exists || catalogHash(data) == entry.OldHash) {
			continue
		}
		if entry.OldExists {
			old, backupExists, err := readCatalogRegular(transactionArtifact(j, i, "backup"))
			if err != nil {
				return err
			}
			if !backupExists || catalogHash(old) != entry.OldHash {
				return fmt.Errorf("备份已被第三方修改，停止恢复：%s", transactionArtifact(j, i, "backup"))
			}
			rollback := transactionArtifact(j, i, "rollback")
			if _, exists, err := readCatalogRegular(rollback); err != nil {
				return err
			} else if exists {
				if err := requireCatalogHash(rollback, true, entry.OldHash); err != nil {
					return err
				}
				if err := os.Remove(rollback); err != nil {
					return err
				}
			}
			if err := writeCatalogExclusive(rollback, old, 0644); err != nil {
				return err
			}
			if err := requireCatalogHash(entry.Path, true, entry.NewHash); err != nil {
				return err
			}
			if err := replaceCatalogFile(rollback, entry.Path); err != nil {
				return err
			}
		} else {
			if err := requireCatalogHash(entry.Path, true, entry.NewHash); err != nil {
				return err
			}
			if err := os.Remove(entry.Path); err != nil {
				return err
			}
			if err := syncCatalogDirectory(filepath.Dir(entry.Path)); err != nil {
				return err
			}
		}
	}
	return cleanupCatalogUpdate(j)
}

func validateCatalogArtifacts(j *catalogUpdateJournal, i int) error {
	entry := j.Files[i]
	for _, artifact := range []struct{ suffix, hash string }{{"backup", entry.OldHash}, {"new", entry.NewHash}, {"rollback", entry.OldHash}} {
		path := transactionArtifact(j, i, artifact.suffix)
		data, exists, err := readCatalogRegular(path)
		if err != nil {
			return err
		}
		// PREPARING is persisted before creating any stage/backup, and before
		// touching a target. A process can stop halfway through one of these
		// writes; once every target is verified old, its uniquely named regular
		// artifacts are safe to discard even when their writes were incomplete.
		if exists && j.State != "PREPARING" && (artifact.hash == "" || catalogHash(data) != artifact.hash) {
			return fmt.Errorf("临时文件或备份被修改，已保留：%s", path)
		}
	}
	return nil
}

func cleanupCatalogUpdate(j *catalogUpdateJournal) error {
	if err := validateCatalogJournal(j, j.Root); err != nil {
		return err
	}
	for i := range j.Files {
		if err := validateCatalogArtifacts(j, i); err != nil {
			return err
		}
	}
	for _, entry := range j.Files {
		if j.State == "COMMITTED" {
			if err := requireCatalogHash(entry.Path, true, entry.NewHash); err != nil {
				return err
			}
		} else if err := requireCatalogHash(entry.Path, entry.OldExists, entry.OldHash); err != nil {
			return err
		}
	}
	// Check the state directory before deleting the only recovery record.
	entries, err := os.ReadDir(catalogStateDirectory(j.Root))
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() != "journal.json" && entry.Name() != "journal.new" {
			return fmt.Errorf("目录更新状态目录存在未知文件，保留恢复记录：%s", entry.Name())
		}
	}
	pendingPath := filepath.Join(catalogStateDirectory(j.Root), "journal.new")
	pending, err := loadCatalogJournalFile(j.Root, pendingPath)
	if err != nil {
		return err
	}
	if pending != nil && !sameCatalogTransaction(j, pending) {
		return errors.New("目录更新临时记录不匹配，保留恢复记录")
	}
	for i := range j.Files {
		for _, suffix := range []string{"new", "backup", "rollback"} {
			path := transactionArtifact(j, i, suffix)
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				return err
			}
		}
	}
	if pending != nil {
		if err := os.Remove(pendingPath); err != nil {
			return err
		}
	}
	// Only remove known files. Unknown files are retained and reported rather
	// than using RemoveAll on a directory read from recovery state.
	if err := os.Remove(catalogJournalPath(j.Root)); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := syncCatalogDirectory(catalogStateDirectory(j.Root)); err != nil {
		return err
	}
	if err := os.Remove(catalogStateDirectory(j.Root)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

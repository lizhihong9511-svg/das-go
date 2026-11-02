package i18n

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	stdhash "hash"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var transferTables = []string{
	"sys_i18n_schema_migration", "sys_i18n_rule_release", "sys_i18n_rule", "sys_i18n_translation",
	"sys_i18n_catalog_snapshot", "sys_i18n_catalog_sync",
	"sys_i18n_translation_location", "sys_i18n_translation_retired",
	"sys_i18n_manual_field",
}

const (
	transferMinSchemaVersion = 2
	transferMaxSchemaVersion = 7
)

// TransferOptions requires an explicit acknowledgement that internationalization
// writers (including model saves and usage flushes) are stopped until cutover.
// A read transaction still provides one consistent source snapshot.
type TransferOptions struct {
	SourcePath string
	TargetPath string
	Offline    bool
}

type TransferTableResult struct {
	Table  string `json:"table"`
	Rows   int64  `json:"rows"`
	SHA256 string `json:"sha256"`
}

type TransferResult struct {
	SourcePath string                `json:"sourcePath"`
	TargetPath string                `json:"targetPath"`
	Unchanged  bool                  `json:"unchanged"`
	Tables     []TransferTableResult `json:"tables"`
}

// TransferSQLite copies only the supported i18n tables into an empty dedicated
// SQLite database. It never modifies the source or removes its legacy tables.
// The target schema, inserts and verification share one transaction; a target
// already identical to this source snapshot is accepted without writing.
// Each source retains its exact schema generation and ledger bytes. Version 4
// includes confirmed catalogs, preview results and release/catalog associations.
// Service startup upgrades legacy targets separately; an upgraded nonempty target
// is deliberately not overwritten by rerunning an older source transfer.
func TransferSQLite(ctx context.Context, options TransferOptions) (TransferResult, error) {
	var result TransferResult
	if !options.Offline {
		return result, fmt.Errorf("i18n transfer requires offline acknowledgement: stop all i18n writes until database cutover")
	}
	source, target, err := transferPaths(options.SourcePath, options.TargetPath)
	if err != nil {
		return result, err
	}
	result.SourcePath, result.TargetPath = source, target
	sourceDB, err := openTransferDB(source, true)
	if err != nil {
		return result, fmt.Errorf("open read-only source: %w", err)
	}
	sourceSQL, err := sourceDB.DB()
	if err != nil {
		return result, err
	}
	defer sourceSQL.Close()
	read, err := sourceSQL.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer read.Rollback()
	// Force the snapshot before opening or changing the target.
	var version uint64
	if err := read.QueryRowContext(ctx, "SELECT max(version) FROM sys_i18n_schema_migration").Scan(&version); err != nil || version < transferMinSchemaVersion || version > transferMaxSchemaVersion {
		return result, fmt.Errorf("source must have supported i18n schema version 2 through 7; use a matching migration tool or upgrade the existing service first (version=%d, error=%v)", version, err)
	}
	var pilotName string
	if version == 5 {
		if err := read.QueryRowContext(ctx, "SELECT name FROM sys_i18n_schema_migration WHERE version=5").Scan(&pilotName); err != nil {
			return result, err
		}
	}
	pilotManual := pilotName == "manual_response_fields"
	tables := transferTablesForVersion(version)
	if pilotManual {
		tables = append(append([]string{}, transferTables[:6]...), "sys_i18n_manual_field")
	}
	for _, table := range transferTables {
		if transferContains(tables, table) {
			continue
		}
		var present int
		if err := read.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name=?", table).Scan(&present); err != nil || present != 0 {
			return result, fmt.Errorf("source schema version %d contains unexpected table %s: %v", version, table, err)
		}
	}
	for _, table := range tables {
		fingerprint, err := fingerprintTransferTable(ctx, read, table)
		if err != nil {
			return result, fmt.Errorf("inspect source %s: %w", table, err)
		}
		result.Tables = append(result.Tables, fingerprint)
	}
	targetDB, err := openTransferDB(target, false)
	if err != nil {
		return result, fmt.Errorf("open target: %w", err)
	}
	targetSQL, err := targetDB.DB()
	if err != nil {
		return result, err
	}
	defer targetSQL.Close()
	err = targetDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		connection := tx.Statement.ConnPool
		if err := checkTransferTarget(ctx, connection); err != nil {
			return err
		}
		var existing []TransferTableResult
		allExist, empty := true, true
		for _, table := range transferTables {
			var found int
			if err := connection.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&found); err != nil {
				return err
			}
			if found == 0 {
				if transferContains(tables, table) {
					allExist = false
				}
				continue
			}
			fingerprint, err := fingerprintTransferTable(ctx, connection, table)
			if err != nil {
				return err
			}
			if table == "sys_i18n_schema_migration" && fingerprint.Rows > 0 {
				var latest uint64
				if err := connection.QueryRowContext(ctx, "SELECT max(version) FROM sys_i18n_schema_migration").Scan(&latest); err != nil || latest > transferMaxSchemaVersion {
					return fmt.Errorf("target has an unsupported i18n schema version: %d (%v)", latest, err)
				}
			}
			if transferContains(tables, table) {
				existing = append(existing, fingerprint)
			} else {
				// Extra schema is not an identical copy, even when its rows are empty.
				allExist = false
			}
			if table != "sys_i18n_schema_migration" && fingerprint.Rows > 0 {
				empty = false
			}
		}
		if allExist && reflect.DeepEqual(existing, result.Tables) {
			if err := compareTransferSequences(ctx, read, connection); err != nil {
				return err
			}
			result.Unchanged = true
			return nil
		}
		if !empty {
			return fmt.Errorf("target contains different i18n data; refusing to overwrite")
		}
		if err := initializeTransferSchema(tx, version, pilotManual); err != nil {
			return fmt.Errorf("initialize dedicated i18n schema: %w", err)
		}
		for _, table := range tables {
			sourceColumns, err := transferColumns(ctx, read, table)
			if err != nil {
				return err
			}
			targetColumns, err := transferColumns(ctx, connection, table)
			if err != nil || !reflect.DeepEqual(sourceColumns, targetColumns) {
				return fmt.Errorf("source/target column mismatch in %s: %v", table, err)
			}
			if _, err := connection.ExecContext(ctx, "DELETE FROM "+quoteTransferIdentifier(table)); err != nil {
				return err
			}
			if err := copyTransferTable(ctx, read, connection, table, sourceColumns); err != nil {
				return fmt.Errorf("copy %s: %w", table, err)
			}
		}
		if err := copyTransferSequences(ctx, read, connection); err != nil {
			return err
		}
		for i, table := range tables {
			actual, err := fingerprintTransferTable(ctx, connection, table)
			if err != nil || actual != result.Tables[i] {
				return fmt.Errorf("verification failed for %s: %v", table, err)
			}
		}
		return compareTransferSequences(ctx, read, connection)
	})
	if err != nil {
		return result, fmt.Errorf("i18n transfer rolled back: %w", err)
	}
	return result, nil
}

// The legacy release shape is deliberate: upgrading here would change source
// fingerprints and obscure the exact point where catalog confirmation begins.
type transferLegacyRelease struct {
	ID          uint64 `gorm:"primaryKey"`
	Status      string `gorm:"size:16;index"`
	BaseVersion uint64
	CreatedAt   time.Time
}

func (transferLegacyRelease) TableName() string { return "sys_i18n_rule_release" }

type transferLegacyCatalogSnapshot struct {
	Version   string `gorm:"primaryKey;size:64"`
	Content   []byte
	CreatedAt time.Time
}

func (transferLegacyCatalogSnapshot) TableName() string { return "sys_i18n_catalog_snapshot" }

func initializeTransferSchema(tx *gorm.DB, version uint64, pilotManual ...bool) error {
	// Emptiness was checked for every allowed table before this transaction step.
	// Rebuild an initialized empty target in the source generation; rollback also
	// restores its old schema if a later copy or verification fails.
	for i := len(transferTables) - 1; i >= 0; i-- {
		if err := tx.Exec("DROP TABLE IF EXISTS " + quoteTransferIdentifier(transferTables[i])).Error; err != nil {
			return err
		}
	}
	if version == 7 {
		return Migrate(tx)
	}
	if version == 6 {
		if err := tx.AutoMigrate(&schemaMigration{}, &Release{}, &Rule{}, &Translation{}, &transferLegacyCatalogSnapshot{}, &CatalogSyncRecord{}, &RetiredTranslation{}); err != nil {
			return err
		}
		return migrateManagementIndexes(tx)
	}
	if version == 5 {
		if len(pilotManual) > 0 && pilotManual[0] {
			if err := tx.AutoMigrate(&schemaMigration{}, &legacyV4Release{}, &legacyV4Rule{}, &legacyV4Translation{}, &CatalogSnapshotRecord{}, &CatalogSyncRecord{}, &ManualCatalogField{}); err != nil {
				return err
			}
			return migrateManagementIndexes(tx)
		}
		if err := tx.AutoMigrate(&schemaMigration{}, &legacyV5Release{}, &legacyV4Rule{}, &legacyV5Translation{}, &transferLegacyCatalogSnapshot{}, &CatalogSyncRecord{}, &legacyV5TranslationLocation{}, &RetiredTranslation{}); err != nil {
			return err
		}
		return migrateManagementIndexes(tx)
	}
	if version == 4 {
		if err := tx.AutoMigrate(&schemaMigration{}, &legacyV4Release{}, &legacyV4Rule{}, &legacyV4Translation{}, &transferLegacyCatalogSnapshot{}, &CatalogSyncRecord{}); err != nil {
			return err
		}
		return migrateManagementIndexes(tx)
	}
	if err := tx.AutoMigrate(&schemaMigration{}, &transferLegacyRelease{}, &legacyV4Rule{}, &legacyV4Translation{}); err != nil {
		return err
	}
	return migrateManagementIndexes(tx)
}

func transferPaths(sourcePath, targetPath string) (string, string, error) {
	if sourcePath == "" || targetPath == "" {
		return "", "", fmt.Errorf("source and target SQLite file paths are required")
	}
	source, err := filepath.Abs(sourcePath)
	if err != nil {
		return "", "", err
	}
	source, err = filepath.EvalSymlinks(source)
	if err != nil {
		return "", "", err
	}
	sourceInfo, err := os.Stat(source)
	if err != nil || !sourceInfo.Mode().IsRegular() {
		return "", "", fmt.Errorf("source is not a readable regular file: %v", err)
	}
	target, err := filepath.Abs(targetPath)
	if err != nil {
		return "", "", err
	}
	if info, err := os.Stat(target); err == nil {
		if !info.Mode().IsRegular() || os.SameFile(sourceInfo, info) {
			return "", "", fmt.Errorf("target must be a different regular SQLite file")
		}
		target, err = filepath.EvalSymlinks(target)
		if err != nil {
			return "", "", err
		}
	} else if !os.IsNotExist(err) {
		return "", "", err
	} else {
		parent, err := filepath.EvalSymlinks(filepath.Dir(target))
		if err != nil {
			return "", "", fmt.Errorf("target parent directory must already exist: %w", err)
		}
		target = filepath.Join(parent, filepath.Base(target))
	}
	if source == target {
		return "", "", fmt.Errorf("source and target are the same SQLite file")
	}
	return source, target, nil
}

func openTransferDB(path string, readonly bool) (*gorm.DB, error) {
	// OmitHost preserves Windows drive paths as file:C:/...; file://C:/...
	// would incorrectly interpret the drive as a URI authority.
	fileURL := url.URL{Scheme: "file", Path: filepath.ToSlash(path), OmitHost: true}
	query := fileURL.Query()
	if readonly {
		query.Set("mode", "ro")
	} else {
		query.Set("mode", "rwc")
	}
	fileURL.RawQuery = query.Encode()
	db, err := gorm.Open(sqlite.Open(fileURL.String()), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return nil, err
	}
	connection, err := db.DB()
	if err != nil {
		return nil, err
	}
	connection.SetMaxOpenConns(1)
	connection.SetMaxIdleConns(1)
	return db, nil
}

type transferQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type transferConnection interface {
	transferQueryer
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func checkTransferTarget(ctx context.Context, db transferQueryer) error {
	rows, err := db.QueryContext(ctx, "SELECT name,type FROM sqlite_master WHERE type IN ('table','view','trigger') AND name NOT LIKE 'sqlite_%'")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name, kind string
		if err := rows.Scan(&name, &kind); err != nil {
			return err
		}
		allowed := false
		for _, table := range transferTables {
			allowed = allowed || (name == table && kind == "table")
		}
		if !allowed {
			return fmt.Errorf("target is not a dedicated i18n store: found %s", name)
		}
	}
	return rows.Err()
}

func quoteTransferIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

func transferColumns(ctx context.Context, db transferQueryer, table string) ([]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT name FROM pragma_table_info(?) ORDER BY name", table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var columns []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		columns = append(columns, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(columns) == 0 {
		return nil, fmt.Errorf("missing required table %s", table)
	}
	return columns, nil
}

// Read text as BLOB to bypass datetime conversion, preserving timestamp spelling,
// NULL versus empty text, offsets, locks, versions and usage exactly as stored.
func walkTransferRows(ctx context.Context, db transferQueryer, table string, columns []string, consume func([]any, []string) error) error {
	selects := make([]string, 0, len(columns)*2)
	order := "id"
	if table == "sys_i18n_translation_retired" {
		order = "translation_id, service_code"
	}
	if table == "sys_i18n_schema_migration" || table == "sys_i18n_catalog_snapshot" {
		order = "version"
	}
	for _, column := range columns {
		name := quoteTransferIdentifier(column)
		selects = append(selects, "typeof("+name+")", "CASE WHEN typeof("+name+") IN ('text','blob') THEN CAST("+name+" AS BLOB) ELSE "+name+" END")
	}
	rows, err := db.QueryContext(ctx, "SELECT "+strings.Join(selects, ",")+" FROM "+quoteTransferIdentifier(table)+" ORDER BY "+order)
	if err != nil {
		return err
	}
	defer rows.Close()
	values, types := make([]any, len(columns)), make([]string, len(columns))
	scan := make([]any, 2*len(columns))
	for i := range columns {
		scan[i*2], scan[i*2+1] = &types[i], &values[i]
	}
	for rows.Next() {
		if err := rows.Scan(scan...); err != nil {
			return err
		}
		for i, kind := range types {
			if kind == "text" {
				values[i] = string(values[i].([]byte))
			} else if kind == "blob" {
				values[i] = append([]byte{}, values[i].([]byte)...)
			}
		}
		if err := consume(values, types); err != nil {
			return err
		}
	}
	return rows.Err()
}

func fingerprintTransferTable(ctx context.Context, db transferQueryer, table string) (TransferTableResult, error) {
	result := TransferTableResult{Table: table}
	columns, err := transferColumns(ctx, db, table)
	if err != nil {
		return result, err
	}
	digest := sha256.New()
	writeTransferHash(digest, columns)
	err = walkTransferRows(ctx, db, table, columns, func(values []any, kinds []string) error {
		writeTransferHash(digest, kinds)
		writeTransferHash(digest, values)
		result.Rows++
		return nil
	})
	result.SHA256 = hex.EncodeToString(digest.Sum(nil))
	return result, err
}

func writeTransferHash(digest stdhash.Hash, value any) {
	write := func(encoded []byte) {
		var size [8]byte
		binary.BigEndian.PutUint64(size[:], uint64(len(encoded)))
		_, _ = digest.Write(size[:])
		_, _ = digest.Write(encoded)
	}
	switch items := value.(type) {
	case []string:
		for _, item := range items {
			write([]byte(item))
		}
	case []any:
		for _, item := range items {
			var number [8]byte
			switch raw := item.(type) {
			case nil:
				write(nil)
			case string:
				write([]byte(raw))
			case []byte:
				write(raw)
			case int64:
				binary.BigEndian.PutUint64(number[:], uint64(raw))
				write(number[:])
			case float64:
				binary.BigEndian.PutUint64(number[:], math.Float64bits(raw))
				write(number[:])
			}
		}
	}
}

func copyTransferTable(ctx context.Context, source transferQueryer, target transferConnection, table string, columns []string) error {
	quoted, placeholders := make([]string, len(columns)), make([]string, len(columns))
	for i, column := range columns {
		quoted[i], placeholders[i] = quoteTransferIdentifier(column), "?"
	}
	prefix := "INSERT INTO " + quoteTransferIdentifier(table) + " (" + strings.Join(quoted, ",") + ") VALUES "
	rowSQL := "(" + strings.Join(placeholders, ",") + ")"
	var batch []any
	count := 0
	flush := func() error {
		if count == 0 {
			return nil
		}
		_, err := target.ExecContext(ctx, prefix+strings.TrimSuffix(strings.Repeat(rowSQL+",", count), ","), batch...)
		batch, count = nil, 0
		return err
	}
	err := walkTransferRows(ctx, source, table, columns, func(values []any, _ []string) error {
		batch = append(batch, values...)
		count++
		if count == 32 {
			return flush()
		}
		return nil
	})
	if err != nil {
		return err
	}
	return flush()
}

type transferSequence struct {
	Name string
	Seq  int64
}

func readTransferSequences(ctx context.Context, db transferQueryer) ([]transferSequence, error) {
	var count int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE name='sqlite_sequence'").Scan(&count); err != nil || count == 0 {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, "SELECT name,seq FROM sqlite_sequence WHERE name IN ('sys_i18n_rule','sys_i18n_rule_release','sys_i18n_translation','sys_i18n_translation_location') ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []transferSequence
	for rows.Next() {
		var sequence transferSequence
		if err := rows.Scan(&sequence.Name, &sequence.Seq); err != nil {
			return nil, err
		}
		result = append(result, sequence)
	}
	return result, rows.Err()
}

func copyTransferSequences(ctx context.Context, source transferQueryer, target transferConnection) error {
	sequences, err := readTransferSequences(ctx, source)
	if err != nil {
		return err
	}
	if _, err := target.ExecContext(ctx, "DELETE FROM sqlite_sequence WHERE name IN ('sys_i18n_rule','sys_i18n_rule_release','sys_i18n_translation','sys_i18n_translation_location')"); err != nil {
		return err
	}
	for _, sequence := range sequences {
		if _, err := target.ExecContext(ctx, "INSERT INTO sqlite_sequence(name,seq) VALUES (?,?)", sequence.Name, sequence.Seq); err != nil {
			return err
		}
	}
	return nil
}

func compareTransferSequences(ctx context.Context, source, target transferQueryer) error {
	before, err := readTransferSequences(ctx, source)
	if err != nil {
		return err
	}
	after, err := readTransferSequences(ctx, target)
	if err != nil || !reflect.DeepEqual(before, after) {
		return fmt.Errorf("autoincrement sequence verification failed: %v", err)
	}
	return nil
}

func transferContains(tables []string, name string) bool {
	for _, t := range tables {
		if t == name {
			return true
		}
	}
	return false
}

func transferTablesForVersion(version uint64) []string {
	if version < 4 {
		return transferTables[:4]
	}
	if version == 4 {
		return transferTables[:6]
	}
	if version == 5 {
		return transferTables[:8]
	}
	tables := append([]string{}, transferTables[:6]...)
	tables = append(tables, "sys_i18n_translation_retired")
	if version >= 7 {
		tables = append(tables, "sys_i18n_manual_field")
	}
	return tables
}

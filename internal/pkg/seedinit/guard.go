// Package seedinit binds a business database to its deployment language.
// Display text is written solely by the selected SQL scripts.
package seedinit

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"reflect"
	"regexp"

	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
)

type languageBinding struct {
	ID             uint   `gorm:"primaryKey;autoIncrement:false"`
	Source         string `gorm:"size:64;not null"`
	Language       string `gorm:"size:128;not null"`
	State          string `gorm:"size:16;not null"`
	PendingScripts string
}

func (languageBinding) TableName() string { return "seed_database_language" }

type Guard struct {
	source, dialect, language string
	baseline                  map[string][]string
	scripts                   []*datasource.SQLMigration
	hashes                    map[string]string
	release                   func()
	managed, pending          bool
}

var sqlIdentifier = regexp.MustCompile("^[a-z][a-z0-9_]*$")

// New validates the selected directory before schema writes. Baseline names
// only the original initialization versions and their target tables.
func New(files fs.FS, base, source, dialect, lang string, baseline map[string][]string) (*Guard, error) {
	language, err := datasource.NormalizeMigrationLanguage(lang)
	if err != nil {
		return nil, err
	}
	log.Infof("SQL initialization source=%s database-type=%s language=%s directory=%s", source, dialect, language, path.Join(base, source, dialect, language))
	scripts, err := datasource.LoadLanguageMigrations(files, base, source, dialect, language)
	if err != nil {
		return nil, err
	}
	g := &Guard{source: source, dialect: dialect, language: language, baseline: baseline, hashes: map[string]string{}}
	for version, tables := range baseline {
		if len(tables) == 0 {
			return nil, fmt.Errorf("empty initialization table list for %s", version)
		}
		for _, table := range tables {
			if !sqlIdentifier.MatchString(table) {
				return nil, fmt.Errorf("invalid initialization table %q", table)
			}
		}
	}
	for _, script := range scripts {
		raw, err := fs.ReadFile(files, script.FilePath)
		if err != nil {
			return nil, err
		}
		if _, err = datasource.SplitSQLStatements(string(raw)); err != nil {
			return nil, fmt.Errorf("%s: %w", script.FilePath, err)
		}
		if _, ok := baseline[script.Version]; ok {
			sum := sha256.Sum256(bytes.ReplaceAll(raw, []byte("\r\n"), []byte("\n")))
			g.hashes[script.Version] = hex.EncodeToString(sum[:])
			g.scripts = append(g.scripts, script)
		}
	}
	if len(g.scripts) != len(baseline) || len(g.scripts) == 0 {
		return nil, fmt.Errorf("initialization baseline SQL is incomplete for %s", source)
	}
	return g, nil
}
func (g *Guard) Close() {
	if g.release != nil {
		g.release()
		g.release = nil
	}
}
func (g *Guard) Options() []datasource.MigrationOption {
	options := []datasource.MigrationOption{datasource.WithMigrationLanguage(g.source, g.dialect, g.language), datasource.WithFailFast()}
	if g.pending {
		last := g.scripts[len(g.scripts)-1].Version
		options = append(options, datasource.WithTransactionStep(g.source, last, func(tx *gorm.DB) error {
			done, err := successfulVersions(tx)
			if err != nil {
				return err
			}
			for _, s := range g.scripts {
				if s.Version != last && !done[s.Version] {
					return fmt.Errorf("initialization versions completed out of order")
				}
			}
			result := tx.Model(&languageBinding{}).Where(map[string]interface{}{"id": 1, "source": g.source, "language": g.language, "state": "pending"}).
				Updates(map[string]interface{}{"state": "complete", "pending_scripts": ""})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return fmt.Errorf("initialization completion marker was not written")
			}
			return nil
		}))
	}
	return options
}
func successfulVersions(db *gorm.DB) (map[string]bool, error) {
	result := map[string]bool{}
	if !db.Migrator().HasTable(&datasource.SQLMigrationRecord{}) {
		return result, nil
	}
	var rows []datasource.SQLMigrationRecord
	if err := db.Where(map[string]interface{}{"success": true}).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		if result[row.Version] {
			return nil, fmt.Errorf("duplicate successful migration %s", row.Version)
		}
		result[row.Version] = true
	}
	return result, nil
}

type schemaObject struct{ Name, Type, TblName string }

func schemaObjects(db *gorm.DB) ([]schemaObject, error) {
	var rows []schemaObject
	var query string
	switch db.Dialector.Name() {
	case "sqlite":
		query = "SELECT name,type,tbl_name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%'"
	case "mysql":
		query = "SELECT table_name AS name, CASE table_type WHEN 'BASE TABLE' THEN 'table' ELSE 'view' END AS type, table_name AS tbl_name FROM information_schema.tables WHERE table_schema=DATABASE()"
	case "dm":
		query = `SELECT OBJECT_NAME AS "name", LOWER(OBJECT_TYPE) AS "type", OBJECT_NAME AS "tbl_name" FROM ALL_OBJECTS WHERE OWNER=SYS_CONTEXT('USERENV','CURRENT_SCHEMA') AND OBJECT_TYPE IN ('TABLE','VIEW','SYNONYM') AND OBJECT_NAME <> 'seed_initialization_lock' `
	default:
		return nil, fmt.Errorf("unsupported schema inspection for %s", db.Dialector.Name())
	}
	err := db.Raw(query).Scan(&rows).Error
	return rows, err
}
func (g *Guard) match(mark languageBinding) error {
	if mark.ID != 1 || mark.Source != g.source || mark.Language != g.language {
		return fmt.Errorf("database initialization language/source conflicts with deployment; an explicit conversion is required")
	}
	return nil
}

// Prepare holds the database lock through AutoMigrate, SQL migrations and Verify.
func (g *Guard) Prepare(db *gorm.DB, sqlEnabled bool, models []interface{}) (err error) {
	if g.release != nil {
		return fmt.Errorf("initialization guard already prepared")
	}
	g.pending = false
	g.managed = false
	if err := datasource.CheckMigrationDialect(g.source, g.dialect, db.Dialector.Name()); err != nil {
		return err
	}
	// Existing Chinese server databases can be provisioned externally with
	// SQL migrations disabled. Honor that mode without creating metadata.
	if db.Dialector.Name() != "sqlite" && !sqlEnabled && g.language == "zh-CN" {
		objects, err := schemaObjects(db)
		if err != nil {
			return err
		}
		hasBinding := false
		for _, object := range objects {
			if object.Name == (languageBinding{}).TableName() {
				hasBinding = true
				break
			}
		}
		if !hasBinding {
			return nil
		}
	}
	if db.Dialector.Name() == "sqlite" {
		g.release, err = LockDatabase(db)
	} else {
		g.release, err = lockServer(db)
	}
	if err != nil {
		return fmt.Errorf("seed datasource %s: acquire database lock: %w", g.source, err)
	}
	defer func() {
		if err != nil {
			g.Close()
		}
	}()
	if db.Migrator().HasTable("seed_initializations") {
		return fmt.Errorf("database contains experimental JSON seed metadata; a separate migration is required")
	}
	objects, err := schemaObjects(db)
	if err != nil {
		return err
	}
	var marks []languageBinding
	if db.Migrator().HasTable(&languageBinding{}) {
		if err = db.Find(&marks).Error; err != nil {
			return err
		}
		if len(marks) > 1 {
			return fmt.Errorf("invalid database language metadata")
		}
	}
	done, err := successfulVersions(db)
	if err != nil {
		return err
	}
	if len(marks) == 1 {
		mark := marks[0]
		if err = g.match(mark); err != nil {
			return err
		}
		g.managed = true
		switch mark.State {
		case "complete":
			return g.completedVersions(done)
		case "legacy":
			if !done[g.scripts[0].Version] {
				return fmt.Errorf("legacy database lost its initialization history")
			}
			return nil
		case "pending":
			if !sqlEnabled {
				return fmt.Errorf("initialization is pending but sql-migrate is disabled")
			}
			var hashes map[string]string
			if err = json.Unmarshal([]byte(mark.PendingScripts), &hashes); err != nil {
				return fmt.Errorf("invalid pending SQL snapshot: %w", err)
			}
			if !reflect.DeepEqual(hashes, g.hashes) {
				return fmt.Errorf("pending initialization SQL changed; manual recovery is required")
			}
			if err = g.retryable(db, objects, models, done); err != nil {
				return err
			}
			g.pending = true
			return nil
		default:
			return fmt.Errorf("unknown database initialization state %q", mark.State)
		}
	}
	fresh := true
	for _, object := range objects {
		if object.TblName != "seed_database_language" {
			fresh = false
			break
		}
	}
	if !fresh {
		if g.language != "zh-CN" {
			return fmt.Errorf("existing database has no language binding; automatic conversion is not supported")
		}
		if !done[g.scripts[0].Version] {
			return fmt.Errorf("existing database has no valid initialization history; manual recovery is required")
		}
		// Existing Chinese installations retain their migration behavior and data.
		if err = db.AutoMigrate(&languageBinding{}); err != nil {
			return err
		}
		if err = db.Create(&languageBinding{ID: 1, Source: g.source, Language: g.language, State: "legacy"}).Error; err != nil {
			return err
		}
		g.managed = true
		return nil
	}
	if !sqlEnabled {
		return fmt.Errorf("empty database requires sql-migrate")
	}
	if err = db.AutoMigrate(&languageBinding{}); err != nil {
		return err
	}
	snapshot, err := json.Marshal(g.hashes)
	if err != nil {
		return err
	}
	if err = db.Create(&languageBinding{ID: 1, Source: g.source, Language: g.language, State: "pending", PendingScripts: string(snapshot)}).Error; err != nil {
		return err
	}
	g.managed = true
	g.pending = true
	return nil
}
func (g *Guard) retryable(db *gorm.DB, objects []schemaObject, models []interface{}, done map[string]bool) error {
	allowed := map[string]bool{"seed_database_language": true, "schema_migrations": true}
	for _, model := range models {
		statement := &gorm.Statement{DB: db}
		if err := statement.Parse(model); err != nil {
			return err
		}
		allowed[statement.Schema.Table] = true
	}
	completedTables := map[string]bool{}
	gap := false
	for _, s := range g.scripts {
		if !done[s.Version] {
			gap = true
			continue
		}
		if gap {
			return fmt.Errorf("initialization migration history is not an ordered prefix")
		}
		for _, table := range g.baseline[s.Version] {
			completedTables[table] = true
		}
	}
	if !gap {
		return fmt.Errorf("pending marker conflicts with completed SQL history")
	}
	for v := range done {
		if _, ok := g.baseline[v]; !ok {
			return fmt.Errorf("pending initialization contains unrelated migration %s", v)
		}
	}
	for _, object := range objects {
		if !allowed[object.TblName] || (object.Type != "table" && object.Type != "index") {
			return fmt.Errorf("pending initialization contains unknown object %q", object.Name)
		}
		if object.Type != "table" || object.Name == "seed_database_language" || object.Name == "schema_migrations" || completedTables[object.Name] {
			continue
		}
		var count int64
		if err := db.Table(object.Name).Count(&count).Error; err != nil {
			return err
		}
		if count != 0 {
			return fmt.Errorf("pending initialization contains unexpected data in %s", object.Name)
		}
	}
	// An unexecuted baseline script must not encounter existing target rows.
	for version, tables := range g.baseline {
		if done[version] {
			continue
		}
		for _, table := range tables {
			if !db.Migrator().HasTable(table) {
				continue
			}
			var count int64
			if err := db.Table(table).Count(&count).Error; err != nil {
				return err
			}
			if count != 0 {
				return fmt.Errorf("unexecuted initialization %s already has rows in %s", version, table)
			}
		}
	}
	return nil
}
func (g *Guard) completedVersions(done map[string]bool) error {
	for _, script := range g.scripts {
		if !done[script.Version] {
			return fmt.Errorf("completed initialization lacks successful SQL version %s", script.Version)
		}
	}
	return nil
}
func (g *Guard) Verify(db *gorm.DB) error {
	if !g.managed {
		return nil
	}
	var mark languageBinding
	if err := db.Take(&mark, 1).Error; err != nil {
		return err
	}
	if err := g.match(mark); err != nil {
		return err
	}
	if mark.State == "legacy" {
		done, err := successfulVersions(db)
		if err != nil {
			return err
		}
		if !done[g.scripts[0].Version] {
			return fmt.Errorf("legacy database lost its initialization history")
		}
		return nil
	}
	if mark.State != "complete" {
		return fmt.Errorf("SQL initialization did not complete")
	}
	done, err := successfulVersions(db)
	if err != nil {
		return err
	}
	return g.completedVersions(done)
}

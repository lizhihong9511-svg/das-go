package i18n

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

// This ledger belongs only to the internationalization schema. Business schema
// migrations and their migration history are deliberately not involved.
type schemaMigration struct {
	Version   uint64    `gorm:"primaryKey;autoIncrement:false"`
	Name      string    `gorm:"size:128;not null"`
	AppliedAt time.Time `gorm:"not null"`
}

func (schemaMigration) TableName() string { return "sys_i18n_schema_migration" }

var schemaMigrationMu sync.Mutex

func migrateSchema(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("i18n migration: database is nil")
	}
	if err := validateDedicatedCatalogStore(db); err != nil {
		return err
	}
	// Serialize startup calls in one process. The transaction, unique version,
	// and bounded retry also allow separate SQLite connections to race safely.
	schemaMigrationMu.Lock()
	defer schemaMigrationMu.Unlock()
	var err error
	for attempt := 0; attempt < 5; attempt++ {
		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.AutoMigrate(&schemaMigration{}); err != nil {
				return err
			}
			// The local manual-field pilot used v5 before the deployed shared
			// dictionary migrations were integrated. Move only that named ledger
			// entry to v7 so deployed v5/v6 still execute in this transaction.
			if err := relocateManualPilotMigration(tx); err != nil {
				return err
			}
			var count int64
			if err := tx.Model(&schemaMigration{}).Where("version = ?", 1).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				if err := migrateSourceLanguageIdentity(tx); err != nil {
					return err
				}
				if err := tx.Create(&schemaMigration{Version: 1, Name: "source_language_identity", AppliedAt: time.Now().UTC()}).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(&schemaMigration{}).Where("version = ?", 2).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				if !tx.Migrator().HasColumn(&legacyV4Translation{}, "LastUsedAt") {
					if err := tx.Migrator().AddColumn(&legacyV4Translation{}, "LastUsedAt"); err != nil {
						return err
					}
				}
				if err := tx.Create(&schemaMigration{Version: 2, Name: "translation_usage_time", AppliedAt: time.Now().UTC()}).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(&schemaMigration{}).Where("version = ?", 3).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				if err := migrateManagementIndexes(tx); err != nil {
					return err
				}
				if err := tx.Create(&schemaMigration{Version: 3, Name: "translation_management_indexes", AppliedAt: time.Now().UTC()}).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(&schemaMigration{}).Where("version = ?", 4).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				if err := tx.AutoMigrate(&legacyV4Release{}, &CatalogSnapshotRecord{}, &CatalogSyncRecord{}); err != nil {
					return err
				}
				if err := tx.Create(&schemaMigration{Version: 4, Name: "confirmed_service_catalogs", AppliedAt: time.Now().UTC()}).Error; err != nil {
					return err
				}
			}
			// v5 compacts snapshots using the current cleanup helper. Add the
			// nullable automatic link first so old v4 stores can be read by it.
			if err := tx.AutoMigrate(&CatalogSnapshotRecord{}); err != nil {
				return err
			}
			if err := tx.Model(&schemaMigration{}).Where("version = ?", 5).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				if err := migrateSharedCurrent(tx); err != nil {
					return err
				}
				if err := tx.Create(&schemaMigration{Version: 5, Name: "shared_translations_current_rules", AppliedAt: time.Now().UTC()}).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(&schemaMigration{}).Where("version = ?", 6).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				if err := migrateCompactTranslationUsage(tx); err != nil {
					return err
				}
				if err := tx.Create(&schemaMigration{Version: 6, Name: "compact_translation_usage", AppliedAt: time.Now().UTC()}).Error; err != nil {
					return err
				}
			}
			if err := tx.AutoMigrate(&CatalogSnapshotRecord{}, &ManualCatalogField{}); err != nil {
				return err
			}
			if err := tx.Model(&schemaMigration{}).Where("version = ?", 7).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return tx.Create(&schemaMigration{Version: 7, Name: "manual_response_fields", AppliedAt: time.Now().UTC()}).Error
			}
			return nil
		})
		if err == nil || !retryableMigrationError(err) {
			return err
		}
		select {
		case <-db.Statement.Context.Done():
			return db.Statement.Context.Err()
		case <-time.After(time.Duration(attempt+1) * 25 * time.Millisecond):
		}
	}
	return fmt.Errorf("i18n migration after retries: %w", err)
}

func relocateManualPilotMigration(tx *gorm.DB) error {
	var rows []schemaMigration
	if err := tx.Where("version = ?", 5).Find(&rows).Error; err != nil {
		return err
	}
	if len(rows) == 0 || rows[0].Name != "manual_response_fields" {
		return nil
	}
	if !tx.Migrator().HasTable(&ManualCatalogField{}) || !tx.Migrator().HasColumn(&CatalogSnapshotRecord{}, "AutomaticVersion") {
		return fmt.Errorf("manual pilot migration ledger does not match its schema")
	}
	var occupied int64
	if err := tx.Model(&schemaMigration{}).Where("version = ?", 7).Count(&occupied).Error; err != nil {
		return err
	}
	if occupied != 0 {
		return fmt.Errorf("manual pilot migration conflicts with existing v7")
	}
	return tx.Model(&schemaMigration{}).Where("version = ? AND name = ?", 5, "manual_response_fields").UpdateColumn("version", 7).Error
}

func migrateManagementIndexes(tx *gorm.DB) error {
	// Other supported database dialects retain their native timestamp queries.
	// Do not install SQLite expression indexes on those connections.
	if tx.Dialector.Name() != "sqlite" {
		return nil
	}
	// Exact management lookup deliberately uses the hash index. Repair an old
	// database whose index was removed independently of its migration ledger.
	hashIndex := tx.NamingStrategy.IndexName((Translation{}).TableName(), "SourceHash")
	if !tx.Migrator().HasIndex(&legacyV4Translation{}, hashIndex) {
		if err := tx.Migrator().CreateIndex(&legacyV4Translation{}, hashIndex); err != nil {
			return err
		}
	}
	for _, statement := range []string{
		`CREATE INDEX IF NOT EXISTS idx_i18n_translation_recent ON sys_i18n_translation(target_lang, julianday(created_at) DESC, id DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_i18n_translation_category_recent ON sys_i18n_translation(target_lang, resource_code, field_code, julianday(created_at) DESC, id DESC)`,
	} {
		if err := tx.Exec(statement).Error; err != nil {
			return err
		}
	}
	return nil
}

func migrateSourceLanguageIdentity(tx *gorm.DB) error {
	if err := tx.AutoMigrate(&legacyV4Release{}, &legacyV4Rule{}, &legacyV4Translation{}); err != nil {
		return err
	}
	// NULL and empty both mean unknown; never assign a language by inspecting text.
	for _, model := range []any{&legacyV4Translation{}} {
		if err := tx.Model(model).Where("source_lang IS NULL").UpdateColumn("source_lang", "").Error; err != nil {
			return err
		}
	}
	// AutoMigrate will not update an existing index with the same name. Explicitly
	// replace these old identities so distinct source languages can coexist.
	for _, index := range []struct {
		model any
		name  string
	}{{&legacyV4Translation{}, "translation_identity"}} {
		if tx.Migrator().HasIndex(index.model, index.name) {
			if err := tx.Migrator().DropIndex(index.model, index.name); err != nil {
				return err
			}
		}
		if err := tx.Migrator().CreateIndex(index.model, index.name); err != nil {
			return err
		}
	}
	return nil
}

func retryableMigrationError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "database is locked") ||
		strings.Contains(message, "database table is locked") ||
		strings.Contains(message, "sqlite_busy") ||
		strings.Contains(message, "deadlock") ||
		strings.Contains(message, "table sys_i18n_schema_migration already exists") ||
		strings.Contains(message, "unique constraint failed: sys_i18n_schema_migration.version")
}

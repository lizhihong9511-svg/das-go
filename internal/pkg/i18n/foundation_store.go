package i18n

import (
	"context"
	"fmt"
	"os"
	"time"

	"gorm.io/gorm"
)

// validateDedicatedCatalogStore runs before schema writes. The old config store
// remains a read-only migration source, never an implicit v4 migration target.
func validateDedicatedCatalogStore(db *gorm.DB) error {
	if db == nil || db.Dialector.Name() != "sqlite" {
		return fmt.Errorf("confirmed i18n catalogs require a dedicated SQLite store")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var entries []struct{ Name, Type string }
	if err := db.WithContext(ctx).Raw("SELECT name,type FROM sqlite_master WHERE type IN ('table','view','trigger') AND name NOT LIKE 'sqlite_%'").Scan(&entries).Error; err != nil {
		return fmt.Errorf("inspect dedicated i18n schema: %w", err)
	}
	for _, entry := range entries {
		allowed := false
		for _, name := range transferTables {
			allowed = allowed || entry.Type == "table" && entry.Name == name
		}
		if !allowed {
			return fmt.Errorf("dedicated i18n store contains non-i18n schema: %s (%s)", entry.Name, entry.Type)
		}
	}
	return nil
}

// A renamed data source must not silently replace existing human corrections
// and rule history with a new empty database. This is a startup guard, not an
// automatic migration; TransferSQLite remains the explicit checked operation.
func validateStoreCutover(legacy, target *gorm.DB) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return validateStoreCutoverContext(ctx, legacy, target)
}

func validateStoreCutoverContext(ctx context.Context, legacy, target *gorm.DB) error {
	if legacy == nil || target == nil {
		return fmt.Errorf("i18n cutover database is nil")
	}
	if legacy.Dialector.Name() != "sqlite" || target.Dialector.Name() != "sqlite" {
		return fmt.Errorf("dedicated i18n cutover requires SQLite stores; set i18n.enabled=false or restore the previous program and configuration until a supported SQLite cutover is prepared")
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("i18n cutover probe: %w", err)
	}
	if legacy == target {
		return fmt.Errorf("dedicated i18n store must be different from the legacy config database")
	}
	file := func(db *gorm.DB) (string, error) {
		var databases []struct{ Name, File string }
		if err := db.WithContext(ctx).Raw("PRAGMA database_list").Scan(&databases).Error; err != nil {
			return "", err
		}
		for _, database := range databases {
			if database.Name == "main" {
				return database.File, nil
			}
		}
		return "", fmt.Errorf("cannot identify the main SQLite file")
	}
	legacyFile, err := file(legacy)
	if err != nil {
		return fmt.Errorf("probe legacy config SQLite file: %w", err)
	}
	targetFile, err := file(target)
	if err != nil {
		return fmt.Errorf("probe dedicated i18n SQLite file: %w", err)
	}
	if targetFile == "" {
		return fmt.Errorf("dedicated i18n store must be a persistent SQLite file")
	}
	targetInfo, err := os.Stat(targetFile)
	if err != nil {
		return fmt.Errorf("stat dedicated i18n SQLite file: %w", err)
	}
	if legacyFile != "" {
		legacyInfo, err := os.Stat(legacyFile)
		if err != nil {
			return fmt.Errorf("stat legacy config SQLite file: %w", err)
		}
		if os.SameFile(legacyInfo, targetInfo) {
			return fmt.Errorf("dedicated i18n store must not point to the legacy config SQLite file")
		}
	}
	// sqlite.Migrator.HasTable discards query errors and can treat an unreadable
	// legacy store as empty. Probe catalog and data explicitly, failing closed.
	empty := func(db *gorm.DB, dedicated bool) (bool, error) {
		var entries []struct{ Name, Type string }
		if err := db.WithContext(ctx).Raw("SELECT name,type FROM sqlite_master WHERE type IN ('table','view','trigger') AND name NOT LIKE 'sqlite_%'").Scan(&entries).Error; err != nil {
			return false, err
		}
		present := make(map[string]bool)
		for _, entry := range entries {
			allowed := false
			for _, name := range transferTables {
				allowed = allowed || (entry.Name == name && entry.Type == "table")
			}
			if dedicated && !allowed {
				return false, fmt.Errorf("dedicated i18n target contains non-i18n schema: %s", entry.Name)
			}
			if entry.Type == "table" {
				present[entry.Name] = true
			}
		}
		// A catalog preview alone does not prove that legacy translations and
		// rule history were transferred into this target.
		for _, table := range []string{"sys_i18n_rule_release", "sys_i18n_rule", "sys_i18n_translation"} {
			if !present[table] {
				continue
			}
			var exists bool
			if err := db.WithContext(ctx).Raw("SELECT EXISTS (SELECT 1 FROM " + quoteTransferIdentifier(table) + " LIMIT 1)").Scan(&exists).Error; err != nil {
				return false, err
			}
			if exists {
				return false, nil
			}
		}
		return true, nil
	}
	targetEmpty, err := empty(target, true)
	if err != nil {
		return fmt.Errorf("probe dedicated i18n schema: %w", err)
	}
	legacyEmpty, err := empty(legacy, false)
	if err != nil || legacyEmpty {
		return err
	}
	if targetEmpty {
		return fmt.Errorf("legacy config contains i18n data but the dedicated store is empty: run cmd/i18n-migrate --offline with the source and target paths before cutover; otherwise set i18n.enabled=false or restore the previous program and configuration")
	}
	return nil
}

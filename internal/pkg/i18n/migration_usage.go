package i18n

import "gorm.io/gorm"

// A single service mask retains delayed usage validation without storing route,
// field or scene references. The caller owns the migration transaction.
func migrateCompactTranslationUsage(tx *gorm.DB) error {
	if !tx.Migrator().HasColumn(&Translation{}, "UsageServiceMask") {
		if err := tx.Migrator().AddColumn(&Translation{}, "UsageServiceMask"); err != nil {
			return err
		}
	}
	if !tx.Migrator().HasTable(&legacyV5TranslationLocation{}) {
		return nil
	}
	for _, service := range CatalogServiceCodes() {
		mask := usageServiceMask(service)
		if mask == 0 {
			continue
		}
		ids := tx.Session(&gorm.Session{NewDB: true}).Model(&legacyV5TranslationLocation{}).
			Select("DISTINCT translation_id").Where("service_code = ?", service)
		if err := tx.Model(&Translation{}).Where("id IN (?)", ids).
			UpdateColumn("usage_service_mask", gorm.Expr("usage_service_mask | ?", mask)).Error; err != nil {
			return err
		}
	}
	return tx.Migrator().DropTable(&legacyV5TranslationLocation{})
}

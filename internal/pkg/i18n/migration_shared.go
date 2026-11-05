package i18n

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
)

func migrateSharedCurrent(tx *gorm.DB) error {
	if err := tx.AutoMigrate(&legacyV5TranslationLocation{}, &RetiredTranslation{}); err != nil {
		return err
	}
	head, err := latest(tx)
	if err != nil {
		return err
	}
	var allRules []Rule
	if err = tx.Order("release_id, id").Find(&allRules).Error; err != nil {
		return err
	}
	var old []legacyV5Translation
	if err = tx.Find(&old).Error; err != nil {
		return err
	}
	var high uint64
	for _, row := range old {
		if row.ID > high {
			high = row.ID
		}
	}
	if tx.Dialector.Name() == "sqlite" {
		var seq uint64
		if err = tx.Raw("SELECT COALESCE(MAX(seq),0) FROM sqlite_sequence WHERE name = ?", (Translation{}).TableName()).Scan(&seq).Error; err != nil {
			return err
		}
		if seq > high {
			high = seq
		}
	}
	owners := map[string]map[string]bool{}
	for _, r := range allRules {
		if !r.Enabled {
			continue
		}
		key := usageSourceKey(r)
		if owners[key] == nil {
			owners[key] = map[string]bool{}
		}
		owners[key][r.ServiceCode] = true
	}
	retired := []RetiredTranslation{}
	disabled := map[string]legacyV5Translation{}
	for _, row := range old {
		retired = append(retired, RetiredTranslation{TranslationID: row.ID})
		for service := range owners[row.ResourceCode+"\x00"+row.FieldCode+"\x00"+row.SourceLang] {
			retired = append(retired, RetiredTranslation{TranslationID: row.ID, ServiceCode: service})
		}
		if row.Status == "DISABLED" {
			row.ID = 0
			row.ResourceCode = ""
			row.FieldCode = ""
			row.SourceText = strings.TrimSpace(row.SourceText)
			row.SourceHash = hash(row.SourceText)
			row.TargetText = ""
			row.Locked = false
			row.TranslateSource = "AUTO"
			row.Version = 1
			row.Attempts = 0
			row.LeaseUntil = time.Time{}
			row.NextAttemptAt = time.Time{}
			row.LastError = ""
			row.LastUsedAt = nil
			disabled[identity(Translation{SourceLang: row.SourceLang, SourceHash: row.SourceHash, TargetLang: row.TargetLang})] = row
		}
	}
	if len(retired) > 0 {
		if err = tx.CreateInBatches(retired, 100).Error; err != nil {
			return err
		}
	}
	if err = tx.Where("1=1").Delete(&Translation{}).Error; err != nil {
		return err
	}
	if tx.Migrator().HasIndex(&Translation{}, "translation_identity") {
		if err = tx.Migrator().DropIndex(&Translation{}, "translation_identity"); err != nil {
			return err
		}
	}
	if err = tx.AutoMigrate(&legacyV5Translation{}, &legacyV5Release{}); err != nil {
		return err
	}
	// Explicit IDs retain the old allocation high-water mark even after deletion.
	keys := make([]string, 0, len(disabled))
	for key := range disabled {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if high == ^uint64(0) {
			return fmt.Errorf("i18n translation ID exhausted")
		}
		high++
		row := disabled[key]
		row.ID = high
		if err = tx.Create(&row).Error; err != nil {
			return err
		}
	}
	if tx.Dialector.Name() == "sqlite" {
		if err = tx.Exec("UPDATE sqlite_sequence SET seq = ? WHERE name = ?", high, (Translation{}).TableName()).Error; err != nil {
			return err
		}
	}
	current := map[string]Rule{}
	for _, r := range allRules {
		key := location(r)
		if _, exists := current[key]; !exists || r.ReleaseID == head.ID {
			if r.ReleaseID != head.ID {
				r.Enabled = false
			}
			r.ID = 0
			r.ReleaseID = currentRuleSet
			r.SourceLangMode = "INHERIT"
			r.RuleKey = hash(key)
			current[key] = r
		}
	}
	if err = tx.Where("1=1").Delete(&Rule{}).Error; err != nil {
		return err
	}
	for _, row := range current {
		if err = tx.Create(&row).Error; err != nil {
			return err
		}
	}
	if head.ID == 0 {
		err = tx.Where("1=1").Delete(&Release{}).Error
	} else {
		err = tx.Where("id <> ?", head.ID).Delete(&Release{}).Error
	}
	if err != nil {
		return err
	}
	return cleanupCatalogCandidates(tx, time.Now().UTC())
}

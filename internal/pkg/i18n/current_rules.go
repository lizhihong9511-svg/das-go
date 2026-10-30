package i18n

import (
	"context"
	"encoding/json"
	"reflect"
	"time"

	"gorm.io/gorm"
)

// Rules occupy one stable set. Release.ID is the monotonic current version,
// not a foreign key to a growing sequence of persisted rule snapshots.
const currentRuleSet uint64 = 1

func sameCurrentRule(a, b Rule) bool {
	a.ID, b.ID, a.ReleaseID, b.ReleaseID = 0, 0, 0, 0
	return reflect.DeepEqual(a, b)
}

func persistCurrentRules(tx *gorm.DB, previous, next []Rule) (bool, error) {
	before := make(map[string]Rule, len(previous))
	for _, row := range previous {
		before[location(row)] = row
	}
	changed := false
	for _, row := range next {
		old, exists := before[location(row)]
		row.ReleaseID = currentRuleSet
		if exists && sameCurrentRule(old, row) {
			continue
		}
		changed = true
		if exists {
			row.ID = old.ID
			if err := tx.Model(&Rule{}).Where("id = ?", old.ID).Select("*").Updates(&row).Error; err != nil {
				return false, err
			}
		} else {
			row.ID = 0
			if err := tx.Create(&row).Error; err != nil {
				return false, err
			}
		}
	}
	return changed, nil
}

func saveCurrentHead(tx *gorm.DB, previous, next Release) error {
	if previous.ID == 0 {
		return tx.Create(&next).Error
	}
	result := tx.Model(&Release{}).Where("id = ? AND status = ?", previous.ID, "PUBLISHED").Select("*").Updates(&next)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return ErrRuleVersionConflict
	}
	return nil
}

// An environment setting affects rule versions, never the compiled catalog
// contract. A restart with the same effective language is a no-op.
func (e *Engine) reconcileSourceLanguage(ctx context.Context) error {
	return e.translationConnection(ctx, func(db *gorm.DB) error {
		return db.Transaction(func(tx *gorm.DB) error {
			head, err := latest(tx)
			if err != nil || head.ID == 0 || head.DefaultSourceLang == e.defaultSourceLang {
				return err
			}
			var rules []Rule
			if err = tx.Where("release_id = ?", currentRuleSet).Find(&rules).Error; err != nil {
				return err
			}
			versions, err := decodeServiceVersions(head)
			if err != nil {
				return err
			}
			if versions == nil {
				versions = map[string]uint64{}
			}
			// The config-owned text scene also inherits this setting even when
			// no response field is selected. Other services still change only
			// when their enabled rules acquire a different effective language.
			scene, _ := registeredTextScene(TextSceneGraphSVGLabel)
			changed := effectiveSourceLanguage(head.DefaultSourceLang, scene.sourceLang) != effectiveSourceLanguage(e.defaultSourceLang, scene.sourceLang)
			if changed {
				versions[e.service] = head.ID + 1
			}
			for _, r := range rules {
				if r.Enabled && effectiveSourceLanguage(head.DefaultSourceLang, r.SourceLang) != effectiveSourceLanguage(e.defaultSourceLang, r.SourceLang) {
					versions[r.ServiceCode] = head.ID + 1
					changed = true
				}
			}
			next := head
			next.DefaultSourceLang = e.defaultSourceLang
			if changed {
				next.ID, next.BaseVersion, next.CreatedAt = head.ID+1, head.ID, time.Now().UTC()
				wire, err := json.Marshal(versions)
				if err != nil {
					return err
				}
				next.ServiceVersions = string(wire)
			}
			if err := saveCurrentHead(tx, head, next); err != nil {
				return err
			}
			return cleanupCatalogCandidates(tx, time.Now().UTC())
		})
	})
}

package i18n

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
)

// setTranslationEnabled deliberately does not change translation provenance or
// manual protection. Enabling a migrated decision without saved text leaves it
// pending; only a subsequent translation request may generate that text.
func (e *Engine) setTranslationEnabled(ctx context.Context, id, version uint64, enabled bool) (TranslationView, error) {
	if id == 0 || version == 0 {
		return TranslationView{}, errManagementInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, translationSaveBudget)
	defer cancel()
	var row Translation
	for attempt := 0; ; attempt++ {
		err := e.translationConnection(ctx, func(db *gorm.DB) error {
			changed := false
			transactionErr := db.Transaction(func(tx *gorm.DB) error {
				if err := tx.Select(translationManagementColumns).First(&row, id).Error; err != nil {
					if err == gorm.ErrRecordNotFound {
						return translationNotFound(tx, id)
					}
					return err
				}
				if row.Version != version {
					return errTranslationVersion
				}
				if row.Status != "READY" && row.Status != "DISABLED" && row.Status != "PENDING" {
					return errManagementInvalid
				}
				status := "DISABLED"
				if enabled {
					if !utf8.ValidString(row.TargetText) || len(row.TargetText) > sharedMaxText {
						return errManagementInvalid
					}
					status = "READY"
					if strings.TrimSpace(row.TargetText) == "" {
						status = "PENDING"
					}
				}
				if row.Status == status {
					return nil
				}
				result := tx.Model(&Translation{}).Where("id = ? AND version = ? AND status = ?", id, version, row.Status).Updates(map[string]any{
					"status": status, "version": gorm.Expr("version + 1"), "updated_at": time.Now().UTC(),
				})
				if result.Error != nil {
					return result.Error
				}
				if result.RowsAffected != 1 {
					return errTranslationVersion
				}
				if err := tx.Select(translationManagementColumns).First(&row, id).Error; err != nil {
					return err
				}
				changed = true
				return nil
			})
			if transactionErr == nil && changed {
				// Invalidate after COMMIT, even if connection restoration fails.
				e.rotateCacheEpoch()
			}
			return transactionErr
		})
		if err == nil || e.db.Dialector.Name() != "sqlite" || !rulePublicationBusy(err) {
			return translationView(row), err
		}
		delay := time.Duration(attempt+1) * 5 * time.Millisecond
		if delay > 25*time.Millisecond {
			delay = 25 * time.Millisecond
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return TranslationView{}, ctx.Err()
		case <-timer.C:
		}
	}
}

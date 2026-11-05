package i18n

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

var errTranslationRetired = errors.New("translation was retired; refresh the list")

// These persisted bits are stable and must not depend on catalog ordering.
func usageServiceMask(service string) uint64 {
	switch service {
	case "das-config-server":
		return 1
	case "das-basic-server":
		return 2
	case "das-dispatch-server":
		return 4
	case "das-graph-server":
		return 8
	case "das-fault-server":
		return 16
	case "das-forecast-server":
		return 32
	default:
		return 0
	}
}

// Old IDs need compact compatibility tombstones, not original text or locations.
type RetiredTranslation struct {
	TranslationID uint64 `gorm:"primaryKey;autoIncrement:false"`
	ServiceCode   string `gorm:"primaryKey;size:64"`
}

func (RetiredTranslation) TableName() string { return "sys_i18n_translation_retired" }

func translationNotFound(db *gorm.DB, id uint64) error {
	var n int64
	if err := db.Model(&RetiredTranslation{}).Where("translation_id = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return errTranslationRetired
	}
	return errManagementNotFound
}

const maxUsageGrantMemo = 4096

// Keep only a bounded memo of monotonic service grants. This is not an access
// log or a location index. A stale Redis value cannot cause a write every hit.
func (e *Engine) rememberUsageGrant(id, mask uint64) {
	if e.usageGrants == nil {
		e.usageGrants = make(map[uint64]uint64)
	}
	if _, exists := e.usageGrants[id]; !exists {
		if len(e.usageGrantOrder) < maxUsageGrantMemo {
			e.usageGrantOrder = append(e.usageGrantOrder, id)
		} else {
			delete(e.usageGrants, e.usageGrantOrder[e.usageGrantNext])
			e.usageGrantOrder[e.usageGrantNext] = id
			e.usageGrantNext = (e.usageGrantNext + 1) % maxUsageGrantMemo
		}
	}
	e.usageGrants[id] |= mask
}

// Only shared resolve needs a service grant for a later usage acknowledgement.
// Local config/SVG lookups have no grant writes. Already-granted cache or DB
// rows return without SQL; a first service use sets one bit on the existing row.
func (e *Engine) grantTranslationUsage(ctx context.Context, service string, found map[string]Translation) error {
	mask := usageServiceMask(service)
	if mask == 0 {
		return sharedError(403, "SERVICE_NOT_ALLOWED")
	}
	missing := make([]uint64, 0, len(found))
	e.usageGrantMu.Lock()
	for _, row := range found {
		if row.ID != 0 && row.Status == "READY" && row.UsageServiceMask&mask == 0 && e.usageGrants[row.ID]&mask == 0 {
			missing = append(missing, row.ID)
		}
	}
	e.usageGrantMu.Unlock()
	if len(missing) == 0 {
		return nil
	}
	var affected int64
	err := e.translationConnection(ctx, func(db *gorm.DB) error {
		for start := 0; start < len(missing); start += 200 {
			end := start + 200
			if end > len(missing) {
				end = len(missing)
			}
			result := db.Model(&Translation{}).Where("id IN ? AND status = ? AND (usage_service_mask & ?) = 0", missing[start:end], "READY", mask).
				UpdateColumn("usage_service_mask", gorm.Expr("usage_service_mask | ?", mask))
			if result.Error != nil {
				return result.Error
			}
			affected += result.RowsAffected
		}
		return nil
	})
	if err != nil {
		return err
	}
	if affected != int64(len(missing)) {
		// A concurrent disable or grant won. Only this exceptional first-use
		// branch rereads authoritative content; never grant from a stale READY.
		current, err := e.lookupDatabase(ctx, found)
		if err != nil {
			return err
		}
		e.usageGrantMu.Lock()
		defer e.usageGrantMu.Unlock()
		for key := range found {
			row, ok := current[key]
			if !ok {
				delete(found, key)
				continue
			}
			found[key] = row
			if row.UsageServiceMask&mask != 0 {
				e.rememberUsageGrant(row.ID, mask)
			}
		}
		return nil
	}
	e.usageGrantMu.Lock()
	for _, id := range missing {
		e.rememberUsageGrant(id, mask)
	}
	e.usageGrantMu.Unlock()
	return nil
}

// The asynchronous usage path checks the primary rows, never a location table.
// Retirement compatibility remains service-scoped and discards old IDs.
func (e *Engine) authorizeTranslationUsage(ctx context.Context, service string, used map[uint64]time.Time) error {
	mask := usageServiceMask(service)
	if mask == 0 {
		return sharedError(403, "USAGE_NOT_ALLOWED")
	}
	ids := make([]uint64, 0, len(used))
	for id := range used {
		ids = append(ids, id)
	}
	return e.translationConnection(ctx, func(db *gorm.DB) error {
		allowed := make(map[uint64]bool)
		for start := 0; start < len(ids); start += 200 {
			end := start + 200
			if end > len(ids) {
				end = len(ids)
			}
			var rows []Translation
			if err := db.Select("id").Where("id IN ? AND (usage_service_mask & ?) <> 0", ids[start:end], mask).Find(&rows).Error; err != nil {
				return err
			}
			for _, row := range rows {
				allowed[row.ID] = true
			}
			var retired []RetiredTranslation
			if err := db.Where("service_code = ? AND translation_id IN ?", service, ids[start:end]).Find(&retired).Error; err != nil {
				return err
			}
			for _, row := range retired {
				allowed[row.TranslationID] = true
				delete(used, row.TranslationID)
			}
		}
		for _, id := range ids {
			if !allowed[id] {
				return sharedError(403, "USAGE_NOT_ALLOWED")
			}
		}
		return nil
	})
}

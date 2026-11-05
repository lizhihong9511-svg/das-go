package i18n

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
)

const managementReadBudget = 2 * time.Second

type TranslationView struct {
	ID              string     `json:"id"`
	Version         string     `json:"version"`
	ResourceCode    string     `json:"resourceCode"`
	FieldCode       string     `json:"fieldCode"`
	SourceLang      string     `json:"sourceLang"`
	TargetLang      string     `json:"targetLang"`
	SourceText      string     `json:"sourceText"`
	TargetText      *string    `json:"targetText"`
	TranslateSource *string    `json:"translateSource"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	LastUsedAt      *time.Time `json:"lastUsedAt"`
}

func translationView(row Translation) TranslationView {
	var text, source *string
	if row.TargetText != "" {
		value := row.TargetText
		text = &value
	}
	if row.TranslateSource == "AUTO" || row.TranslateSource == "MANUAL" {
		value := row.TranslateSource
		source = &value
	}
	return TranslationView{ID: strconv.FormatUint(row.ID, 10), Version: strconv.FormatUint(row.Version, 10), ResourceCode: "", FieldCode: "", SourceLang: row.SourceLang, TargetLang: row.TargetLang, SourceText: row.SourceText, TargetText: text, TranslateSource: source, Status: row.Status, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, LastUsedAt: row.LastUsedAt}
}

type translationSearch struct {
	SourceLang   string `json:"sourceLang,omitempty"`
	TargetLang   string `json:"targetLang"`
	Keyword      string `json:"keyword,omitempty"`
	SearchMode   string `json:"searchMode,omitempty"`
	ResourceCode string `json:"resourceCode,omitempty"`
	FieldCode    string `json:"fieldCode,omitempty"`
	Source       string `json:"source,omitempty"`
	Status       string `json:"status,omitempty"`
	TimeType     string `json:"timeType"`
	From         string `json:"from,omitempty"`
	To           string `json:"to,omitempty"`
	PageSize     int    `json:"pageSize"`
}

type translationCursor struct {
	Version     int       `json:"v"`
	Filter      string    `json:"filter"`
	AnchorTime  time.Time `json:"anchorTime"`
	AnchorID    uint64    `json:"anchorId,string"`
	BeforeTime  time.Time `json:"beforeTime"`
	BeforeID    uint64    `json:"beforeId,string"`
	AnchorOrder float64   `json:"anchorOrder,omitempty"`
	BeforeOrder float64   `json:"beforeOrder,omitempty"`
}

type TranslationPage struct {
	Rows       []TranslationView `json:"rows"`
	HasNext    bool              `json:"hasNext"`
	NextCursor *string           `json:"nextCursor"`
}

const translationManagementColumns = "id, version, resource_code, field_code, source_lang, target_lang, source_text, target_text, translate_source, status, created_at, updated_at, last_used_at"

func positiveID(value string, allowZero bool) (uint64, error) {
	n, err := strconv.ParseUint(value, 10, 64)
	if err != nil || (!allowZero && n == 0) || strconv.FormatUint(n, 10) != value {
		return 0, errManagementInvalid
	}
	return n, nil
}

func (e *Engine) translationDetail(ctx context.Context, id uint64) (TranslationView, error) {
	ctx, cancel := context.WithTimeout(ctx, managementReadBudget)
	defer cancel()
	var row Translation
	err := e.translationConnection(ctx, func(db *gorm.DB) error { return db.Select(translationManagementColumns).First(&row, id).Error })
	if err == gorm.ErrRecordNotFound {
		err = e.translationConnection(ctx, func(db *gorm.DB) error { return translationNotFound(db, id) })
	}
	return translationView(row), err
}

func (e *Engine) modifyTranslation(ctx context.Context, id, version uint64, text string) (TranslationView, error) {
	if !utf8.ValidString(text) || strings.TrimSpace(text) == "" || len(text) > 16384 || version == 0 {
		return TranslationView{}, errManagementInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	var row Translation
	for attempt := 0; ; attempt++ {
		err := e.translationConnection(ctx, func(db *gorm.DB) error {
			transactionErr := db.Transaction(func(tx *gorm.DB) error {
				var prior Translation
				if err := tx.Select("id", "version", "status").First(&prior, id).Error; err != nil {
					if err == gorm.ErrRecordNotFound {
						return translationNotFound(tx, id)
					}
					return err
				}
				if prior.Version != version {
					return errTranslationVersion
				}
				status := "READY"
				if prior.Status == "DISABLED" {
					status = "DISABLED"
				}
				result := tx.Model(&Translation{}).Where("id = ? AND version = ?", id, version).Updates(map[string]any{
					"target_text": text, "translate_source": "MANUAL", "locked": true, "status": status,
					"version": gorm.Expr("version + 1"), "updated_at": time.Now().UTC(), "lease_until": time.Time{}, "next_attempt_at": time.Time{}, "last_error": "",
				})
				if result.Error != nil {
					return result.Error
				}
				if result.RowsAffected != 1 {
					return errTranslationVersion
				}
				return tx.Select(translationManagementColumns).First(&row, id).Error
			})
			if transactionErr == nil {
				// Rotate immediately after commit, even if restoring SQLite's
				// connection settings later reports an error to the caller.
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

func validateTranslationSearch(s *translationSearch) error {
	if s.TargetLang == "" {
		s.TargetLang = "en"
	}
	if !supportedSourceLanguage(s.TargetLang) || (s.SourceLang != "" && !supportedSourceLanguage(s.SourceLang)) {
		return errManagementInvalid
	}
	s.Keyword = strings.TrimSpace(s.Keyword)
	// The legacy/default contains mode stays absent from the canonical cursor
	// filter, so both keyword-query spellings retain the same semantics.
	if s.SearchMode == "contains" {
		s.SearchMode = ""
	}
	if s.SearchMode != "" && s.SearchMode != "exact" {
		return errManagementInvalid
	}
	if !utf8.ValidString(s.Keyword) || (s.SearchMode == "exact" && len(s.Keyword) > sharedMaxText) || (s.SearchMode == "" && utf8.RuneCountInString(s.Keyword) > 128) {
		return errManagementInvalid
	}
	// Shared records have no interface/field ownership. Reject retired filters
	// explicitly instead of silently widening an old client's query.
	if s.ResourceCode != "" || s.FieldCode != "" {
		return errManagementInvalid
	}
	if s.Source != "" && s.Source != "AUTO" && s.Source != "MANUAL" {
		return errManagementInvalid
	}
	if s.Status != "" && s.Status != "READY" && s.Status != "PENDING" && s.Status != "PROCESSING" && s.Status != "FAILED" && s.Status != "DISABLED" {
		return errManagementInvalid
	}
	if s.TimeType == "" {
		s.TimeType = "createdAt"
	}
	if s.TimeType != "createdAt" && s.TimeType != "updatedAt" && s.TimeType != "lastUsedAt" {
		return errManagementInvalid
	}
	var from, to time.Time
	if s.From != "" {
		var err error
		from, err = time.Parse(time.RFC3339Nano, s.From)
		if err != nil {
			return errManagementInvalid
		}
		s.From = from.UTC().Format(time.RFC3339Nano)
	}
	if s.To != "" {
		var err error
		to, err = time.Parse(time.RFC3339Nano, s.To)
		if err != nil {
			return errManagementInvalid
		}
		s.To = to.UTC().Format(time.RFC3339Nano)
	}
	if !from.IsZero() && !to.IsZero() && !from.Before(to) {
		return errManagementInvalid
	}
	if s.PageSize == 0 {
		s.PageSize = 20
	}
	if s.PageSize < 1 || s.PageSize > 100 {
		return errManagementInvalid
	}
	return nil
}

func decodeTranslationCursor(raw string, s translationSearch) (*translationCursor, error) {
	if raw == "" {
		return nil, nil
	}
	if len(raw) > 2048 {
		return nil, errManagementCursor
	}
	data, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, errManagementCursor
	}
	var cursor translationCursor
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&cursor); err != nil {
		return nil, errManagementCursor
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return nil, errManagementCursor
	}
	canonical, _ := json.Marshal(s)
	if cursor.Version != 2 || cursor.Filter != hash(string(canonical)) || cursor.AnchorID == 0 || cursor.BeforeID == 0 || cursor.AnchorTime.IsZero() || cursor.BeforeTime.IsZero() {
		return nil, errManagementCursor
	}
	if cursor.AnchorOrder == 0 && cursor.BeforeOrder == 0 {
		if cursor.BeforeTime.After(cursor.AnchorTime) || (cursor.BeforeTime.Equal(cursor.AnchorTime) && cursor.BeforeID > cursor.AnchorID) {
			return nil, errManagementCursor
		}
	} else if cursor.AnchorOrder <= 0 || cursor.BeforeOrder <= 0 || cursor.BeforeOrder > cursor.AnchorOrder || (cursor.BeforeOrder == cursor.AnchorOrder && cursor.BeforeID > cursor.AnchorID) || cursor.BeforeTime.After(cursor.AnchorTime.Add(time.Millisecond)) {
		return nil, errManagementCursor
	}
	return &cursor, nil
}

func (e *Engine) listTranslations(ctx context.Context, search translationSearch, rawCursor string) (TranslationPage, error) {
	page := TranslationPage{Rows: []TranslationView{}}
	if err := validateTranslationSearch(&search); err != nil {
		return page, err
	}
	cursor, err := decodeTranslationCursor(rawCursor, search)
	if err != nil {
		return page, err
	}
	ctx, cancel := context.WithTimeout(ctx, managementReadBudget)
	defer cancel()
	var rows []struct {
		Translation
		ManagementOrder float64 `gorm:"column:management_order"`
	}
	err = e.translationConnection(ctx, func(db *gorm.DB) error {
		q := db.Model(&Translation{}).Select(translationManagementColumns).Where("target_lang = ?", search.TargetLang)
		sqlite := db.Dialector.Name() == "sqlite"
		if sqlite {
			q = q.Select(translationManagementColumns + ", julianday(created_at) AS management_order")
		}
		if cursor != nil && ((sqlite && cursor.AnchorOrder == 0) || (!sqlite && cursor.AnchorOrder != 0)) {
			return errManagementCursor
		}
		for _, filter := range []struct{ column, value string }{{"source_lang", search.SourceLang}, {"translate_source", search.Source}, {"status", search.Status}} {
			if filter.value != "" {
				q = q.Where(filter.column+" = ?", filter.value)
			}
		}
		if search.Keyword != "" {
			if search.SearchMode == "exact" {
				// Use precisely the same normalization/hash as the write path.
				// The text check also rejects an inconsistent legacy/hash row.
				if sqlite {
					// Without statistics SQLite may prefer the recent-order index
					// and scan every target-language row to avoid a tiny sort. This
					// path must first narrow candidates using the existing hash index.
					index := db.NamingStrategy.IndexName((Translation{}).TableName(), "SourceHash")
					q = q.Table("sys_i18n_translation INDEXED BY " + q.Statement.Quote(index))
				}
				q = q.Where("source_hash = ? AND source_text = ?", hash(search.Keyword), search.Keyword)
			} else {
				escaped := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(search.Keyword)
				q = q.Where("(source_text LIKE ? ESCAPE '!' OR target_text LIKE ? ESCAPE '!')", "%"+escaped+"%", "%"+escaped+"%")
			}
		}
		column := map[string]string{"createdAt": "created_at", "updatedAt": "updated_at", "lastUsedAt": "last_used_at"}[search.TimeType]
		for _, bound := range []struct{ value, operator string }{{search.From, ">="}, {search.To, "<"}} {
			if bound.value != "" {
				value, _ := time.Parse(time.RFC3339Nano, bound.value)
				if db.Dialector.Name() == "sqlite" {
					q = q.Where(fmt.Sprintf("julianday(%s) %s julianday(?)", column, bound.operator), value)
				} else {
					q = q.Where(column+" "+bound.operator+" ?", value)
				}
			}
		}
		if cursor != nil {
			if sqlite {
				q = q.Where("(julianday(created_at) < ? OR (julianday(created_at) = ? AND id <= ?))", cursor.AnchorOrder, cursor.AnchorOrder, cursor.AnchorID).Where("(julianday(created_at) < ? OR (julianday(created_at) = ? AND id < ?))", cursor.BeforeOrder, cursor.BeforeOrder, cursor.BeforeID)
			} else {
				q = q.Where("(created_at < ? OR (created_at = ? AND id <= ?))", cursor.AnchorTime, cursor.AnchorTime, cursor.AnchorID).Where("(created_at < ? OR (created_at = ? AND id < ?))", cursor.BeforeTime, cursor.BeforeTime, cursor.BeforeID)
			}
		}
		if sqlite {
			return q.Order("julianday(created_at) DESC, id DESC").Limit(search.PageSize + 1).Find(&rows).Error
		}
		return q.Order("created_at DESC, id DESC").Limit(search.PageSize + 1).Find(&rows).Error
	})
	if err != nil {
		return page, err
	}
	if len(rows) == 0 {
		return page, nil
	}
	anchorTime, anchorID := rows[0].CreatedAt, rows[0].ID
	anchorOrder := rows[0].ManagementOrder
	if cursor != nil {
		anchorTime, anchorID = cursor.AnchorTime, cursor.AnchorID
		anchorOrder = cursor.AnchorOrder
	}
	page.HasNext = len(rows) > search.PageSize
	if page.HasNext {
		rows = rows[:search.PageSize]
	}
	for _, row := range rows {
		page.Rows = append(page.Rows, translationView(row.Translation))
	}
	if page.HasNext {
		last := rows[len(rows)-1]
		canonical, _ := json.Marshal(search)
		data, _ := json.Marshal(translationCursor{Version: 2, Filter: hash(string(canonical)), AnchorTime: anchorTime, AnchorID: anchorID, BeforeTime: last.CreatedAt, BeforeID: last.ID, AnchorOrder: anchorOrder, BeforeOrder: last.ManagementOrder})
		raw := base64.RawURLEncoding.EncodeToString(data)
		page.NextCursor = &raw
	}
	return page, nil
}

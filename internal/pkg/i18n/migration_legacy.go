// Package i18n translates configured response fields without changing business data.
package i18n

import "time"

type legacyV4Rule struct {
	ID             uint64 `json:"id" gorm:"primaryKey"`
	RuleKey        string `json:"ruleKey" gorm:"size:64;index"`
	ReleaseID      uint64 `json:"releaseId" gorm:"uniqueIndex:rule_location"`
	ServiceCode    string `json:"serviceCode" gorm:"size:64;uniqueIndex:rule_location"`
	HTTPMethod     string `json:"httpMethod" gorm:"size:10;uniqueIndex:rule_location"`
	RoutePattern   string `json:"routePattern" gorm:"size:255;uniqueIndex:rule_location"`
	FieldPath      string `json:"fieldPath" gorm:"size:255;uniqueIndex:rule_location"`
	ResourceCode   string `json:"resourceCode" gorm:"size:128"`
	FieldCode      string `json:"fieldCode" gorm:"size:128"`
	SourceLangMode string `json:"sourceLangMode" gorm:"size:16;default:INHERIT"`
	SourceLang     string `json:"sourceLang" gorm:"size:16;default:''"`
	Enabled        bool   `json:"enabled"`
}

func (legacyV4Rule) TableName() string { return "sys_i18n_rule" }

type legacyV4Release struct {
	ID              uint64    `json:"id" gorm:"primaryKey"`
	Status          string    `json:"status" gorm:"size:16;index"`
	BaseVersion     uint64    `json:"baseVersion"`
	CreatedAt       time.Time `json:"createdAt"`
	CatalogVersion  string    `json:"catalogVersion" gorm:"size:64"`
	ServiceVersions string    `json:"-" gorm:"type:text"`
}

func (legacyV4Release) TableName() string { return "sys_i18n_rule_release" }

type legacyV4Translation struct {
	ID              uint64     `json:"id" gorm:"primaryKey"`
	ResourceCode    string     `json:"resourceCode" gorm:"size:128;uniqueIndex:translation_identity"`
	FieldCode       string     `json:"fieldCode" gorm:"size:128;uniqueIndex:translation_identity"`
	SourceLang      string     `json:"sourceLang" gorm:"size:16;default:'';uniqueIndex:translation_identity"`
	SourceText      string     `json:"sourceText" gorm:"type:text"`
	SourceHash      string     `json:"sourceHash" gorm:"size:64;uniqueIndex:translation_identity;index"`
	TargetLang      string     `json:"targetLang" gorm:"size:16;uniqueIndex:translation_identity"`
	TargetText      string     `json:"targetText" gorm:"type:text"`
	TranslateSource string     `json:"translateSource" gorm:"size:16"`
	Locked          bool       `json:"locked"`
	Status          string     `json:"status" gorm:"size:16;index"`
	Version         uint64     `json:"version"`
	Attempts        int        `json:"attempts"`
	LeaseUntil      time.Time  `json:"leaseUntil"`
	NextAttemptAt   time.Time  `json:"nextAttemptAt"`
	LastError       string     `json:"lastError" gorm:"type:text"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	LastUsedAt      *time.Time `json:"lastUsedAt"`
}

func (legacyV4Translation) TableName() string { return "sys_i18n_translation" }

// Freeze the first shared-translation schema so backups retain their original
// generation even when runtime translation fields change in later migrations.
type legacyV5Translation struct {
	ID              uint64     `json:"id" gorm:"primaryKey"`
	ResourceCode    string     `json:"resourceCode" gorm:"size:128"`
	FieldCode       string     `json:"fieldCode" gorm:"size:128"`
	SourceLang      string     `json:"sourceLang" gorm:"size:16;default:'';uniqueIndex:translation_identity"`
	SourceText      string     `json:"sourceText" gorm:"type:text"`
	SourceHash      string     `json:"sourceHash" gorm:"size:64;uniqueIndex:translation_identity;index"`
	TargetLang      string     `json:"targetLang" gorm:"size:16;uniqueIndex:translation_identity"`
	TargetText      string     `json:"targetText" gorm:"type:text"`
	TranslateSource string     `json:"translateSource" gorm:"size:16"`
	Locked          bool       `json:"locked"`
	Status          string     `json:"status" gorm:"size:16;index"`
	Version         uint64     `json:"version"`
	Attempts        int        `json:"attempts"`
	LeaseUntil      time.Time  `json:"leaseUntil"`
	NextAttemptAt   time.Time  `json:"nextAttemptAt"`
	LastError       string     `json:"lastError" gorm:"type:text"`
	CreatedAt       time.Time  `json:"createdAt"`
	UpdatedAt       time.Time  `json:"updatedAt"`
	LastUsedAt      *time.Time `json:"lastUsedAt"`
}

func (legacyV5Translation) TableName() string { return "sys_i18n_translation" }

type legacyV5Release struct {
	ID                uint64    `json:"id" gorm:"primaryKey"`
	Status            string    `json:"status" gorm:"size:16;index"`
	BaseVersion       uint64    `json:"baseVersion"`
	CreatedAt         time.Time `json:"createdAt"`
	CatalogVersion    string    `json:"catalogVersion" gorm:"size:64"`
	ServiceVersions   string    `json:"-" gorm:"type:text"`
	DefaultSourceLang string    `json:"defaultSourceLang"`
}

func (legacyV5Release) TableName() string { return "sys_i18n_rule_release" }

type legacyV5TranslationLocation struct {
	ID            uint64 `json:"-" gorm:"primaryKey"`
	TranslationID uint64 `json:"-" gorm:"uniqueIndex:translation_location;index"`
	LocationKey   string `json:"-" gorm:"size:64;uniqueIndex:translation_location"`
	ServiceCode   string `json:"serviceCode" gorm:"size:64;index"`
	ServiceName   string `json:"serviceName"`
	RouteID       string `json:"routeId"`
	FieldID       string `json:"fieldId"`
	HTTPMethod    string `json:"httpMethod"`
	RoutePattern  string `json:"routePattern"`
	Title         string `json:"title"`
	FieldPath     string `json:"fieldPath"`
	FieldName     string `json:"fieldName"`
	SceneCode     string `json:"sceneCode,omitempty"`
	ResourceCode  string `json:"resourceCode" gorm:"size:128;index"`
	FieldCode     string `json:"fieldCode" gorm:"size:128;index"`
}

func (legacyV5TranslationLocation) TableName() string { return "sys_i18n_translation_location" }

// Package i18n translates configured response fields without changing business data.
package i18n

import "time"

type Rule struct {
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

func (Rule) TableName() string { return "sys_i18n_rule" }

type Release struct {
	ID                uint64    `json:"id" gorm:"primaryKey"`
	Status            string    `json:"status" gorm:"size:16;index"`
	BaseVersion       uint64    `json:"baseVersion"`
	CreatedAt         time.Time `json:"createdAt"`
	CatalogVersion    string    `json:"catalogVersion" gorm:"size:64"`
	ServiceVersions   string    `json:"-" gorm:"type:text"`
	DefaultSourceLang string    `json:"defaultSourceLang"`
}

func (Release) TableName() string { return "sys_i18n_rule_release" }

type Translation struct {
	UsageServiceMask uint64     `json:"-" gorm:"not null;default:0"`
	SceneCode        string     `json:"-" gorm:"-"`
	ID               uint64     `json:"id" gorm:"primaryKey"`
	ResourceCode     string     `json:"resourceCode" gorm:"size:128"`
	FieldCode        string     `json:"fieldCode" gorm:"size:128"`
	SourceLang       string     `json:"sourceLang" gorm:"size:16;default:'';uniqueIndex:translation_identity"`
	SourceText       string     `json:"sourceText" gorm:"type:text"`
	SourceHash       string     `json:"sourceHash" gorm:"size:64;uniqueIndex:translation_identity;index"`
	TargetLang       string     `json:"targetLang" gorm:"size:16;uniqueIndex:translation_identity"`
	TargetText       string     `json:"targetText" gorm:"type:text"`
	TranslateSource  string     `json:"translateSource" gorm:"size:16"`
	Locked           bool       `json:"locked"`
	Status           string     `json:"status" gorm:"size:16;index"`
	Version          uint64     `json:"version"`
	Attempts         int        `json:"attempts"`
	LeaseUntil       time.Time  `json:"leaseUntil"`
	NextAttemptAt    time.Time  `json:"nextAttemptAt"`
	LastError        string     `json:"lastError" gorm:"type:text"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	LastUsedAt       *time.Time `json:"lastUsedAt"`
}

func (Translation) TableName() string { return "sys_i18n_translation" }

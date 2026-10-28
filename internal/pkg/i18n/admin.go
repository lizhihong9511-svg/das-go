package i18n

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (e *Engine) SaveDraft(rules []Rule, base uint64) (Release, error) {
	seen := make(map[string]bool)
	for i := range rules {
		r := &rules[i]
		r.ID = 0
		r.HTTPMethod = strings.ToUpper(r.HTTPMethod)
		if err := validatePath(r.FieldPath); err != nil {
			return Release{}, err
		}
		if !strings.HasPrefix(r.RoutePattern, "/") || len(r.RoutePattern) > 255 || (r.HTTPMethod != "GET" && r.HTTPMethod != "POST") {
			return Release{}, fmt.Errorf("invalid read-only route")
		}
		if r.ServiceCode != "das-config-server" && r.ServiceCode != "das-graph-server" && r.ServiceCode != "das-dispatch-server" && r.ServiceCode != "das-fault-server" {
			return Release{}, fmt.Errorf("unknown service")
		}
		if !categoryCode.MatchString(r.ResourceCode) || !categoryCode.MatchString(r.FieldCode) {
			return Release{}, fmt.Errorf("invalid translation classification")
		}
		key := location(*r)
		if seen[key] {
			return Release{}, fmt.Errorf("duplicate field rule")
		}
		seen[key] = true
		// Location provides a stable logical key across publication snapshots.
		r.RuleKey = hash(key)
	}
	release := Release{Status: "DRAFT", BaseVersion: base}
	err := e.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&release).Error; err != nil {
			return err
		}
		for i := range rules {
			rules[i].ReleaseID = release.ID
		}
		if len(rules) > 0 {
			return tx.CreateInBatches(rules, 20).Error
		}
		return nil
	})
	return release, err
}

func (e *Engine) Publish(id uint64) (Release, error) {
	var release Release
	err := e.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&release, id).Error; err != nil {
			return err
		}
		if release.Status != "DRAFT" {
			return fmt.Errorf("release is not a draft")
		}
		current, err := latest(tx)
		if err != nil {
			return err
		}
		if current.ID != release.BaseVersion {
			return fmt.Errorf("published version changed; reload and save a new draft")
		}
		if err = tx.Model(&Release{}).Where("status = ?", "PUBLISHED").Update("status", "ARCHIVED").Error; err != nil {
			return err
		}
		release.Status = "PUBLISHED"
		return tx.Model(&Release{}).Where("id = ? AND status = ?", id, "DRAFT").Update("status", "PUBLISHED").Error
	})
	if err == nil {
		err = e.Reload()
	}
	return release, err
}

func (e *Engine) UpdateTranslation(id, version uint64, action, text string) (Translation, error) {
	var t Translation
	if err := e.db.First(&t, id).Error; err != nil {
		return t, err
	}
	values := map[string]any{"version": gorm.Expr("version + 1"), "lease_until": time.Time{}, "updated_at": time.Now()}
	switch action {
	case "manual":
		if strings.TrimSpace(text) == "" || len(text) > 16384 {
			return t, fmt.Errorf("manual translation must be nonempty and at most 16KB")
		}
		values["target_text"] = text
		values["translate_source"] = "MANUAL"
		values["locked"] = true
		values["status"] = "READY"
		values["last_error"] = ""
	case "regenerate":
		values["translate_source"] = "AUTO"
		values["locked"] = false
		values["status"] = "PENDING"
		values["attempts"] = 0
		values["next_attempt_at"] = time.Time{}
		values["last_error"] = ""
	case "disable":
		values["status"] = "DISABLED"
	default:
		return t, fmt.Errorf("unknown action")
	}
	result := e.db.Model(&Translation{}).Where("id = ? AND version = ?", id, version).Updates(values)
	if result.Error != nil {
		return t, result.Error
	}
	if result.RowsAffected != 1 {
		return t, fmt.Errorf("translation version changed")
	}
	e.invalidate(t)
	err := e.db.First(&t, id).Error
	return t, err
}

func adminResult(c *gin.Context, data any, err error) {
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, data)
}
func parseID(c *gin.Context) uint64 { id, _ := strconv.ParseUint(c.Param("id"), 10, 64); return id }

func (e *Engine) installAdmin(router *gin.Engine) {
	g := router.Group("/config/i18n")
	g.GET("/rules", func(c *gin.Context) {
		var rules []Rule
		version := e.current.Load().Version
		if raw := c.Query("releaseId"); raw != "" {
			version, _ = strconv.ParseUint(raw, 10, 64)
		}
		err := e.db.Where("release_id = ?", version).Order("id").Find(&rules).Error
		adminResult(c, gin.H{"version": version, "rules": rules}, err)
	})
	g.GET("/releases", func(c *gin.Context) {
		var rows []Release
		err := e.db.Order("id DESC").Limit(100).Find(&rows).Error
		adminResult(c, rows, err)
	})
	g.PUT("/rules/draft", func(c *gin.Context) {
		var req struct {
			BaseVersion uint64 `json:"baseVersion"`
			Rules       []Rule `json:"rules"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		if len(req.Rules) > 1000 {
			c.JSON(400, gin.H{"error": "at most 1000 rules"})
			return
		}
		release, err := e.SaveDraft(req.Rules, req.BaseVersion)
		adminResult(c, release, err)
	})
	g.POST("/rules/publish", func(c *gin.Context) {
		var req struct {
			ReleaseID uint64 `json:"releaseId"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		release, err := e.Publish(req.ReleaseID)
		adminResult(c, release, err)
	})
	g.POST("/rules/rollback", func(c *gin.Context) {
		var req struct {
			ReleaseID   uint64 `json:"releaseId"`
			BaseVersion uint64 `json:"baseVersion"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		var previous Release
		if err := e.db.First(&previous, req.ReleaseID).Error; err != nil {
			adminResult(c, nil, err)
			return
		}
		if previous.Status == "DRAFT" {
			adminResult(c, nil, fmt.Errorf("cannot rollback to a draft"))
			return
		}
		var rules []Rule
		if err := e.db.Where("release_id = ?", req.ReleaseID).Find(&rules).Error; err != nil {
			adminResult(c, nil, err)
			return
		}
		draft, err := e.SaveDraft(rules, req.BaseVersion)
		if err == nil {
			draft, err = e.Publish(draft.ID)
		}
		adminResult(c, draft, err)
	})
	g.GET("/translations", func(c *gin.Context) {
		q := e.db.Model(&Translation{})
		for _, filter := range []struct{ Param, Column string }{{"resourceCode", "resource_code"}, {"fieldCode", "field_code"}, {"targetLang", "target_lang"}, {"status", "status"}, {"source", "translate_source"}} {
			if value := c.Query(filter.Param); value != "" {
				q = q.Where(filter.Column+" = ?", value)
			}
		}
		if keyword := c.Query("keyword"); keyword != "" {
			q = q.Where("source_text LIKE ? OR target_text LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
		}
		page, _ := strconv.Atoi(c.Query("page"))
		if page < 1 {
			page = 1
		}
		size, _ := strconv.Atoi(c.Query("pageSize"))
		if size < 1 {
			size = 100
		}
		if size > 500 {
			size = 500
		}
		var total int64
		err := q.Count(&total).Error
		var rows []Translation
		if err == nil {
			err = q.Order("id").Offset((page - 1) * size).Limit(size).Find(&rows).Error
		}
		adminResult(c, gin.H{"rows": rows, "total": total}, err)
	})
	g.PATCH("/translations/:id", func(c *gin.Context) {
		var req struct {
			Version    uint64 `json:"version"`
			Action     string `json:"action"`
			TargetText string `json:"targetText"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		t, err := e.UpdateTranslation(parseID(c), req.Version, req.Action, req.TargetText)
		adminResult(c, t, err)
	})

}

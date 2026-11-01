package i18n

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpath"
	"git.utapp.cn/das-go/internal/pkg/locale"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"github.com/gin-gonic/gin"
)

const (
	SharedV3Prefix                = "/internal/i18n/v3"
	baseCatalogVersionHeader      = "X-DAS-I18n-Base-Catalog-Version"
	effectiveCatalogVersionHeader = "X-DAS-I18n-Service-Catalog-Version"
	sharedMaxRules                = 10000
)

// EffectiveCatalogResolver keeps the consumer's compiled automatic contract
// separate from the centrally maintained catalog and enabled field selection.
type EffectiveCatalogResolver interface {
	RulesForEffectiveCatalog(context.Context, string, string, string) (EffectiveRulesFetchResult, error)
}

type EffectiveRulesFetchResult struct {
	RulesFetchResult
	BaseCatalogVersion string
}

type SharedRulesV3 struct {
	ServiceCode           string       `json:"serviceCode"`
	BaseCatalogVersion    string       `json:"baseCatalogVersion"`
	ServiceCatalogVersion string       `json:"serviceCatalogVersion"`
	ServiceRuleVersion    string       `json:"serviceRuleVersion"`
	Rules                 []SharedRule `json:"rules"`
}

func automaticSnapshotCatalog(source *snapshot, fallback *Catalog) *Catalog {
	if source != nil {
		if source.AutomaticCatalog != nil {
			return source.AutomaticCatalog
		}
		if source.Catalog != nil {
			return source.Catalog
		}
	}
	return fallback
}

func (r *LocalResolver) RulesForEffectiveCatalog(ctx context.Context, service, baseVersion, validator string) (EffectiveRulesFetchResult, error) {
	entry, err := r.ruleSnapshot(ctx, service)
	if err != nil {
		return EffectiveRulesFetchResult{}, err
	}
	if baseVersion == "" || baseVersion != entry.v3.BaseCatalogVersion {
		return EffectiveRulesFetchResult{}, sharedError(409, "CATALOG_CHANGED")
	}
	if len(entry.v3.Rules) > sharedMaxRules || len(entry.v3Body) > sharedMaxBody {
		return EffectiveRulesFetchResult{}, sharedError(503, "RULES_TOO_LARGE")
	}
	result := EffectiveRulesFetchResult{BaseCatalogVersion: baseVersion, RulesFetchResult: RulesFetchResult{ETag: entry.v3ETag, ServiceCatalogVersion: entry.v3.ServiceCatalogVersion}}
	if ifNoneMatchRules(validator, entry.v3ETag) {
		result.NotModified = true
	} else {
		result.Rules = entry.normalizedV2Rules()
	}
	return result, nil
}

func (s *SharedServer) bindEffectiveRules(router *gin.Engine) {
	group := router.Group(SharedV3Prefix)
	group.Use(func(c *gin.Context) {
		if !s.networkAllowed(c.Request.RemoteAddr) {
			writeSharedError(c, sharedError(403, "NETWORK_NOT_ALLOWED"))
			return
		}
		c.Next()
	})
	group.Use(dasmiddleware.RequestIDMiddleware())
	group.GET("/rules", func(c *gin.Context) {
		service := c.Query("serviceCode")
		if !s.allowService(c, service) {
			return
		}
		entry, err := s.resolver.ruleSnapshot(c.Request.Context(), service)
		if err != nil {
			writeSharedError(c, err)
			return
		}
		baseVersion := c.Query("baseCatalogVersion")
		if baseVersion == "" || baseVersion != entry.v3.BaseCatalogVersion {
			writeSharedError(c, sharedError(409, "CATALOG_CHANGED"))
			return
		}
		if len(entry.v3.Rules) > sharedMaxRules || len(entry.v3Body) > sharedMaxBody {
			writeSharedError(c, sharedError(503, "RULES_TOO_LARGE"))
			return
		}
		c.Header("ETag", entry.v3ETag)
		c.Header("Cache-Control", "private, no-cache")
		c.Header(baseCatalogVersionHeader, entry.v3.BaseCatalogVersion)
		c.Header(effectiveCatalogVersionHeader, entry.v3.ServiceCatalogVersion)
		if ifNoneMatchRules(strings.Join(c.Request.Header.Values("If-None-Match"), ","), entry.v3ETag) {
			c.Status(http.StatusNotModified)
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", entry.v3Body)
	})
}

func validCatalogFingerprint(value string) bool {
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32 && value == strings.ToLower(value)
}

func validateEffectiveRulePaths(ctx context.Context, rules []SharedRule) error {
	paths := make(map[string][]fieldpath.Path)
	for _, rule := range rules {
		if err := ctx.Err(); err != nil {
			return err
		}
		path, err := fieldpath.Parse(rule.FieldPath)
		if err != nil {
			return sharedError(502, "INVALID_RESPONSE")
		}
		key := rule.HTTPMethod + "\x00" + rule.RoutePattern
		for _, other := range paths[key] {
			// Bound pairwise validation by the same refresh deadline as HTTP.
			if err := ctx.Err(); err != nil {
				return err
			}
			if fieldpath.Overlap(path, other) {
				return sharedError(502, "INVALID_RESPONSE")
			}
		}
		paths[key] = append(paths[key], path)
	}
	return nil
}

func (r *HTTPResolver) RulesForEffectiveCatalog(ctx context.Context, service, baseVersion, validator string) (EffectiveRulesFetchResult, error) {
	if service != r.service {
		return EffectiveRulesFetchResult{}, sharedError(403, "SERVICE_NOT_ALLOWED")
	}
	if !validCatalogFingerprint(baseVersion) {
		return EffectiveRulesFetchResult{}, sharedError(400, "INVALID_REQUEST")
	}
	query := url.Values{"serviceCode": {service}, "baseCatalogVersion": {baseVersion}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.baseURL+SharedV3Prefix+"/rules?"+query.Encode(), nil)
	if err != nil {
		return EffectiveRulesFetchResult{}, sharedError(503, "TRANSPORT_UNAVAILABLE")
	}
	req.Header.Set("Content-Type", "application/json")
	if validator != "" {
		req.Header.Set("If-None-Match", validator)
	}
	locale.PrepareInternalRequest(req)
	if id := dasmiddleware.GetRequestID(ctx); id != "" {
		req.Header.Set(dasmiddleware.HeaderRequestID, id)
	}
	response, err := r.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return EffectiveRulesFetchResult{}, ctx.Err()
		}
		return EffectiveRulesFetchResult{}, sharedError(503, "TRANSPORT_UNAVAILABLE")
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, sharedMaxBody+1))
	if err != nil || len(body) > sharedMaxBody {
		return EffectiveRulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
	}
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusNotModified {
		if response.StatusCode >= 200 && response.StatusCode < 400 {
			return EffectiveRulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
		}
		protocol := &SharedError{Status: response.StatusCode, Code: "REMOTE_FAILURE"}
		var wire SharedError
		if json.Unmarshal(body, &wire) == nil && wire.Code != "" && len(wire.Code) <= 64 && categoryCode.MatchString(wire.Code) {
			protocol.Code = wire.Code
		}
		return EffectiveRulesFetchResult{}, protocol
	}
	tags := response.Header.Values("ETag")
	baseHeaders := response.Header.Values(baseCatalogVersionHeader)
	effectiveHeaders := response.Header.Values(effectiveCatalogVersionHeader)
	if len(tags) != 1 || !validRuleETag(tags[0]) || len(baseHeaders) != 1 || baseHeaders[0] != baseVersion || len(effectiveHeaders) != 1 || !validCatalogFingerprint(effectiveHeaders[0]) {
		return EffectiveRulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
	}
	result := EffectiveRulesFetchResult{BaseCatalogVersion: baseVersion, RulesFetchResult: RulesFetchResult{ETag: tags[0], ServiceCatalogVersion: effectiveHeaders[0]}}
	if response.StatusCode == http.StatusNotModified {
		if len(body) != 0 || validator == "" || !sameRuleETag(validator, tags[0]) {
			return EffectiveRulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
		}
		result.NotModified = true
		return result, nil
	}
	var wire SharedRulesV3
	if json.Unmarshal(body, &wire) != nil || wire.ServiceCode != service || wire.BaseCatalogVersion != baseVersion || wire.ServiceCatalogVersion != result.ServiceCatalogVersion || wire.Rules == nil || len(wire.Rules) > sharedMaxRules {
		return EffectiveRulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
	}
	if _, err := parseRuleVersion(wire.ServiceRuleVersion); err != nil {
		return EffectiveRulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
	}
	result.Rules = SharedRules{ServiceCode: service, CatalogVersion: wire.ServiceCatalogVersion, RuleVersion: wire.ServiceRuleVersion, Rules: wire.Rules}
	return result, nil
}

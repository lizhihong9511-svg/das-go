package i18n

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"git.utapp.cn/das-go/internal/pkg/locale"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
)

func parseRulesRefreshInterval(value string) (time.Duration, error) {
	interval, err := time.ParseDuration(value)
	if err != nil || interval < time.Second {
		return 0, fmt.Errorf("国际化规则刷新周期配置无效：i18n.remote.rules-refresh-interval 必须是至少 1s 的时长")
	}
	return interval, nil
}

// RulesConditional is separate from the shared POST path: a rule cache's 304
// must never relax translation usage's existing 204 acknowledgment checks.
func (r *HTTPResolver) RulesConditional(ctx context.Context, service, ifNoneMatch string) (RulesFetchResult, error) {
	if !r.legacyV1 {
		return r.RulesForCatalog(ctx, service, r.serviceCatalogVersion, ifNoneMatch)
	}
	return r.fetchRules(ctx, service, "", ifNoneMatch)
}

func (r *HTTPResolver) RulesForCatalog(ctx context.Context, service, catalogVersion, ifNoneMatch string) (RulesFetchResult, error) {
	if r.legacyV1 {
		return r.fetchRules(ctx, service, "", ifNoneMatch)
	}
	if catalogVersion == "" {
		return RulesFetchResult{}, sharedError(400, "INVALID_REQUEST")
	}
	return r.fetchRules(ctx, service, catalogVersion, ifNoneMatch)
}

func (r *HTTPResolver) fetchRules(ctx context.Context, service, catalogVersion, ifNoneMatch string) (RulesFetchResult, error) {
	if service != r.service {
		return RulesFetchResult{}, sharedError(403, "SERVICE_NOT_ALLOWED")
	}
	prefix := SharedPrefix
	query := "serviceCode=" + url.QueryEscape(service)
	if catalogVersion != "" {
		prefix = SharedV2Prefix
		query += "&serviceCatalogVersion=" + url.QueryEscape(catalogVersion)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.baseURL+prefix+"/rules?"+query, nil)
	if err != nil {
		return RulesFetchResult{}, sharedError(503, "TRANSPORT_UNAVAILABLE")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(SharedTokenHeader, r.token)
	if ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}
	locale.PrepareInternalRequest(req)
	if id := dasmiddleware.GetRequestID(ctx); id != "" {
		req.Header.Set(dasmiddleware.HeaderRequestID, id)
	}
	response, err := r.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return RulesFetchResult{}, ctx.Err()
		}
		return RulesFetchResult{}, sharedError(503, "TRANSPORT_UNAVAILABLE")
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, sharedMaxBody+1))
	if err != nil || len(body) > sharedMaxBody {
		return RulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
	}
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusNotModified {
		protocol := &SharedError{Status: response.StatusCode, Code: "REMOTE_FAILURE"}
		if response.StatusCode >= 200 && response.StatusCode < 400 {
			return RulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
		}
		var wire SharedError
		if json.Unmarshal(body, &wire) == nil && wire.Code != "" && len(wire.Code) <= 64 && categoryCode.MatchString(wire.Code) {
			protocol.Code = wire.Code
		}
		return RulesFetchResult{}, protocol
	}
	tags := response.Header.Values("ETag")
	result := RulesFetchResult{ServiceCatalogVersion: catalogVersion}
	if len(tags) > 1 || (len(tags) == 1 && !validRuleETag(tags[0])) {
		return result, sharedError(502, "INVALID_RESPONSE")
	}
	if len(tags) == 1 {
		result.ETag = tags[0]
	}
	if response.StatusCode == http.StatusNotModified {
		if len(body) != 0 || ifNoneMatch == "" || !sameRuleETag(ifNoneMatch, result.ETag) {
			return RulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
		}
		result.NotModified = true
		return result, nil
	}
	if catalogVersion != "" {
		var wire SharedRulesV2
		if json.Unmarshal(body, &wire) != nil || wire.ServiceCatalogVersion != catalogVersion {
			return RulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
		}
		result.Rules = SharedRules{ServiceCode: wire.ServiceCode, CatalogVersion: wire.ServiceCatalogVersion, RuleVersion: wire.ServiceRuleVersion, Rules: wire.Rules}
	} else if json.Unmarshal(body, &result.Rules) != nil {
		return RulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
	}
	if result.Rules.ServiceCode != service || result.Rules.CatalogVersion == "" || result.Rules.Rules == nil {
		return RulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
	}
	if _, err := parseRuleVersion(result.Rules.RuleVersion); err != nil {
		return RulesFetchResult{}, sharedError(502, "INVALID_RESPONSE")
	}
	return result, nil
}

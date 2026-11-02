package i18n

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
)

// A resolver retains one generation only. Requests already using the previous
// immutable generation can finish without mixing its version and field index.
type sharedRulesGeneration struct {
	source   *snapshot
	services map[string]*serviceRulesSnapshot
}

type serviceRulesSnapshot struct {
	catalog *Catalog
	rules   SharedRules
	allowed map[string]SharedRule
	body    []byte
	etag    string
	v2      SharedRulesV2
	v2Body  []byte
	v2ETag  string
	v3      SharedRulesV3
	v3Body  []byte
	v3ETag  string
}

func (r *LocalResolver) catalogForSnapshot(source *snapshot) *Catalog {
	if source.Catalog != nil {
		return source.Catalog
	}
	return r.catalog
}

func (s *serviceRulesSnapshot) normalizedV2Rules() SharedRules {
	return SharedRules{ServiceCode: s.v2.ServiceCode, CatalogVersion: s.v2.ServiceCatalogVersion, RuleVersion: s.v2.ServiceRuleVersion, Rules: append([]SharedRule{}, s.v2.Rules...)}
}

func (s *serviceRulesSnapshot) copyRules() SharedRules {
	copied := s.rules
	copied.Rules = make([]SharedRule, len(s.rules.Rules))
	copy(copied.Rules, s.rules.Rules)
	return copied
}

func (r *LocalResolver) ruleSnapshot(ctx context.Context, service string) (*serviceRulesSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	source := r.engine.current.Load()
	generation := r.rulesCache.Load()
	if generation == nil || generation.source != source {
		r.rulesMu.Lock()
		// Read the current source again after waiting: a late request must not
		// replace a newer cached generation with an older captured snapshot.
		source = r.engine.current.Load()
		generation = r.rulesCache.Load()
		if generation == nil || generation.source != source {
			generation = buildSharedRulesGeneration(source, r.catalog)
			r.rulesCache.Store(generation)
		}
		r.rulesMu.Unlock()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	entry, exists := generation.services[service]
	if !exists {
		return nil, sharedError(403, "SERVICE_NOT_ALLOWED")
	}
	return entry, nil
}

func buildSharedRulesGeneration(source *snapshot, catalog *Catalog) *sharedRulesGeneration {
	if source.Catalog != nil {
		catalog = source.Catalog
	}
	generation := &sharedRulesGeneration{source: source, services: make(map[string]*serviceRulesSnapshot)}
	for service := range source.ServiceVersions {
		if catalogServiceKnown(service) {
			generation.services[service] = &serviceRulesSnapshot{
				rules:   SharedRules{ServiceCode: service, CatalogVersion: catalog.Version, RuleVersion: strconv.FormatUint(source.Version, 10), Rules: []SharedRule{}},
				allowed: make(map[string]SharedRule),
			}
		}
	}
	for _, route := range catalog.Routes {
		entry := generation.services[route.ServiceCode]
		if entry == nil {
			entry = &serviceRulesSnapshot{
				rules:   SharedRules{ServiceCode: route.ServiceCode, CatalogVersion: catalog.Version, RuleVersion: strconv.FormatUint(source.Version, 10), Rules: []SharedRule{}},
				allowed: make(map[string]SharedRule),
			}
			generation.services[route.ServiceCode] = entry
		}
		for _, field := range route.Fields {
			if !sharedFieldAllowed(route, field) {
				continue
			}
			for _, rule := range source.Routes[routeKey(route.ServiceCode, route.HTTPMethod, route.RoutePattern)] {
				if rule.Enabled && rule.FieldPath == field.FieldPath && rule.ResourceCode == field.ResourceCode && rule.FieldCode == field.FieldCode && (rule.SourceLangMode == "INHERIT" || rule.SourceLangMode == "FIXED") && rule.SourceLang == field.SourceLang {
					shared := SharedRule{RouteID: route.ID, FieldID: field.ID, HTTPMethod: route.HTTPMethod, RoutePattern: route.RoutePattern, FieldPath: field.FieldPath, ResourceCode: field.ResourceCode, FieldCode: field.FieldCode, SourceLang: effectiveSourceLanguage(source.DefaultSourceLang, field.SourceLang)}
					entry.rules.Rules = append(entry.rules.Rules, shared)
					entry.allowed[shared.RouteID+"\x00"+shared.FieldID] = shared
					break
				}
			}
		}
	}
	for _, entry := range generation.services {
		sort.Slice(entry.rules.Rules, func(i, j int) bool {
			left, right := entry.rules.Rules[i], entry.rules.Rules[j]
			if left.RouteID == right.RouteID {
				return left.FieldID < right.FieldID
			}
			return left.RouteID < right.RouteID
		})
		// This concrete wire type contains only strings and slices; marshaling
		// cannot fail. The handler sends these exact bytes for this strong ETag.
		entry.body, _ = json.Marshal(entry.rules)
		digest := sha256.Sum256(entry.body)
		entry.etag = `"i18n-rules-` + hex.EncodeToString(digest[:]) + `"`
		version := source.Version
		if source.ServiceVersions != nil {
			version = source.ServiceVersions[entry.rules.ServiceCode]
		}
		entry.catalog = catalog
		entry.v2 = SharedRulesV2{ServiceCode: entry.rules.ServiceCode, ServiceCatalogVersion: ServiceCatalogVersion(catalog, entry.rules.ServiceCode), ServiceRuleVersion: strconv.FormatUint(version, 10), Rules: entry.rules.Rules}
		entry.v2Body, _ = json.Marshal(entry.v2)
		v2Digest := sha256.Sum256(entry.v2Body)
		entry.v2ETag = `"i18n-service-rules-` + hex.EncodeToString(v2Digest[:]) + `"`
		entry.v3 = SharedRulesV3{ServiceCode: entry.v2.ServiceCode, BaseCatalogVersion: ServiceCatalogVersion(automaticSnapshotCatalog(source, catalog), entry.v2.ServiceCode), ServiceCatalogVersion: entry.v2.ServiceCatalogVersion, ServiceRuleVersion: entry.v2.ServiceRuleVersion, Rules: entry.v2.Rules}
		entry.v3Body, _ = json.Marshal(entry.v3)
		v3Digest := sha256.Sum256(entry.v3Body)
		entry.v3ETag = `"i18n-effective-rules-` + hex.EncodeToString(v3Digest[:]) + `"`
	}
	return generation
}

func (r *LocalResolver) RulesForCatalog(ctx context.Context, service, catalogVersion, validator string) (RulesFetchResult, error) {
	entry, err := r.ruleSnapshot(ctx, service)
	if err != nil {
		return RulesFetchResult{}, err
	}
	if catalogVersion == "" || catalogVersion != entry.v2.ServiceCatalogVersion {
		return RulesFetchResult{}, sharedError(409, "CATALOG_CHANGED")
	}
	result := RulesFetchResult{ETag: entry.v2ETag, ServiceCatalogVersion: catalogVersion}
	if ifNoneMatchRules(validator, entry.v2ETag) {
		result.NotModified = true
	} else {
		result.Rules = entry.normalizedV2Rules()
	}
	return result, nil
}

func (r *LocalResolver) RulesConditional(ctx context.Context, service, validator string) (RulesFetchResult, error) {
	entry, err := r.ruleSnapshot(ctx, service)
	if err != nil {
		return RulesFetchResult{}, err
	}
	result := RulesFetchResult{ETag: entry.etag}
	if ifNoneMatchRules(validator, entry.etag) {
		result.NotModified = true
	} else {
		result.Rules = entry.copyRules()
	}
	return result, nil
}

// Entity tags contain opaque bytes, not quoted-string escapes. A weak tag and
// a strong tag with the same opaque value match for If-None-Match.
func consumeRuleETag(value string) (opaque, rest string, valid bool) {
	if strings.HasPrefix(value, "W/") {
		value = value[2:]
	}
	if len(value) == 0 || value[0] != '"' {
		return "", "", false
	}
	for i := 1; i < len(value); i++ {
		if value[i] == '"' {
			return value[1:i], value[i+1:], true
		}
		if value[i] < 0x21 || value[i] == 0x7f {
			return "", "", false
		}
	}
	return "", "", false
}

func validRuleETag(value string) bool {
	_, rest, valid := consumeRuleETag(strings.Trim(value, " \t"))
	return valid && strings.Trim(rest, " \t") == ""
}

func sameRuleETag(first, second string) bool {
	left, leftRest, leftOK := consumeRuleETag(strings.Trim(first, " \t"))
	right, rightRest, rightOK := consumeRuleETag(strings.Trim(second, " \t"))
	return leftOK && rightOK && strings.Trim(leftRest, " \t") == "" && strings.Trim(rightRest, " \t") == "" && left == right
}

func ifNoneMatchRules(value, etag string) bool {
	value = strings.Trim(value, " \t")
	if value == "*" {
		return true
	}
	opaque, _, valid := consumeRuleETag(etag)
	if !valid {
		return false
	}
	matched := false
	for value != "" {
		// RFC list recipients tolerate empty members, including multiple
		// header lines joined by the HTTP handler.
		if value[0] == ',' {
			value = strings.TrimLeft(value[1:], " \t")
			continue
		}
		candidate, rest, ok := consumeRuleETag(value)
		if !ok {
			return false
		}
		matched = matched || candidate == opaque
		value = strings.TrimLeft(rest, " \t")
		if value != "" && value[0] != ',' {
			return false
		}
	}
	return matched
}

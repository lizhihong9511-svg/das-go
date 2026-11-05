package i18n

import (
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpath"
)

// Two enabled declarations must not translate the same response leaf using
// different text identities. Keep both candidates visible; the user chooses one.
func validateRulePathConflicts(rules []Rule) error {
	paths := map[string][]fieldpath.Path{}
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		path, err := fieldpath.Parse(rule.FieldPath)
		if err != nil {
			return fmt.Errorf("%w: invalid selected path", ErrRuleInvalid)
		}
		key := routeKey(rule.ServiceCode, rule.HTTPMethod, rule.RoutePattern)
		for _, other := range paths[key] {
			if fieldpath.Overlap(path, other) {
				return fmt.Errorf("%w: overlapping selected paths %s and %s", ErrRuleInvalid, path.String(), other.String())
			}
		}
		paths[key] = append(paths[key], path)
	}
	return nil
}

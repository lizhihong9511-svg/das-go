// Package fieldpolicy owns technical-string exclusions shared by generated
// catalogs and rule admission. It does not choose ordinary display fields.
package fieldpolicy

import (
	"path"
	"strings"
)

// LeafName returns the JSON member name, not the catalog's human-readable label.
func LeafName(fieldPath string) string {
	name := fieldPath[strings.LastIndex(fieldPath, ".")+1:]
	return strings.TrimSuffix(name, "[*]")
}

// ModelAttributeName identifies the property keys used to match equipment
// model instances. The same DTO's top-level name and nested desc are labels.
// Match the exact parent path so legacy catalogs without source metadata are
// protected without banning ordinary fields named name.
func ModelAttributeName(fieldPath string) bool {
	parts := strings.Split(fieldPath, ".")
	if len(parts) < 2 || parts[len(parts)-1] != "name" {
		return false
	}
	switch parts[len(parts)-2] {
	case "objectModelDigital[*]", "objectModelAnalog[*]", "objectModelControl[*]",
		"objectModelSetting[*]", "objectModelAccumulate[*]", "objectModelCalculate[*]",
		"objectModelStatics[*]", "objectModelLedger[*]":
		return true
	}
	return false
}

// Technical rejects protocol payloads and machine identities even when legacy
// catalog metadata claims they are display text. Exact names preserve ordinary
// typeName, statusDesc, ipDescription and similar presentation labels.
func Technical(name, sourcePath string, routePattern ...string) bool {
	switch strings.ToLower(name) {
	case "ip", "localip", "remoteip", "ipaddress", "ipv4", "ipv6",
		"pluginpath", "parammodel", "comparam", "protocolparam", "objectcase":
		return true
	}
	// These model members are physical table names sent back as tableNames
	// during publication. Descriptions on the same models remain selectable.
	if strings.EqualFold(name, "name") {
		switch path.Base(strings.ReplaceAll(sourcePath, "\\", "/")) {
		case "t_acq_sys_table.gen.go", "t_sys_table.gen.go":
			return true
		}
		// Older stored catalogs can omit source locations. These endpoints
		// return the same physical table identity, irrespective of metadata.
		for _, route := range routePattern {
			switch route {
			case "/acq/sysTable/page", "/config/sys/sysTable/page":
				return true
			}
		}
	}
	return false
}

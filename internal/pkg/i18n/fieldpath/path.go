// Package fieldpath defines the JSON path contract shared by catalog generation
// and response translation. It deliberately does not depend on the runtime.
package fieldpath

import (
	"fmt"
	"regexp"
	"strings"
)

const MaxSegments = 16
const MaxBytes = 255

var part = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\[\*\])?$`)

func Validate(path string) error {
	parts := strings.Split(path, ".")
	if len(parts) > MaxSegments || len(path) > MaxBytes || (parts[0] != "data" && parts[0] != "data[*]") {
		return fmt.Errorf("fieldPath must start at data and have at most %d segments", MaxSegments)
	}
	for _, p := range parts {
		if !part.MatchString(p) {
			return fmt.Errorf("unsupported fieldPath: %s", path)
		}
	}
	if strings.HasSuffix(parts[len(parts)-1], "[*]") {
		return fmt.Errorf("fieldPath must end at a named string field: %s", path)
	}
	return nil
}

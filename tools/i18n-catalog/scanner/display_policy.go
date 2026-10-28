package scanner

import (
	"go/ast"
	"go/token"
	"strings"

	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpolicy"
)

// Match the imported common response package, not a coincidentally named
// application function. Direct gin JSON and pkg-base/core exits bypass i18n.
func commonResponseCall(src *source, call *ast.SelectorExpr) bool {
	alias, ok := call.X.(*ast.Ident)
	if !ok || src.imports[alias.Name] != module+"internal/pkg/response" {
		return false
	}
	switch call.Sel.Name {
	case "WriteYfkResponse", "WriteDasResponse", "WriteApiResult", "OkWithData", "WriteCoreResponse":
		return true
	}
	return false
}

// Naming guards cover protocol scalars, not arbitrary substrings: typeName,
// statusDesc and controlAreaName are ordinary configurable display strings.
func protectedDisplayField(name string) bool {
	if fieldpolicy.Technical(name, "") {
		return true
	}
	lower := strings.ToLower(name)
	for _, credential := range []string{"password", "passwd", "token", "secret", "credential"} {
		if strings.Contains(lower, credential) {
			return true
		}
	}
	switch lower {
	case "filename", "filepath", "url", "uri", "path", "json", "xml", "html", "svg", "sql", "script", "expression", "objectcase", "account", "operator", "ackuser", "authorization", "email", "phone", "telephone", "recordnumber", "command", "control", "algorithm", "value", "values", "id", "ids", "key", "keys":
		return true
	}
	for _, suffix := range []string{"Name", "Desc", "Description", "Label", "Title", "Text", "Remark", "Reason", "Message", "Content", "_name", "_desc", "_description", "_label", "_title", "_text", "_remark", "_reason", "_message", "_content"} {
		if strings.HasSuffix(name, suffix) {
			return false
		}
	}
	if strings.HasSuffix(name, "Id") || strings.HasSuffix(name, "ID") || strings.HasSuffix(name, "Ids") || strings.HasSuffix(name, "IDs") || strings.HasSuffix(lower, "_id") || strings.HasSuffix(lower, "_ids") {
		return true
	}
	for _, suffix := range []string{"mrid", "mrids", "uuid", "code", "codes", "status", "state", "flag", "enum", "type", "types", "value", "values", "quality", "unit", "category", "priority", "level", "phase", "direction", "source", "version", "timestamp", "stamp", "time", "date", "url", "uri", "path", "json"} {
		if lower == suffix || strings.HasSuffix(name, strings.ToUpper(suffix[:1])+suffix[1:]) || strings.HasSuffix(name, strings.ToUpper(suffix)) || strings.HasSuffix(lower, "_"+suffix) {
			return true
		}
	}
	return false
}

func protectedDisplaySourceField(name string, src *source) bool {
	sourcePath := ""
	if src != nil {
		sourcePath = src.rel
	}
	return fieldpolicy.Technical(name, sourcePath)
}

func protectedModelAttributePath(fieldPath string) bool {
	return fieldpolicy.ModelAttributeName(fieldPath)
}

// Named string enums with declared constants remain protocol values even if
// their JSON field happens to have a presentation-looking name.
func (s *scan) stringEnum(t typ) bool {
	key := s.namedKey(t)
	named, ok := s.types[key]
	if !ok || named.source == nil {
		return false
	}
	for _, file := range s.files {
		if file.pkg != named.source.pkg {
			continue
		}
		for _, decl := range file.file.Decls {
			group, ok := decl.(*ast.GenDecl)
			if !ok || group.Tok != token.CONST {
				continue
			}
			for _, spec := range group.Specs {
				value := spec.(*ast.ValueSpec)
				if value.Type != nil && s.namedKey(typ{file, value.Type}) == key {
					return true
				}
			}
		}
	}
	return false
}

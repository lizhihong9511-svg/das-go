package scanner

import (
	"go/ast"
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

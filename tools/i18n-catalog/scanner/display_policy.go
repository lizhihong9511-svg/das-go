package scanner

import (
	"go/ast"
	"go/token"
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

// A named type's underlying Go type does not establish its JSON shape when
// MarshalJSON is implemented. Aliases retain the original type's methods.
func (s *scan) hasCustomJSONMarshaler(t typ, seen map[string]bool) bool {
	return s.jsonMarshaler(t, seen) != nil
}

func (s *scan) jsonMarshaler(t typ, seen map[string]bool) *fn {
	key := s.namedKey(t)
	if key == "" || seen[key] {
		return nil
	}
	seen[key] = true
	if method := s.methods[key+".MarshalJSON"]; method != nil {
		return method
	}
	if named, ok := s.namedDefinition(t); ok && named.spec.Assign.IsValid() {
		return s.jsonMarshaler(typ{named.source, named.spec.Type}, seen)
	}
	return nil
}

// Prove only two simple custom serializers: encoding/json.Marshal of a known
// string value, or []byte containing a quoted string expression. The latter can
// fail JSON validation for unescaped input, but any successfully encoded value
// has string shape. Branches, arbitrary byte assembly and other custom output
// remain unknown; an underlying string type alone is never enough evidence.
func (s *scan) customJSONReturnsString(t typ) bool {
	method := s.jsonMarshaler(t, map[string]bool{})
	if method == nil || method.decl.Body == nil || len(method.decl.Body.List) != 1 {
		return false
	}
	if method.decl.Type.Params.NumFields() != 0 || method.decl.Type.Results == nil || len(method.decl.Type.Results.List) != 2 {
		return false
	}
	resultBytes, ok := method.decl.Type.Results.List[0].Type.(*ast.ArrayType)
	if !ok || resultBytes.Len != nil || !s.builtinIdentifier(method.source, resultBytes.Elt, "byte") ||
		!s.builtinIdentifier(method.source, method.decl.Type.Results.List[1].Type, "error") {
		return false
	}
	returned, ok := method.decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(returned.Results) == 0 {
		return false
	}
	call, ok := returned.Results[0].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	if selector, ok := call.Fun.(*ast.SelectorExpr); ok && len(returned.Results) == 1 && selector.Sel.Name == "Marshal" {
		pkg, ok := selector.X.(*ast.Ident)
		return ok && pkg.Obj == nil && method.source.imports[pkg.Name] == "encoding/json" && s.knownStringExpression(method, call.Args[0])
	}
	if len(returned.Results) != 2 {
		return false
	}
	errValue, ok := returned.Results[1].(*ast.Ident)
	if !ok || errValue.Name != "nil" {
		return false
	}
	array, ok := call.Fun.(*ast.ArrayType)
	if !ok || array.Len != nil {
		return false
	}
	element, ok := array.Elt.(*ast.Ident)
	if !ok || element.Name != "byte" {
		return false
	}
	var parts []ast.Expr
	var flatten func(ast.Expr)
	flatten = func(expr ast.Expr) {
		if parentheses, ok := expr.(*ast.ParenExpr); ok {
			flatten(parentheses.X)
		} else if binary, ok := expr.(*ast.BinaryExpr); ok && binary.Op == token.ADD {
			flatten(binary.X)
			flatten(binary.Y)
		} else {
			parts = append(parts, expr)
		}
	}
	flatten(call.Args[0])
	if len(parts) != 3 {
		return false
	}
	left, leftOK := literalString(parts[0])
	right, rightOK := literalString(parts[2])
	return leftOK && rightOK && left == `"` && right == `"` && s.knownStringExpression(method, parts[1])
}

func (s *scan) knownStringExpression(method *fn, expr ast.Expr) bool {
	if parentheses, ok := expr.(*ast.ParenExpr); ok {
		return s.knownStringExpression(method, parentheses.X)
	}
	if call, ok := expr.(*ast.CallExpr); ok && len(call.Args) == 1 {
		if s.builtinIdentifier(method.source, call.Fun, "string") {
			return true
		}
	}
	value := s.infer(method.source, expr, s.environment(method), 0)
	for depth := 0; depth < 16; depth++ {
		if s.hasCustomJSONMarshaler(value, map[string]bool{}) {
			return false
		}
		switch value.expr.(type) {
		case *ast.Ident, *ast.SelectorExpr:
		default:
			return false
		}
		if definition, ok := s.namedDefinition(value); ok {
			value = typ{definition.source, definition.spec.Type}
			continue
		}
		name, ok := value.expr.(*ast.Ident)
		return ok && name.Name == "string"
	}
	return false
}

func (s *scan) builtinIdentifier(src *source, expr ast.Expr, name string) bool {
	ident, ok := expr.(*ast.Ident)
	if !ok || ident.Name != name || ident.Obj != nil {
		return false
	}
	for _, file := range s.files {
		if file.pkg == src.pkg && file.file.Scope != nil && file.file.Scope.Lookup(name) != nil {
			return false
		}
	}
	return true
}

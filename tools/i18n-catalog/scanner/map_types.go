package scanner

import "go/ast"

// Local response DTOs have ordinary JSON field contracts. Retain their lexical
// scope instead of inserting their names into the package-wide type table.
type localType struct {
	definition named
	end        int
}

func indexLocalTypes(src *source) {
	src.locals = map[string][]localType{}
	ast.Inspect(src.file, func(node ast.Node) bool {
		block, ok := node.(*ast.BlockStmt)
		if !ok {
			return true
		}
		for _, statement := range block.List {
			declaration, ok := statement.(*ast.DeclStmt)
			if !ok {
				continue
			}
			group, ok := declaration.Decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, item := range group.Specs {
				if spec, ok := item.(*ast.TypeSpec); ok {
					src.locals[spec.Name.Name] = append(src.locals[spec.Name.Name], localType{named{src, spec}, int(block.End())})
				}
			}
		}
		return true
	})
}

func localDefinition(src *source, ident *ast.Ident) (named, bool) {
	var result named
	if src == nil {
		return result, false
	}
	for _, local := range src.locals[ident.Name] {
		candidate := local.definition
		if ident.Pos() >= candidate.spec.Name.Pos() && int(ident.Pos()) < local.end &&
			(result.spec == nil || candidate.spec.Pos() > result.spec.Pos()) {
			result = candidate
		}
	}
	return result, result.spec != nil
}

func (s *scan) namedDefinition(t typ) (named, bool) {
	if t.source == nil {
		return named{}, false
	}
	switch expr := t.expr.(type) {
	case *ast.StarExpr:
		return s.namedDefinition(typ{t.source, expr.X})
	case *ast.Ident:
		if local, ok := localDefinition(t.source, expr); ok {
			return local, true
		}
		definition, ok := s.types[t.source.pkg+"."+expr.Name]
		return definition, ok
	case *ast.SelectorExpr:
		if pkg, ok := expr.X.(*ast.Ident); ok {
			definition, found := s.types[t.source.imports[pkg.Name]+"."+expr.Sel.Name]
			return definition, found
		}
	}
	return named{}, false
}

// encoding/json encodes string and integer map keys as object property names.
// Unknown custom key encoders are not evidence of an encodable JSON map.
func (s *scan) jsonMapKeySupported(t typ) bool {
	return s.jsonMapKeyKind(t) != ""
}

func (s *scan) jsonMapKeyKind(t typ) string {
	for depth := 0; depth < 16; depth++ {
		// Do not use expand here: JSON does not dereference pointer map keys.
		switch t.expr.(type) {
		case *ast.Ident, *ast.SelectorExpr:
		default:
			return ""
		}
		if definition, ok := s.namedDefinition(t); ok {
			t = typ{definition.source, definition.spec.Type}
			continue
		}
		if ident, ok := t.expr.(*ast.Ident); ok {
			switch ident.Name {
			case "string":
				return "string"
			case "byte", "rune", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr":
				return "integer"
			}
		}
		return ""
	}
	return ""
}

package scanner

// Response shapes are inferred from assignments and actual constructor calls.
// They are analysis-only values: no application package is imported or run.
import (
	"fmt"
	"go/ast"
	"sort"
	"strconv"
	"strings"
)

type responseShape struct {
	base     typ
	members  map[string]typ
	element  *typ
	conflict string
}

func (s *scan) shape(t typ) *responseShape {
	if s.shapes == nil {
		return nil
	}
	return s.shapes[t.expr]
}

func (s *scan) shaped(base typ, members map[string]typ, element *typ, conflict string) typ {
	if s.shapes == nil {
		s.shapes = map[ast.Expr]*responseShape{}
	}
	if old := s.shape(base); old != nil {
		base = old.base
	}
	expr := &ast.ParenExpr{X: base.expr}
	s.shapes[expr] = &responseShape{base: base, members: members, element: element, conflict: conflict}
	return typ{base.source, expr}
}

func (s *scan) shapeBase(t typ) typ {
	if shape := s.shape(t); shape != nil {
		return shape.base
	}
	return t
}

func (s *scan) typeSignature(t typ, depth int) string {
	if t.expr == nil {
		return "?"
	}
	shape := s.shape(t)
	base := s.shapeBase(t)
	key := s.namedKey(base)
	if key == "" {
		switch n := base.expr.(type) {
		case *ast.ArrayType:
			key = "[]" + s.typeSignature(typ{base.source, n.Elt}, depth+1)
		case *ast.InterfaceType:
			key = "interface"
		case *ast.StructType:
			key = "struct@" + strconv.Itoa(int(n.Pos()))
		default:
			key = "expr@" + strconv.Itoa(int(base.expr.Pos()))
		}
	}
	if shape == nil {
		return key
	}
	// Never identify two different truncated shapes as the same cache entry.
	// The budget exceeds the public 16-segment field path contract.
	if depth > 24 {
		return key + fmt.Sprintf("@%p", t.expr)
	}
	if shape.conflict != "" {
		return key + "!" + shape.conflict
	}
	keys := make([]string, 0, len(shape.members))
	for name := range shape.members {
		keys = append(keys, name)
	}
	sort.Strings(keys)
	for _, name := range keys {
		key += ";" + name + "=" + s.typeSignature(shape.members[name], depth+1)
	}
	if shape.element != nil {
		key += ";element=" + s.typeSignature(*shape.element, depth+1)
	}
	return key
}

// mergeShapes only unifies compatible branches. A conflicting real type must
// not be silently replaced by whichever return happens to be visited last.
func (s *scan) mergeShapes(a, b typ) typ {
	if a.expr == nil {
		return b
	}
	if b.expr == nil {
		return a
	}
	if s.typeSignature(a, 0) == s.typeSignature(b, 0) {
		return a
	}
	aa, bb := s.shapeBase(a), s.shapeBase(b)
	if s.typeSignature(aa, 0) != s.typeSignature(bb, 0) {
		return s.shaped(aa, nil, nil, "成功返回分支的具体类型不一致")
	}
	left, right := s.shape(a), s.shape(b)
	members := map[string]typ{}
	if left != nil {
		for k, v := range left.members {
			members[k] = v
		}
	}
	if right != nil {
		for k, v := range right.members {
			if old, ok := members[k]; ok {
				members[k] = s.mergeShapes(old, v)
			} else {
				members[k] = v
			}
		}
	}
	var element *typ
	if left != nil && left.element != nil {
		value := *left.element
		element = &value
	}
	if right != nil && right.element != nil {
		value := *right.element
		if element != nil {
			value = s.mergeShapes(*element, value)
		}
		element = &value
	}
	conflict := ""
	if left != nil {
		conflict = left.conflict
	}
	if right != nil && right.conflict != "" {
		conflict = right.conflict
	}
	return s.shaped(aa, members, element, conflict)
}

func (s *scan) hasDynamic(t typ, seen map[string]bool, depth int) bool {
	if t.expr == nil || depth > 12 {
		return false
	}
	key := s.namedKey(t)
	if key != "" {
		if seen[key] {
			return false
		}
		seen[key] = true
		defer delete(seen, key)
	}
	t = s.expand(s.shapeBase(t), 0)
	switch n := t.expr.(type) {
	case *ast.InterfaceType, *ast.IndexExpr, *ast.IndexListExpr:
		return true
	case *ast.ArrayType:
		return s.hasDynamic(typ{t.source, n.Elt}, seen, depth+1)
	case *ast.MapType:
		return s.hasDynamic(typ{t.source, n.Value}, seen, depth+1)
	case *ast.StructType:
		for _, f := range n.Fields.List {
			if s.hasDynamic(typ{t.source, f.Type}, seen, depth+1) {
				return true
			}
		}
	}
	return false
}

func (s *scan) fieldType(t typ, name string) typ {
	if shape := s.shape(t); shape != nil {
		if value, ok := shape.members[name]; ok {
			return value
		}
	}
	t = s.expand(s.shapeBase(t), 0)
	if st, ok := t.expr.(*ast.StructType); ok {
		for _, field := range st.Fields.List {
			for _, id := range field.Names {
				if id.Name == name {
					return typ{t.source, field.Type}
				}
			}
			if len(field.Names) == 0 {
				if found := s.fieldType(typ{t.source, field.Type}, name); found.expr != nil {
					return found
				}
			}
		}
	}
	return typ{}
}

func (s *scan) setMember(base typ, names []string, value typ) typ {
	if len(names) == 0 {
		return value
	}
	current := s.fieldType(base, names[0])
	if current.expr == nil {
		return base
	}
	if len(names) > 1 {
		value = s.setMember(current, names[1:], value)
	}
	members := map[string]typ{}
	if old := s.shape(base); old != nil {
		for k, v := range old.members {
			members[k] = v
		}
	}
	members[names[0]] = value
	var element *typ
	if old := s.shape(base); old != nil {
		element = old.element
	}
	conflict := ""
	if old := s.shape(base); old != nil {
		conflict = old.conflict
	}
	return s.shaped(base, members, element, conflict)
}

func assignmentPath(e ast.Expr) (string, []string) {
	switch n := e.(type) {
	case *ast.Ident:
		return n.Name, nil
	case *ast.SelectorExpr:
		root, parts := assignmentPath(n.X)
		return root, append(parts, n.Sel.Name)
	case *ast.ParenExpr:
		return assignmentPath(n.X)
	case *ast.StarExpr:
		return assignmentPath(n.X)
	}
	return "", nil
}

func (s *scan) assignValue(lhs ast.Expr, value typ, env map[string]typ) {
	if value.expr == nil {
		// An unresolved assignment invalidates a former concrete shape. Keeping
		// the old value would falsely authorize a response field after reassignment.
		value = s.shaped(typ{nil, ast.NewIdent("any")}, nil, nil, "赋值的实际返回类型无法静态确定")
	}
	if index, ok := lhs.(*ast.IndexExpr); ok {
		root, parts := assignmentPath(index.X)
		if root == "" {
			return
		}
		base := env[root]
		array := base
		for _, name := range parts {
			array = s.fieldType(array, name)
		}
		t := s.expand(s.shapeBase(array), 0)
		if _, ok := t.expr.(*ast.ArrayType); !ok {
			return
		}
		if old := s.shape(array); old != nil && old.element != nil {
			value = s.mergeShapes(*old.element, value)
		}
		shaped := s.shaped(array, nil, &value, "")
		env[root] = s.setMember(base, parts, shaped)
		return
	}
	root, parts := assignmentPath(lhs)
	if root == "" || root == "_" {
		return
	}
	if len(parts) == 0 {
		env[root] = value
		return
	}
	if base, ok := env[root]; ok {
		env[root] = s.setMember(base, parts, value)
	}
}

func (s *scan) literalShape(src *source, n *ast.CompositeLit, env map[string]typ, depth int) typ {
	base := s.instantiate(src, n.Type, env)
	expanded := s.expand(s.shapeBase(base), 0)
	members := map[string]typ{}
	if old := s.shape(base); old != nil {
		for k, v := range old.members {
			members[k] = v
		}
	}
	if _, ok := expanded.expr.(*ast.StructType); ok {
		for _, elt := range n.Elts {
			kv, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			name, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			declared := s.fieldType(base, name.Name)
			if !s.hasDynamic(declared, map[string]bool{}, 0) {
				continue
			}
			value := s.infer(src, kv.Value, env, depth+1)
			if value.expr != nil {
				members[name.Name] = value
			}
		}
		if len(members) > 0 {
			return s.shaped(base, members, nil, "")
		}
	}
	if arr, ok := expanded.expr.(*ast.ArrayType); ok && s.hasDynamic(typ{expanded.source, arr.Elt}, map[string]bool{}, 0) {
		var value typ
		for _, elt := range n.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
			}
			value = s.mergeShapes(value, s.infer(src, elt, env, depth+1))
		}
		if value.expr != nil {
			return s.shaped(base, nil, &value, "")
		}
	}
	return base
}

// Instantiate response wrappers from explicit type arguments or the generic
// parameter bound to a real call argument. This handles ResultData[T] without
// hard-coding SuccessData or any business VO.
func (s *scan) instantiate(src *source, expr ast.Expr, env map[string]typ) typ {
	var target ast.Expr
	var args []ast.Expr
	switch n := expr.(type) {
	case *ast.IndexExpr:
		target = n.X
		args = []ast.Expr{n.Index}
	case *ast.IndexListExpr:
		target = n.X
		args = n.Indices
	default:
		if id, ok := expr.(*ast.Ident); ok {
			if value, ok := env[id.Name]; ok {
				return value
			}
		}
		return typ{src, expr}
	}
	def, ok := s.namedDefinition(typ{src, target})
	if !ok || def.spec.TypeParams == nil {
		return typ{src, expr}
	}
	bound := map[string]typ{}
	index := 0
	for _, param := range def.spec.TypeParams.List {
		for _, name := range param.Names {
			if index < len(args) {
				bound[name.Name] = s.instantiate(src, args[index], env)
			}
			index++
		}
	}
	base := typ{def.source, def.spec.Type}
	st, ok := base.expr.(*ast.StructType)
	if !ok {
		return base
	}
	members := map[string]typ{}
	for _, field := range st.Fields.List {
		for _, name := range field.Names {
			if value := s.substitute(def.source, field.Type, bound); value.expr != nil {
				members[name.Name] = value
			}
		}
	}
	return s.shaped(base, members, nil, "")
}

func (s *scan) substitute(src *source, expr ast.Expr, bound map[string]typ) typ {
	if id, ok := expr.(*ast.Ident); ok {
		if value, ok := bound[id.Name]; ok {
			return value
		}
	}
	if arr, ok := expr.(*ast.ArrayType); ok {
		value := s.substitute(src, arr.Elt, bound)
		if value.expr != nil {
			return s.shaped(typ{src, expr}, nil, &value, "")
		}
	}
	if m, ok := expr.(*ast.MapType); ok {
		value := s.substitute(src, m.Value, bound)
		if value.expr != nil {
			return s.shaped(typ{src, expr}, nil, &value, "")
		}
	}
	return typ{src, expr}
}

func (s *scan) refinedResults(f *fn, receiver typ, src *source, args []ast.Expr, caller map[string]typ, depth int) []typ {
	declared := functionResults(f.source, f.decl.Type)
	needed := false
	for _, t := range declared {
		if s.hasDynamic(t, map[string]bool{}, 0) {
			needed = true
			break
		}
	}
	if !needed || f.decl.Body == nil || depth > 24 {
		return declared
	}
	if s.shapeCalls == nil {
		s.shapeCalls = map[*fn]bool{}
	}
	if s.shapeCalls[f] {
		return declared
	}
	env := s.environment(f)
	if f.decl.Recv != nil && receiver.expr != nil {
		for _, field := range f.decl.Recv.List {
			for _, name := range field.Names {
				env[name.Name] = receiver
			}
		}
	}
	actual := make([]typ, len(args))
	for i, arg := range args {
		actual[i] = s.infer(src, arg, caller, depth+1)
	}
	index := 0
	if f.decl.Type.Params != nil {
		for _, param := range f.decl.Type.Params.List {
			for _, name := range param.Names {
				if index < len(actual) && actual[index].expr != nil {
					env[name.Name] = actual[index]
					if id, ok := param.Type.(*ast.Ident); ok && f.decl.Type.TypeParams != nil {
						for _, tp := range f.decl.Type.TypeParams.List {
							for _, tn := range tp.Names {
								if tn.Name == id.Name {
									env[id.Name] = actual[index]
								}
							}
						}
					}
				}
				index++
			}
		}
	}
	key := f.source.pkg + "." + f.decl.Name.Name + "@" + strconv.Itoa(int(f.decl.Pos())) + "/" + s.typeSignature(receiver, 0)
	for _, arg := range actual {
		key += "/" + s.typeSignature(arg, 0)
	}
	if s.shapeCache == nil {
		s.shapeCache = map[string][]typ{}
	}
	if cached, ok := s.shapeCache[key]; ok {
		return cached
	}
	s.shapeCalls[f] = true
	defer delete(s.shapeCalls, f)
	var results []typ
	visitReturn := func(ret *ast.ReturnStmt, local map[string]typ) {
		values := ret.Results
		var row []typ
		if len(values) == 1 {
			if call, ok := values[0].(*ast.CallExpr); ok && len(declared) > 1 {
				row = s.results(f.source, call, local, depth+1)
			}
		}
		if row == nil {
			for _, value := range values {
				if id, ok := value.(*ast.Ident); ok && id.Name == "nil" {
					row = append(row, typ{})
					continue
				}
				row = append(row, s.infer(f.source, value, local, depth+1))
			}
		}
		if len(values) == 0 && f.decl.Type.Results != nil {
			for _, field := range f.decl.Type.Results.List {
				for _, name := range field.Names {
					row = append(row, local[name.Name])
				}
			}
		}
		for len(results) < len(declared) {
			results = append(results, typ{})
		}
		for i, value := range row {
			if i < len(results) {
				results[i] = s.mergeShapes(results[i], value)
			}
		}
	}
	s.walkShapeBlock(f.source, f.decl.Body.List, env, visitReturn, depth+1)
	for i := range declared {
		if i < len(results) && results[i].expr != nil {
			// Concrete nominal return types remain nominal; their dynamic members
			// are carried from the return expression when available.
			if s.hasDynamic(declared[i], map[string]bool{}, 0) {
				declared[i] = results[i]
			}
		}
	}
	s.shapeCache[key] = declared
	return declared
}

func copyTypeEnv(env map[string]typ) map[string]typ {
	out := make(map[string]typ, len(env))
	for k, v := range env {
		out[k] = v
	}
	return out
}
func (s *scan) mergeEnvironments(env map[string]typ, branches ...map[string]typ) {
	for key, old := range env {
		var value typ
		for _, branch := range branches {
			if next, ok := branch[key]; ok {
				value = s.mergeShapes(value, next)
			}
		}
		if value.expr == nil {
			value = old
		}
		env[key] = value
	}
}

func (s *scan) walkShapeBlock(src *source, stmts []ast.Stmt, env map[string]typ, onReturn func(*ast.ReturnStmt, map[string]typ), depth int, observer ...func(ast.Expr, map[string]typ)) {
	if depth > 40 {
		return
	}
	for _, stmt := range stmts {
		switch n := stmt.(type) {
		case *ast.ExprStmt:
			for _, observe := range observer {
				observe(n.X, env)
			}
		case *ast.AssignStmt:
			s.assign(src, n, env)
		case *ast.DeclStmt:
			if decl, ok := n.Decl.(*ast.GenDecl); ok {
				for _, spec := range decl.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok {
						s.declareValues(src, v, env, depth)
					}
				}
			}
		case *ast.ReturnStmt:
			onReturn(n, env)
			return
		case *ast.BlockStmt:
			s.walkShapeBlock(src, n.List, env, onReturn, depth+1, observer...)
		case *ast.IfStmt:
			if n.Init != nil {
				s.walkShapeBlock(src, []ast.Stmt{n.Init}, env, onReturn, depth+1, observer...)
			}
			yes, no := copyTypeEnv(env), copyTypeEnv(env)
			s.walkShapeBlock(src, n.Body.List, yes, onReturn, depth+1, observer...)
			if n.Else != nil {
				s.walkShapeBlock(src, []ast.Stmt{n.Else}, no, onReturn, depth+1, observer...)
			}
			s.mergeEnvironments(env, yes, no)
		case *ast.RangeStmt:
			loop := copyTypeEnv(env)
			array := s.infer(src, n.X, env, depth+1)
			expanded := s.expand(s.shapeBase(array), 0)
			if id, ok := n.Value.(*ast.Ident); ok {
				if arr, ok := expanded.expr.(*ast.ArrayType); ok {
					loop[id.Name] = typ{expanded.source, arr.Elt}
					if shape := s.shape(array); shape != nil && shape.element != nil {
						loop[id.Name] = *shape.element
					}
				}
			}
			s.walkShapeBlock(src, n.Body.List, loop, onReturn, depth+1, observer...)
			s.mergeEnvironments(env, env, loop)
		case *ast.ForStmt:
			loop := copyTypeEnv(env)
			if n.Init != nil {
				s.walkShapeBlock(src, []ast.Stmt{n.Init}, loop, onReturn, depth+1, observer...)
			}
			s.walkShapeBlock(src, n.Body.List, loop, onReturn, depth+1, observer...)
			s.mergeEnvironments(env, env, loop)
		case *ast.SwitchStmt:
			if n.Init != nil {
				s.walkShapeBlock(src, []ast.Stmt{n.Init}, env, onReturn, depth+1, observer...)
			}
			branches := []map[string]typ{}
			hasDefault := false
			for _, clause := range n.Body.List {
				if c, ok := clause.(*ast.CaseClause); ok {
					if c.List == nil {
						hasDefault = true
					}
					branch := copyTypeEnv(env)
					s.walkShapeBlock(src, c.Body, branch, onReturn, depth+1, observer...)
					branches = append(branches, branch)
				}
			}
			if !hasDefault {
				branches = append(branches, copyTypeEnv(env))
			}
			s.mergeEnvironments(env, branches...)
		case *ast.TypeSwitchStmt:
			if n.Init != nil {
				s.walkShapeBlock(src, []ast.Stmt{n.Init}, env, onReturn, depth+1, observer...)
			}
			branches := []map[string]typ{}
			hasDefault := false
			for _, clause := range n.Body.List {
				if c, ok := clause.(*ast.CaseClause); ok {
					branch := copyTypeEnv(env)
					if c.List == nil {
						hasDefault = true
					}
					if assignment, ok := n.Assign.(*ast.AssignStmt); ok && len(c.List) == 1 {
						for _, lhs := range assignment.Lhs {
							if id, ok := lhs.(*ast.Ident); ok {
								branch[id.Name] = typ{src, c.List[0]}
							}
						}
					}
					s.walkShapeBlock(src, c.Body, branch, onReturn, depth+1, observer...)
					branches = append(branches, branch)
				}
			}
			if !hasDefault {
				branches = append(branches, copyTypeEnv(env))
			}
			s.mergeEnvironments(env, branches...)
		}
	}
}

func (s *scan) declareValues(src *source, v *ast.ValueSpec, env map[string]typ, depth int) {
	for i, name := range v.Names {
		var value typ
		if i < len(v.Values) {
			value = s.infer(src, v.Values[i], env, depth+1)
		}
		if value.expr == nil && v.Type != nil {
			value = s.instantiate(src, v.Type, env)
		}
		env[name.Name] = value
	}
}

func (s *scan) jsonStructField(t typ, field *ast.Field, shape *responseShape) typ {
	if shape != nil {
		for _, name := range field.Names {
			if value, ok := shape.members[name.Name]; ok {
				return value
			}
		}
	}
	return typ{t.source, field.Type}
}

func recursiveChildPath(p string) bool {
	leaf := p[strings.LastIndex(p, ".")+1:]
	return strings.EqualFold(strings.TrimSuffix(leaf, "[*]"), "children") && strings.HasSuffix(leaf, "[*]")
}

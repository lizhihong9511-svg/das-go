// Package scanner builds a static response-field directory. It does
// not execute initializers, resolve network dependencies, or infer source
// language from a Go field name. The product source contract is zh-CN; unknown shapes remain unknown.
package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"git.utapp.cn/das-go/internal/pkg/i18n/fieldpath"
)

const module = "git.utapp.cn/das-go/"

type Catalog struct {
	Version string  `json:"catalogVersion"`
	Routes  []Route `json:"routes"`
}

type Route struct {
	ID           string  `json:"routeId"`
	ServiceCode  string  `json:"serviceCode"`
	ServiceName  string  `json:"serviceName"`
	ModuleCode   string  `json:"moduleCode"`
	ModuleName   string  `json:"moduleName"`
	HTTPMethod   string  `json:"httpMethod"`
	RoutePattern string  `json:"routePattern"`
	Title        string  `json:"title"`
	Behavior     string  `json:"behavior"`
	ResponseKind string  `json:"responseKind"`
	ReviewStatus string  `json:"reviewStatus"`
	Reason       string  `json:"reason"`
	SourcePath   string  `json:"sourcePath"`
	SourceLine   int     `json:"sourceLine"`
	Handler      string  `json:"handler"`
	Fields       []Field `json:"fields"`
}

type Field struct {
	ID           string `json:"fieldId"`
	Name         string `json:"name"`
	FieldPath    string `json:"fieldPath"`
	ValueType    string `json:"valueType"`
	ResourceCode string `json:"resourceCode"`
	FieldCode    string `json:"fieldCode"`
	SourceLang   string `json:"sourceLang"`
	ReviewStatus string `json:"reviewStatus"`
	Reason       string `json:"reason"`
	CanTranslate bool   `json:"canTranslate"`
	Connected    bool   `json:"connected"`
	SourcePath   string `json:"sourcePath"`
	SourceLine   int    `json:"sourceLine"`
}

type source struct {
	rel, pkg string
	file     *ast.File
	imports  map[string]string
	locals   map[string][]localType
}
type fn struct {
	source *source
	decl   *ast.FuncDecl
}
type typ struct {
	source *source
	expr   ast.Expr
}
type named struct {
	source *source
	spec   *ast.TypeSpec
}
type scan struct {
	root           string
	fset           *token.FileSet
	files          []*source
	funcs          map[string]*fn
	methods        map[string]*fn
	types          map[string]named
	constants      map[string]string
	routes         map[string]Route
	visiting       map[string]bool
	shapes         map[ast.Expr]*responseShape
	shapeCalls     map[*fn]bool
	shapeCache     map[string][]typ
	boundReceivers map[*fn]typ
}

var serviceNames = map[string]string{
	"das-config-server": "配置服务", "das-basic-server": "基础服务", "das-dispatch-server": "调度服务",
	"das-graph-server": "图形服务", "das-fault-server": "故障服务", "das-forecast-server": "预测服务",
}

// Scan follows calls reachable from each service's initRouter. A controller
// installer that is present but never called is deliberately not a live route.
func Scan(root string) (*Catalog, error) {
	s := &scan{root: root, fset: token.NewFileSet(), funcs: map[string]*fn{}, methods: map[string]*fn{}, types: map[string]named{}, constants: map[string]string{}, routes: map[string]Route{}, visiting: map[string]bool{}}
	services := make([]string, 0, len(serviceNames))
	for name := range serviceNames {
		services = append(services, name)
	}
	sort.Strings(services)
	for _, service := range services {
		base := filepath.Join(root, "internal", service)
		err := filepath.WalkDir(base, func(file string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
				return nil
			}
			parsed, err := parser.ParseFile(s.fset, file, nil, parser.ParseComments)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, file)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			src := &source{rel: rel, pkg: module + path.Dir(rel), file: parsed, imports: map[string]string{}}
			indexLocalTypes(src)
			for _, imp := range parsed.Imports {
				p, _ := strconv.Unquote(imp.Path.Value)
				alias := path.Base(p)
				if imp.Name != nil {
					alias = imp.Name.Name
				}
				src.imports[alias] = p
			}
			s.files = append(s.files, src)
			for _, decl := range parsed.Decls {
				switch n := decl.(type) {
				case *ast.FuncDecl:
					f := &fn{src, n}
					if n.Recv == nil {
						s.funcs[src.pkg+"."+n.Name.Name] = f
					} else {
						s.methods[src.pkg+"."+baseType(n.Recv.List[0].Type)+"."+n.Name.Name] = f
					}
				case *ast.GenDecl:
					for _, item := range n.Specs {
						switch item := item.(type) {
						case *ast.TypeSpec:
							s.types[src.pkg+"."+item.Name.Name] = named{src, item}
						case *ast.ValueSpec:
							for i, name := range item.Names {
								if i < len(item.Values) {
									if value, ok := literalString(item.Values[i]); ok {
										s.constants[src.pkg+"."+name.Name] = value
									}
								}
							}
						}
					}
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	for _, service := range services {
		f := s.funcs[module+"internal/"+service+".initRouter"]
		if f == nil {
			return nil, fmt.Errorf("%s initRouter not found", service)
		}
		env := map[string]string{}
		if f.decl.Type.Params != nil && len(f.decl.Type.Params.List) > 0 {
			for _, name := range f.decl.Type.Params.List[0].Names {
				env[name.Name] = ""
			}
		}
		if err := s.walkInstaller(service, f, env); err != nil {
			return nil, err
		}
	}
	catalog := &Catalog{Routes: make([]Route, 0, len(s.routes))}
	for _, r := range s.routes {
		catalog.Routes = append(catalog.Routes, r)
	}
	sort.Slice(catalog.Routes, func(i, j int) bool {
		a, b := catalog.Routes[i], catalog.Routes[j]
		if a.ServiceCode != b.ServiceCode {
			return a.ServiceCode < b.ServiceCode
		}
		if a.RoutePattern != b.RoutePattern {
			return a.RoutePattern < b.RoutePattern
		}
		return a.HTTPMethod < b.HTTPMethod
	})
	data, _ := json.Marshal(catalog.Routes)
	digest := sha256.Sum256(data)
	catalog.Version = hex.EncodeToString(digest[:])
	return catalog, nil
}

func stableID(parts ...string) string {
	digest := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(digest[:16])
}
func literalString(e ast.Expr) (string, bool) {
	v, ok := e.(*ast.BasicLit)
	if !ok || v.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(v.Value)
	return s, err == nil
}
func baseType(e ast.Expr) string {
	switch n := e.(type) {
	case *ast.StarExpr:
		return baseType(n.X)
	case *ast.Ident:
		return n.Name
	case *ast.IndexExpr:
		return baseType(n.X)
	case *ast.IndexListExpr:
		return baseType(n.X)
	}
	return ""
}
func (s *scan) str(src *source, e ast.Expr) (string, bool) {
	if value, ok := literalString(e); ok {
		return value, true
	}
	switch n := e.(type) {
	case *ast.Ident:
		v, ok := s.constants[src.pkg+"."+n.Name]
		return v, ok
	case *ast.BinaryExpr:
		if n.Op == token.ADD {
			a, ao := s.str(src, n.X)
			b, bo := s.str(src, n.Y)
			return a + b, ao && bo
		}
	case *ast.SelectorExpr:
		if p, ok := n.X.(*ast.Ident); ok {
			v, ok := s.constants[src.imports[p.Name]+"."+n.Sel.Name]
			return v, ok
		}
	}
	return "", false
}
func join(prefix, suffix string) string {
	return "/" + strings.TrimPrefix(path.Join(prefix, suffix), "/")
}
func receiverName(e ast.Expr) string {
	if n, ok := e.(*ast.Ident); ok {
		return n.Name
	}
	return ""
}
func (s *scan) group(src *source, e ast.Expr, env map[string]string) (string, bool) {
	if n, ok := e.(*ast.Ident); ok {
		v, ok := env[n.Name]
		return v, ok
	}
	if c, ok := e.(*ast.CallExpr); ok {
		if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Group" && len(c.Args) > 0 {
			prefix, po := s.group(src, sel.X, env)
			suffix, so := s.str(src, c.Args[0])
			return join(prefix, suffix), po && so
		}
	}
	return "", false
}

func (s *scan) resolveFunction(src *source, e ast.Expr) *fn {
	switch n := e.(type) {
	case *ast.IndexExpr:
		return s.resolveFunction(src, n.X)
	case *ast.IndexListExpr:
		return s.resolveFunction(src, n.X)
	case *ast.Ident:
		return s.funcs[src.pkg+"."+n.Name]
	case *ast.SelectorExpr:
		if p, ok := n.X.(*ast.Ident); ok {
			return s.funcs[src.imports[p.Name]+"."+n.Sel.Name]
		}
	}
	return nil
}

func (s *scan) walkInstaller(service string, f *fn, env map[string]string) error {
	key := service + ":" + f.source.rel + ":" + f.decl.Name.Name + fmt.Sprint(env)
	if s.visiting[key] {
		return nil
	}
	s.visiting[key] = true
	defer delete(s.visiting, key)
	types := s.environment(f)
	var failure error
	ast.Inspect(f.decl.Body, func(n ast.Node) bool {
		if failure != nil {
			return false
		}
		if n == nil {
			return true
		}
		if a, ok := n.(*ast.AssignStmt); ok {
			s.assign(f.source, a, types)
			for i, lhs := range a.Lhs {
				if i < len(a.Rhs) {
					if name := receiverName(lhs); name != "" {
						if err := s.checkGroupLiteral(f.source, a.Rhs[i], env); err != nil {
							failure = err
							return false
						}
						if prefix, ok := s.group(f.source, a.Rhs[i], env); ok {
							env[name] = prefix
						}
					}
				}
			}
		}
		if value, ok := n.(*ast.ValueSpec); ok {
			s.declareValues(f.source, value, types, 0)
			for i, name := range value.Names {
				if i < len(value.Values) {
					if err := s.checkGroupLiteral(f.source, value.Values[i], env); err != nil {
						failure = err
						return false
					}
					if prefix, ok := s.group(f.source, value.Values[i], env); ok {
						env[name.Name] = prefix
					}
				}
			}
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, selector := call.Fun.(*ast.SelectorExpr)
		if selector {
			prefix, isRouter := s.group(f.source, sel.X, env)
			if isRouter && isHTTPMethod(sel.Sel.Name) && len(call.Args) >= 2 {
				methods := []string{sel.Sel.Name}
				routeArg, handlerArg := 0, 1
				if sel.Sel.Name == "Handle" {
					if len(call.Args) < 3 {
						failure = fmt.Errorf("bad Handle at %s", f.source.rel)
						return false
					}
					method, ok := s.str(f.source, call.Args[0])
					if !ok {
						failure = fmt.Errorf("dynamic Handle method: %s:%d", f.source.rel, s.fset.Position(call.Pos()).Line)
						return false
					}
					methods = []string{method}
					routeArg, handlerArg = 1, 2
				}
				if sel.Sel.Name == "Any" {
					methods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "CONNECT", "TRACE"}
				}
				if sel.Sel.Name == "Match" {
					methods = nil
					if list, ok := call.Args[0].(*ast.CompositeLit); ok {
						for _, e := range list.Elts {
							if m, ok := s.str(f.source, e); ok {
								methods = append(methods, m)
							}
						}
					}
					routeArg, handlerArg = 1, 2
					if len(methods) == 0 {
						failure = fmt.Errorf("dynamic Match methods require review: %s:%d", f.source.rel, s.fset.Position(call.Pos()).Line)
						return false
					}
				}
				if len(call.Args) <= handlerArg {
					return true
				}
				suffix, ok := s.str(f.source, call.Args[routeArg])
				if !ok {
					failure = fmt.Errorf("dynamic route requires review: %s:%d", f.source.rel, s.fset.Position(call.Pos()).Line)
					return false
				}
				routePath := join(prefix, suffix)
				if !businessRoute(routePath) {
					return true
				}
				handler := s.resolveHandler(f.source, call.Args[len(call.Args)-1], types)
				for _, method := range methods {
					r := s.describe(service, method, routePath, f, call, handler)
					if prior, exists := s.routes[r.ID]; exists && prior.SourcePath != r.SourcePath {
						failure = fmt.Errorf("duplicate route %s %s %s", service, method, routePath)
						return false
					}
					s.routes[r.ID] = r
				}
			}
		}
		callee := s.resolveFunction(f.source, call.Fun)
		if callee == nil || callee.decl.Body == nil {
			return true
		}
		args := map[string]string{}
		index := 0
		if callee.decl.Type.Params != nil {
			for _, param := range callee.decl.Type.Params.List {
				for _, name := range param.Names {
					if index < len(call.Args) {
						if prefix, ok := s.group(f.source, call.Args[index], env); ok {
							args[name.Name] = prefix
						}
					}
					index++
				}
			}
		}
		if len(args) > 0 {
			failure = s.walkInstaller(service, callee, args)
		}
		return true
	})
	return failure
}

func (s *scan) checkGroupLiteral(src *source, e ast.Expr, env map[string]string) error {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return nil
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Group" || len(call.Args) == 0 {
		return nil
	}
	if _, ok := s.group(src, sel.X, env); ok {
		if _, ok := s.str(src, call.Args[0]); !ok {
			return fmt.Errorf("dynamic route group requires review: %s:%d", src.rel, s.fset.Position(call.Pos()).Line)
		}
	}
	return nil
}

func isHTTPMethod(name string) bool {
	switch name {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS", "Any", "Handle", "Match":
		return true
	}
	return false
}
func businessRoute(p string) bool {
	for _, prefix := range []string{"/swagger", "/health", "/readyz", "/livez", "/metrics", "/debug/", "/config/i18n/"} {
		if strings.HasPrefix(p, prefix) {
			return false
		}
	}
	return true
}

func (s *scan) environment(f *fn) map[string]typ {
	env := map[string]typ{}
	if f.decl.Recv != nil {
		for _, field := range f.decl.Recv.List {
			for _, name := range field.Names {
				env[name.Name] = typ{f.source, field.Type}
				if bound, ok := s.boundReceivers[f]; ok {
					env[name.Name] = bound
				}
			}
		}
	}
	if f.decl.Type.Params != nil {
		for _, field := range f.decl.Type.Params.List {
			for _, name := range field.Names {
				env[name.Name] = typ{f.source, field.Type}
			}
		}
	}
	return env
}

func (s *scan) assign(src *source, a *ast.AssignStmt, env map[string]typ) {
	if len(a.Rhs) == 1 {
		if call, ok := a.Rhs[0].(*ast.CallExpr); ok {
			values := s.results(src, call, env, 0)
			for i, lhs := range a.Lhs {
				if i < len(values) {
					s.assignValue(lhs, values[i], env)
				} else {
					s.assignValue(lhs, typ{}, env)
				}
			}
			return
		}
	}
	for i, lhs := range a.Lhs {
		if i < len(a.Rhs) {
			s.assignValue(lhs, s.infer(src, a.Rhs[i], env, 0), env)
		}
	}
}

func (s *scan) resolveHandler(src *source, e ast.Expr, env map[string]typ) *fn {
	if f := s.resolveFunction(src, e); f != nil {
		return f
	}
	if sel, ok := e.(*ast.SelectorExpr); ok {
		t := s.infer(src, sel.X, env, 0)
		f := s.method(t, sel.Sel.Name)
		if f != nil {
			if s.boundReceivers == nil {
				s.boundReceivers = map[*fn]typ{}
			}
			if old, ok := s.boundReceivers[f]; ok {
				t = s.mergeShapes(old, t)
			}
			s.boundReceivers[f] = t
		}
		return f
	}
	return nil
}

func (s *scan) expand(t typ, depth int) typ {
	if depth > 12 || t.expr == nil {
		return t
	}
	switch n := t.expr.(type) {
	case *ast.ParenExpr:
		return s.expand(typ{t.source, n.X}, depth+1)
	case *ast.StarExpr:
		return s.expand(typ{t.source, n.X}, depth+1)
	case *ast.Ident:
		if def, ok := s.namedDefinition(t); ok {
			return s.expand(typ{def.source, def.spec.Type}, depth+1)
		}
	case *ast.SelectorExpr:
		if def, ok := s.namedDefinition(t); ok {
			return s.expand(typ{def.source, def.spec.Type}, depth+1)
		}
	}
	return t
}

func (s *scan) namedKey(t typ) string {
	if t.expr == nil || t.source == nil {
		return ""
	}
	switch n := t.expr.(type) {
	case *ast.ParenExpr:
		return s.namedKey(typ{t.source, n.X})
	case *ast.StarExpr:
		return s.namedKey(typ{t.source, n.X})
	case *ast.Ident:
		if local, ok := localDefinition(t.source, n); ok {
			return t.source.pkg + "." + n.Name + "@" + strconv.Itoa(int(local.spec.Pos()))
		}
		return t.source.pkg + "." + n.Name
	case *ast.SelectorExpr:
		if p, ok := n.X.(*ast.Ident); ok {
			return t.source.imports[p.Name] + "." + n.Sel.Name
		}
	}
	return ""
}
func (s *scan) method(t typ, name string) *fn { return s.methods[s.namedKey(t)+"."+name] }
func functionResults(src *source, f *ast.FuncType) []typ {
	var values []typ
	if f.Results != nil {
		for _, field := range f.Results.List {
			count := len(field.Names)
			if count == 0 {
				count = 1
			}
			for i := 0; i < count; i++ {
				values = append(values, typ{src, field.Type})
			}
		}
	}
	return values
}

func (s *scan) results(src *source, call *ast.CallExpr, env map[string]typ, depth int) []typ {
	if depth > 24 {
		return nil
	}
	if f := s.resolveFunction(src, call.Fun); f != nil {
		return s.refinedResults(f, typ{}, src, call.Args, env, depth+1)
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		t := s.infer(src, sel.X, env, depth+1)
		if f := s.method(t, sel.Sel.Name); f != nil {
			return s.refinedResults(f, t, src, call.Args, env, depth+1)
		}
		t = s.expand(t, 0)
		if face, ok := t.expr.(*ast.InterfaceType); ok {
			for _, field := range face.Methods.List {
				if len(field.Names) > 0 && field.Names[0].Name == sel.Sel.Name {
					if ft, ok := field.Type.(*ast.FuncType); ok {
						return functionResults(t.source, ft)
					}
				}
			}
		}
	}
	if id, ok := call.Fun.(*ast.Ident); ok {
		switch id.Name {
		case "make", "new":
			if len(call.Args) > 0 {
				return []typ{{src, call.Args[0]}}
			}
		case "append":
			if len(call.Args) > 0 {
				base := s.infer(src, call.Args[0], env, depth+1)
				array := s.expand(s.shapeBase(base), 0)
				if arr, ok := array.expr.(*ast.ArrayType); ok && s.hasDynamic(typ{array.source, arr.Elt}, map[string]bool{}, 0) {
					var value typ
					if shape := s.shape(base); shape != nil && shape.element != nil {
						value = *shape.element
					}
					for _, arg := range call.Args[1:] {
						added := s.infer(src, arg, env, depth+1)
						if call.Ellipsis.IsValid() {
							if shape := s.shape(added); shape != nil && shape.element != nil {
								added = *shape.element
							} else if arr, ok := s.expand(added, 0).expr.(*ast.ArrayType); ok {
								added = typ{added.source, arr.Elt}
							}
						}
						if added.expr == nil {
							added = s.shaped(typ{src, ast.NewIdent("any")}, nil, nil, "数组元素的实际类型无法静态确定")
						}
						value = s.mergeShapes(value, added)
					}
					if value.expr != nil {
						return []typ{s.shaped(base, nil, &value, "")}
					}
				}
				return []typ{base}
			}
		}
		if _, ok := s.namedDefinition(typ{src, id}); ok {
			return []typ{{src, call.Fun}}
		}
	}
	return nil
}

func (s *scan) infer(src *source, e ast.Expr, env map[string]typ, depth int) typ {
	if depth > 24 || e == nil {
		return typ{}
	}
	switch n := e.(type) {
	case *ast.Ident:
		if v, ok := env[n.Name]; ok {
			return v
		}
		if n.Name == "true" || n.Name == "false" {
			return typ{src, ast.NewIdent("bool")}
		}
	case *ast.UnaryExpr:
		return s.infer(src, n.X, env, depth+1)
	case *ast.StarExpr:
		return s.infer(src, n.X, env, depth+1)
	case *ast.ParenExpr:
		return s.infer(src, n.X, env, depth+1)
	case *ast.CompositeLit:
		return s.literalShape(src, n, env, depth+1)
	case *ast.BasicLit:
		if n.Kind == token.STRING {
			return typ{src, ast.NewIdent("string")}
		}
		if n.Kind == token.INT || n.Kind == token.FLOAT {
			return typ{src, ast.NewIdent("number")}
		}
	case *ast.CallExpr:
		values := s.results(src, n, env, depth+1)
		if len(values) > 0 {
			return values[0]
		}
	case *ast.SelectorExpr:
		receiver := s.infer(src, n.X, env, depth+1)
		if value := s.fieldType(receiver, n.Sel.Name); value.expr != nil {
			return value
		}
		t := s.expand(receiver, 0)
		if st, ok := t.expr.(*ast.StructType); ok {
			for _, field := range st.Fields.List {
				for _, name := range field.Names {
					if name.Name == n.Sel.Name {
						return typ{t.source, field.Type}
					}
				}
			}
		}
	case *ast.IndexExpr:
		value := s.infer(src, n.X, env, depth+1)
		if shape := s.shape(value); shape != nil && shape.element != nil {
			return *shape.element
		}
		t := s.expand(value, 0)
		if arr, ok := t.expr.(*ast.ArrayType); ok {
			return typ{t.source, arr.Elt}
		}
		if m, ok := t.expr.(*ast.MapType); ok {
			return typ{t.source, m.Value}
		}
	case *ast.SliceExpr:
		return s.infer(src, n.X, env, depth+1)
	case *ast.TypeAssertExpr:
		return typ{src, n.Type}
	}
	return typ{}
}

func docText(f *fn, tag string) string {
	if f == nil || f.decl.Doc == nil {
		return ""
	}
	for _, line := range strings.Split(f.decl.Doc.Text(), "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, tag) {
			return strings.TrimSpace(strings.TrimPrefix(trim, tag))
		}
	}
	return ""
}
func title(f *fn, fallback string) string {
	if text := docText(f, "@Summary"); text != "" {
		return text
	}
	if f != nil && f.decl.Doc != nil {
		lines := strings.Split(f.decl.Doc.Text(), "\n")
		if len(lines) > 0 && len(lines[0]) < 160 {
			return strings.TrimSpace(lines[0])
		}
	}
	return fallback
}

// classify labels purpose conservatively. A known mutating verb wins over
// query-looking words and the HTTP method is never a read-only permission.
func classify(routePath, handler string, f *fn) (string, string, string) {
	name := strings.ToLower(handler)
	leaf := strings.ToLower(path.Base(routePath))
	joined := name + " " + leaf
	commonJSON := false
	if f != nil {
		fileResponse := false
		ast.Inspect(f.decl.Body, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
					if commonResponseCall(f.source, sel) {
						dataIndex := 2
						if sel.Sel.Name == "OkWithData" {
							dataIndex = 1
						}
						if len(call.Args) > dataIndex {
							data, nilData := call.Args[dataIndex].(*ast.Ident)
							commonJSON = commonJSON || !nilData || data.Name != "nil"
						}
					}
					switch sel.Sel.Name {
					case "File", "FileAttachment", "FileFromFS", "Stream", "SSEvent":
						fileResponse = true
					case "Data":
						if len(call.Args) > 1 {
							if mime, ok := literalString(call.Args[1]); ok && !strings.Contains(mime, "json") {
								fileResponse = true
							}
						}
					}
				}
			}
			return true
		})
		if fileResponse {
			return "FILE", "FILE", "处理函数包含文件或流式响应，不适用JSON字段翻译"
		}
	}
	if strings.HasPrefix(routePath, "/yk/") || strings.HasPrefix(routePath, "/yxLock/") || strings.Contains(joined, "manualset") || strings.Contains(routePath, "/control/send") || strings.Contains(joined, "sendlb") || strings.HasPrefix(leaf, "faultyk") || leaf == "faultisolation" || leaf == "faultrecovery" || leaf == "regulate" || leaf == "putequipmentintooperation" {
		return "CONTROL", "JSON", "源码注册于遥控、置位、挂牌闭锁、故障处置或命令发送入口"
	}
	// A name is only a fallback hint: upstream/downstream and download-status
	// queries can return ordinary JSON. An actual file/stream branch above still
	// wins, even when the handler also contains a common JSON response.
	if !commonJSON {
		for _, word := range []string{"download", "export", "template", "inlinesvg", "inlinegraphsvg", "viewsvg", "getsvg", "getfilecontent", "stream"} {
			if strings.Contains(joined, word) {
				return "FILE", "FILE", "文件、SVG或下载输出，不适用JSON字段翻译"
			}
		}
	}
	for _, candidate := range []string{name, leaf} {
		for _, prefix := range []string{"train", "apply", "sendcontrol", "sendcommand", "remotecontrol", "ykexecute", "execute", "start", "stop", "restore", "recover", "trigger", "setvalue", "manualcontrol", "preselect", "selectyk", "cancelcontrol", "cancelremote", "balancecontrol", "controltest", "realbalance"} {
			if strings.HasPrefix(candidate, prefix) {
				return "CONTROL", "JSON", "处理函数执行训练、应用、调控或运行状态操作"
			}
		}
		for _, prefix := range []string{"add", "create", "update", "save", "delete", "del", "remove", "clear", "clean", "import", "upload", "batchimport", "batchupload", "batchadd", "batchdelete", "batchdel", "batchupdate", "batchregenerate", "insert", "modify", "edit", "set", "bind", "unbind", "change", "genmodel", "genmodels", "generate", "ack", "confirm", "enable", "disable", "reset", "refresh", "rename", "copy", "move", "lock", "unlock", "revoke", "cancel", "release"} {
			if strings.HasPrefix(candidate, prefix) {
				if candidate == name && prefix == "set" && leaf == "list" && strings.HasSuffix(candidate, "typelist") {
					continue
				}
				return "WRITE", "JSON", "处理函数或路由明确表示保存、生成、删除或其他写操作"
			}
		}
	}
	for _, word := range []string{"excelimport", "excelincimport", "replaceprefix", "cascadedelete", "clonertu", "assignrelease", "syncplans", "bindgraph"} {
		if strings.Contains(joined, word) {
			return "WRITE", "JSON", "处理函数包含导入、替换、克隆、绑定或发布写操作"
		}
	}
	if leaf == "clone" || leaf == "publish" || leaf == "strategyadd" {
		return "WRITE", "JSON", "资源克隆、新增或发布操作"
	}
	for _, candidate := range []string{name, leaf} {
		for _, prefix := range []string{"get", "query", "page", "list", "find", "search", "count", "statistic", "select", "load", "check", "is", "has", "graphpagequery", "graphversionpagequery", "read", "tree", "nextpointno", "nextid", "notransmitpage", "excludeexistingpage", "existpoint", "unconnectlist", "strategylist"} {
			if strings.HasPrefix(candidate, prefix) {
				if editableResource(routePath) {
					return "EDIT_QUERY", "JSON", "资源查询支持展示翻译，编辑取数使用raw原文"
				}
				return "QUERY", "JSON", "处理函数及调用命名表明查询，可配置普通展示字段"
			}
		}
	}
	if f != nil {
		summary := docText(f, "@Summary")
		for _, word := range []string{"查询", "获取", "统计", "查看"} {
			if strings.HasPrefix(summary, word) || strings.HasPrefix(summary, "分页"+word) {
				if editableResource(routePath) {
					return "EDIT_QUERY", "JSON", "资源查询支持展示翻译，编辑取数使用raw原文"
				}
				return "QUERY", "JSON", "源码注释和处理入口说明为查询，可配置普通展示字段"
			}
		}
	}
	return "UNKNOWN", "UNKNOWN", "接口用途无法仅凭静态证据可靠确认，分类仅供参考"
}

func editableResource(p string) bool {
	for _, prefix := range []string{"/config/base/", "/config/param/", "/config/scada/", "/config/calculation/", "/config/common/", "/config/forecast/model/", "/acq/", "/topoFile/", "/fileDirectory/", "/config/tree/", "/microgrid/config/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

func (s *scan) describe(service, method, p string, installer *fn, call *ast.CallExpr, handler *fn) Route {
	handlerName := "UNKNOWN"
	if handler != nil {
		handlerName = handler.decl.Name.Name
	}
	behavior, kind, reason := classify(p, handlerName, handler)
	// JSON serialization and response integration are independent of whether
	// a handler's purpose can be classified from its business name.
	if kind != "FILE" && handler != nil {
		ast.Inspect(handler.decl.Body, func(node ast.Node) bool {
			if _, ok := node.(*ast.FuncLit); ok {
				return false
			}
			if c, ok := node.(*ast.CallExpr); ok {
				if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
					switch sel.Sel.Name {
					case "WriteYfkResponse", "WriteDasResponse", "WriteApiResult", "WriteCoreResponse", "WriteResponse", "OkWithData", "SuccessWithData", "JSON", "IndentedJSON", "PureJSON":
						kind = "JSON"
					}
				}
			}
			return true
		})
	}
	moduleCode := strings.Trim(path.Dir(p), "/")
	if moduleCode == "." {
		moduleCode = "root"
	}
	moduleName := docText(handler, "@Tags")
	if moduleName == "" {
		moduleName = moduleCode
	}
	r := Route{ID: stableID(service, method, p), ServiceCode: service, ServiceName: serviceNames[service], ModuleCode: moduleCode, ModuleName: moduleName, HTTPMethod: method, RoutePattern: p, Title: title(handler, handlerName), Behavior: behavior, ResponseKind: kind, ReviewStatus: "NOT_REQUIRED", Reason: reason, SourcePath: installer.source.rel, SourceLine: s.fset.Position(call.Pos()).Line, Handler: handlerName, Fields: []Field{}}
	if reviewed, evidence, ok := auditedBehavior(service, method, p); ok && handler != nil {
		r.Behavior = reviewed
		r.ReviewStatus = "SOURCE_REVIEWED"
		r.Reason = evidence
		if reviewed == "QUERY" || reviewed == "EDIT_QUERY" {
			r.Reason = "查询响应可配置普通展示字段；编辑取数使用raw原文"
		}
	}
	if kind == "FILE" {
		r.Fields = []Field{s.unknownField(r, "data", "UNKNOWN", "文件、SVG、Excel或流式内容尚未接入JSON响应翻译", installer.source, call.Pos())}
		return r
	}
	if handler != nil {
		r.Fields = s.responseFields(r, handler)
	}
	if r.ResponseKind == "UNKNOWN" {
		for _, field := range r.Fields {
			if field.Connected {
				r.ResponseKind = "JSON"
				r.Reason = "接口用途暂未分类；成功响应已接入公共JSON出口"
				break
			}
		}
	}
	if len(r.Fields) == 0 {
		r.Fields = []Field{s.unknownField(r, "data", "UNKNOWN", "未找到可靠的成功响应类型；接口已列入目录，字段待核实", installer.source, call.Pos())}
	}
	sort.Slice(r.Fields, func(i, j int) bool { return r.Fields[i].FieldPath < r.Fields[j].FieldPath })
	return r
}

// Known operation classifications correct ambiguous names; these entries do not grant field permissions.
func auditedBehavior(service, method, p string) (string, string, bool) {
	key := service + " " + method + " " + p
	audited := map[string][2]string{
		"das-dispatch-server GET /yfkAdapter/transformerPowerLine":                    {"QUERY", "TransformerPowerLine读取历史测量点，不发调控指令"},
		"das-dispatch-server POST /balance/mockBalance":                               {"CONTROL", "MockBalance执行模拟并发布MQTT消息"},
		"das-dispatch-server POST /balance/mockBalanceVol":                            {"CONTROL", "MockBalanceVol执行模拟并发布MQTT消息"},
		"das-dispatch-server POST /lineBalance/mockLineBalance":                       {"CONTROL", "MockLineBalance发起馈线模拟并记录结果"},
		"das-dispatch-server POST /lineBalance/mockLineBalancePlus":                   {"CONTROL", "MockLineBalancePlus发起模拟并发布结果"},
		"das-fault-server POST /basic/section/manualSaveSection":                      {"WRITE", "ManualSaveSection保存运行断面"},
		"das-fault-server GET /basic/section/status":                                  {"QUERY", "Status读取断面遥信并计算响应副本中的电气岛"},
		"das-fault-server GET /feeder/monitor":                                        {"QUERY", "Monitor读取恢复记录和操作日志供页面展示"},
		"das-fault-server GET /feeder/faultSimulationLogInfo":                         {"QUERY", "FaultSimulationLogInfo读取模拟记录和拓扑组装报告"},
		"das-fault-server GET /feeder/faultSimulationLogInfoByFaultId":                {"QUERY", "FaultSimulationLogInfoByFaultId读取恢复记录组装报告"},
		"das-fault-server GET /feeder/faultLogInfoByFaultId":                          {"QUERY", "FaultLogInfoByFaultId读取恢复记录及开关动作日志"},
		"das-fault-server GET /feeder/faultSimulation":                                {"CONTROL", "FaultSimulation执行故障模拟流程"},
		"das-fault-server GET /feeder/monitorDriveWithEquipment":                      {"CONTROL", "MonitorDriveWithEquipment推送开关变位消息"},
		"das-forecast-server GET /config/forecast/accuracy/calculateDailyAccuracy":    {"WRITE", "CalculateDailyAccuracy写入预测准确率记录"},
		"das-forecast-server POST /config/forecast/data/decomposeLoadCurve":           {"QUERY", "DecomposeLoadCurve只读本地历史并返回数值分解结果"},
		"das-forecast-server POST /config/forecast/data/manualPredict":                {"CONTROL", "ManualPredict主动调用外部预测操作"},
		"das-forecast-server GET /config/forecast/model/manualPredict":                {"CONTROL", "ManualPredict主动调用外部预测操作"},
		"das-forecast-server POST /config/forecast/model/manualPredictExcel":          {"CONTROL", "ManualPredictWithExcel使用上传文件调用预测操作"},
		"das-graph-server GET /color/powerTrace":                                      {"QUERY", "PowerTrace读取拓扑并返回供电路径"},
		"das-graph-server POST /snap/snapIslandColor":                                 {"QUERY", "SnapIslandColor读取断面并对响应使用的图副本着色"},
		"das-config-server GET /auto/balance/overview":                                {"QUERY", "只读储能运行概览，不发调控命令"},
		"das-config-server GET /auto/balance/storage-status":                          {"QUERY", "只读储能状态及名称，不改变运行状态"},
		"das-config-server GET /common/dataquery/statistics/chargingList":             {"QUERY", "只读充电站用户列表及统计"},
		"das-config-server GET /monitor/feeder/radioAreaList":                         {"QUERY", "只读馈线关联台区展示列表"},
		"das-config-server GET /monitor/feeder/lineOperatingByFeederMrid":             {"QUERY", "只读馈线运行指标，状态业务值仍受字段保护"},
		"das-config-server GET /alarm/history/page":                                   {"QUERY", "HistoryAlarmController.Page → HistoryAlarmService.Page；只读历史告警分页"},
		"das-config-server POST /alarm/history/pageByMrids":                           {"QUERY", "HistoryAlarmController.PageByMrids → HistoryAlarmService.PageByMrids；POST只读分页"},
		"das-config-server POST /alarm/history/queryHistoryAlarmPage":                 {"QUERY", "HistoryAlarmController.QueryHistoryAlarmPage → Service.QueryHistoryAlarmPage → Repository.QueryHistoryAlarmPage；分页副本content来自t_history_alarm.content，确认按ID更新不使用展示文字"},
		"das-config-server POST /alarm/history/queryHistoryAlarmByDeviceMrid":         {"QUERY", "HistoryAlarmController.QueryHistoryAlarmByDeviceMrid → HistoryAlarmService.QueryHistoryAlarmByDeviceMrid；只读告警"},
		"das-config-server POST /alarm/history/queryHistoryAlarmListByFeederId":       {"QUERY", "HistoryAlarmController.QueryHistoryAlarmListByFeederId → HistoryAlarmService.QueryHistoryAlarmListByFeederId；只读告警"},
		"das-config-server GET /alarm/history/queryHistoryAlarm":                      {"QUERY", "HistoryAlarmController.QueryHistoryAlarm → Service.QueryHistoryAlarm → Repository.QueryHistoryAlarm；只读历史告警查询，展示字段由维护人员选择"},
		"das-config-server POST /config/base/feeder/pageNew":                          {"EDIT_QUERY", "FeederController.PageNew → FeederService.PageNew；分页查询结果用于编辑表单，编辑取数使用raw原文"},
		"das-config-server GET /config/base/equipment/page":                           {"EDIT_QUERY", "EquipmentController.PageOneNew别名 → equipmentService.PageOneNew → Repository.PageOneNew；设备行用于编辑，展示字段由维护人员选择，编辑取数使用raw原文"},
		"das-config-server GET /config/base/equipment/pageOneNew":                     {"EDIT_QUERY", "EquipmentController.PageOneNew → equipmentService.PageOneNew → Repository.PageOneNew；列表字符串由维护人员选择翻译，编辑必须重新读取raw原文"},
		"das-config-server GET /common/dataquery/realtime/getEquipmentFiveValue":      {"QUERY", "RealtimeDataQueryController.getEquipmentFiveValue → realtimeDataQueryService.GetEquipmentFiveValue；点表名称和类型字典说明生成FiveValueDate展示副本，实时值来自Redis；前端按MRID另取编辑详情"},
		"das-config-server GET /config/base/equipmentType/list":                       {"EDIT_QUERY", "equipmentTypeController.ListType → EquipmentTypeService.List；设备页面按类型ID映射name，编辑须使用raw，各接口独立配置展示字段"},
		"das-config-server GET /acq/rtu/listExcept12":                                 {"EDIT_QUERY", "AcqRtuController.ListExcept12 → acqRtuService.ListExcept12 → Repository.ListExcept12；设备页面按RTU MRID映射name，编辑须使用raw"},
		"das-config-server GET /config/base/station/list":                             {"EDIT_QUERY", "StationController.List → stationService.List → Repository.List；设备详情按MRID映射厂站名称，编辑须使用raw"},
		"das-config-server GET /config/base/feeder/list":                              {"EDIT_QUERY", "FeederController.List → feederService.List → Repository.List；设备详情按MRID映射馈线名称，编辑须使用raw"},
		"das-config-server GET /config/base/baseRadioArea/list":                       {"EDIT_QUERY", "RadioAreaController.List → radioAreaService.List → Repository.List；设备详情按MRID映射台区名称，编辑须使用raw"},
		"das-config-server GET /config/base/equipment/pageSecondNew":                  {"EDIT_QUERY", "EquipmentController.PageSecondNew → equipmentService.PageSecondNew → Repository.PageSecondNew；设备行用于编辑，字符串由维护人员选择，编辑取数使用raw原文"},
		"das-config-server GET /config/base/equipment/listVo":                         {"EDIT_QUERY", "EquipmentController.ListVo → equipmentService.ListVo → Repository.PageVO；详情用于编辑和防误关联，展示字段由维护人员选择；内部yfkclient请求raw"},
		"das-config-server GET /config/base/equipment/clone":                          {"EDIT_QUERY", "EquipmentController.Clone → equipmentService.Clone；只读PageVO后在返回副本生成MRID和克隆名称，尚未入库，属于编辑取数"},
		"das-config-server GET /config/base/equipment/updateEquipmentOperationStatus": {"WRITE", "EquipmentController.UpdateEquipmentOperationStatus → EquipmentService.UpdateEquipmentOperationStatus；GET实际更新运行状态"},
		"das-basic-server POST /hisOperation/getHisOperateData":                       {"QUERY", "HistoryController.getHisOperateData → HistoryOperateService.GetHistoryOperatePage；只读操作历史分页"},
		"das-basic-server POST /hisOperation/getHisOperateList":                       {"QUERY", "HistoryController.getHisOperateList → HistoryOperateService.GetHistoryOperateList；POST只读操作历史"},
		"das-basic-server GET /hisOperation/getHisOperateById":                        {"QUERY", "HistoryController.getHisOperateById → HistoryOperateService.GetHistoryOperateById；只读操作历史详情"},
		"das-dispatch-server GET /balance/getLastParam":                               {"QUERY", "BalanceConfigController.GetLastParam → BalanceConfigService.GetLastParam；参数只读查询"},
		"das-dispatch-server GET /balance/getLastNetParam":                            {"QUERY", "BalanceConfigController.GetLastNetParam → BalanceConfigService.GetLastNetParam；区域参数只读查询"},
		"das-dispatch-server GET /balance/getVoltageInfo":                             {"QUERY", "BalanceConfigController.GetVoltageInfo → BalanceConfigService.GetVoltageInfo；电压信息只读查询"},
		"das-dispatch-server GET /balance/getTransformerInfo":                         {"QUERY", "BalanceConfigController.GetTransformerInfo → BalanceConfigService.GetTransformerInfo；负载信息只读查询"},
		"das-dispatch-server GET /balance/getControlList":                             {"QUERY", "BalanceConfigController.GetControlList → BalanceConfigService.GetControlList；查询可调设备，不发指令"},
		"das-dispatch-server GET /balance/getHistoryLineParam":                        {"QUERY", "BalanceConfigController.GetHistoryLineParam → LineBalanceService.GetHistoryLineParam；查询历史馈线参数"},
		"das-dispatch-server GET /simulation/log/saveSimulationLog":                   {"WRITE", "SimulationLogController.SaveSimulationLog → SimulationLogService.SaveSimulationLog；GET保存仿真记录"},
		"das-fault-server POST /faultRecoveryRecord/queryFaultRecoveryRecordPage":     {"QUERY", "FaultRecoveryRecordController.queryFaultRecoveryRecordPage → FaultRecoveryRecordService.QueryFaultRecoveryRecordPage；POST只读自愈记录"},
		"das-fault-server GET /faultRecoveryRecord/queryExecutingRecoveryRecordList":  {"QUERY", "FaultRecoveryRecordController.queryExecutingRecoveryRecordList → FaultRecoveryRecordService.QueryExecutingRecoveryRecordList；查询执行中记录"},
		"das-graph-server POST /topoGraph/graphPageQuery":                             {"QUERY", "TopoGraphController.graphPageQuery → TopoGraphService.GraphPageQuery；POST只读图形分页"},
		"das-graph-server GET /topoGraph/getGraphList":                                {"QUERY", "TopoGraphController.getGraphList → TopoGraphService.GetGraphList → TopoGraphRepository.List；只读图形列表，固定枚举说明仅在响应副本中本地化"},
		"das-graph-server GET /topoGraph/getGraphInfoByGraphId":                       {"QUERY", "TopoGraphController.getGraphInfoByGraphId → TopoGraphService.GetByIds → TopoGraphRepository.GetByIds；只读图形详情，固定枚举说明不开放动态翻译"},
		"das-graph-server POST /file/graphVersionPageQuery":                           {"QUERY", "topoFileController.GraphVersionPageQuery → TopoFileService.GraphVersionPageQuery → TopoGraphRepository.GetById与TopoFileRepository.Page；POST只读图形版本分页"},
		"das-graph-server GET /fileDirectory/tree":                                    {"QUERY", "FileDirectoryController.Tree → FileDirectoryService.Tree → FileDirectoryRepository.ListTreeVOs；只读目录树，可执行路径中的字符串由维护人员选择，递归路径须符合技术能力"},
		"das-graph-server GET /topoGraph/cleanGraph":                                  {"WRITE", "TopoGraphController.cleanGraph → TopoGraphService.CleanGraphModel；GET实际清理模型"},
		"das-forecast-server GET /config/forecast/model/get":                          {"EDIT_QUERY", "ForecastModelController.Get → ForecastModelService.Get → GORM；模型详情用于编辑，展示字符串由维护人员选择，编辑取数使用raw原文"},
		"das-forecast-server GET /config/forecast/model/page":                         {"EDIT_QUERY", "ForecastModelController.Page → ForecastModelService.Page；模型资源用于编辑，展示字符串由维护人员选择，编辑取数使用raw原文"},
		"das-forecast-server GET /config/forecast/data/get":                           {"QUERY", "ForecastDataController.Get → ForecastDataService.Get → GORM；按ID和月份只读预测数据，字符串由维护人员选择，数值保持原值"},
		"das-forecast-server POST /config/forecast/data/list":                         {"QUERY", "ForecastDataController.List → ForecastDataService.List → GORM；POST跨月只读预测数据，仅适配固定错误提示"},
		"das-forecast-server POST /config/forecast/data/statisticsData":               {"QUERY", "ForecastDataController.StatisticsData → ForecastDataService.Statistics → GORM；只读月表聚合及模型信息，不触发预测或训练"},
		"das-forecast-server POST /config/forecast/weather/list":                      {"QUERY", "forecastWeatherController.List → WeatherDataService.List → GORM；只读预测或实测天气月表，字符串由维护人员选择，数值保持原值"},
		"das-forecast-server POST /config/forecast/accuracy/list":                     {"QUERY", "forecastAccuracyController.List → ForecastAccuracyService.List → GORM；只读历史准确率，不执行准确率计算任务"},
		"das-forecast-server GET /config/forecast/model/delete":                       {"WRITE", "ForecastModelController.Delete → ForecastModelService.Delete；GET删除模型及关联文件"},
		"das-forecast-server GET /config/forecast/model/train":                        {"CONTROL", "ForecastModelController.Train → ForecastModelService.Train；GET触发外部模型训练"},
		"das-forecast-server GET /config/forecast/model/apply":                        {"CONTROL", "ForecastModelController.Apply → ForecastModelService.Apply；GET修改模型应用状态及时间"},
		"das-forecast-server GET /config/forecast/model/excel/download":               {"FILE", "ForecastModelController.DownloadExcel；下载Excel文件"},
	}
	value, ok := audited[key]
	return value[0], value[1], ok
}

func (s *scan) unknownField(r Route, p, kind, reason string, src *source, pos token.Pos) Field {
	f := Field{ID: stableID(r.ID, p), Name: path.Base(p), FieldPath: p, ValueType: kind, ReviewStatus: "UNKNOWN", Reason: reason}
	if src != nil {
		f.SourcePath = src.rel
		f.SourceLine = s.fset.Position(pos).Line
	}
	return f
}

func (s *scan) responseFields(r Route, f *fn) []Field {
	env := s.environment(f)
	byPath := map[string]Field{}
	observe := func(expression ast.Expr, env map[string]typ) {
		ast.Inspect(expression, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			dataIndex := -1
			prefix := "data"
			switch sel.Sel.Name {
			case "WriteYfkResponse", "WriteDasResponse", "WriteApiResult", "WriteCoreResponse", "WriteResponse":
				if len(call.Args) >= 3 {
					dataIndex = 2
				}
			case "OkWithData", "SuccessWithData":
				if len(call.Args) >= 2 {
					dataIndex = 1
				}
			case "JSON", "IndentedJSON", "PureJSON":
				if len(call.Args) >= 2 {
					if !successStatus(call.Args[0]) {
						return true
					}
					dataIndex = 1
					prefix = ""
				}
			}
			if dataIndex < 0 {
				return true
			}
			expr := call.Args[dataIndex]
			if id, ok := expr.(*ast.Ident); ok && id.Name == "nil" {
				return true
			}
			fields := s.exprFields(r, f.source, expr, prefix, env, 0)
			if declared := s.declaredResponseFields(r, f, expr, prefix, env); len(declared) > 0 {
				fields = declared
			}
			if reviewed := s.historyOperatePageFields(r, f, expr, prefix, env); len(reviewed) > 0 {
				fields = reviewed
			}
			for _, field := range fields {
				field.Connected = commonResponseCall(f.source, sel)
				if field.CanTranslate && !field.Connected {
					field.Reason = "响应出口未接入公共翻译；字段可识别，需接入公共JSON响应方法"
				}
				if prior, ok := byPath[field.FieldPath]; !ok {
					byPath[field.FieldPath] = field
				} else if prior.ValueType != field.ValueType || prior.Connected != field.Connected || prior.CanTranslate != field.CanTranslate {
					// A route with different success shapes/exits/field semantics must not claim that
					// a published field can always be translated.
					prior.CanTranslate, prior.Connected = false, false
					prior.Reason = "成功响应分支的字段类型、翻译能力或响应出口不一致"
					byPath[field.FieldPath] = prior
				}
			}
			return true
		})
	}
	s.walkShapeBlock(f.source, f.decl.Body.List, env, func(*ast.ReturnStmt, map[string]typ) {}, 0, observe)
	fields := make([]Field, 0, len(byPath))
	for _, field := range byPath {
		fields = append(fields, field)
	}
	return fields
}

// The reviewed history page has an interface{} result. Follow only its exact
// controller/service pair and unique concrete page return, rather than assigning
// a shape to arbitrary interface{} values or other methods of the same service.
func (s *scan) historyOperatePageFields(r Route, controller *fn, e ast.Expr, prefix string, env map[string]typ) []Field {
	if r.ServiceCode != "das-basic-server" || r.HTTPMethod != "POST" || r.RoutePattern != "/hisOperation/getHisOperateData" || r.Behavior != "QUERY" || controller.source.rel != "internal/das-basic-server/controller/history_controller.go" {
		return nil
	}
	result, ok := e.(*ast.Ident)
	if !ok {
		return nil
	}
	assignments, valid := 0, false
	ast.Inspect(controller.decl.Body, func(n ast.Node) bool {
		a, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for index, lhs := range a.Lhs {
			id, ok := lhs.(*ast.Ident)
			if !ok || id.Name != result.Name {
				continue
			}
			assignments++
			if index != 0 || len(a.Rhs) != 1 {
				continue
			}
			call, ok := a.Rhs[0].(*ast.CallExpr)
			if !ok {
				continue
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if ok && sel.Sel.Name == "GetHistoryOperatePage" {
				// Constructor tracing can resolve the interface to its concrete
				// implementation. Both identify the same reviewed service method.
				receiver := s.namedKey(s.shapeBase(s.infer(controller.source, sel.X, env, 0)))
				valid = receiver == module+"internal/das-basic-server/service.HistoryOperateService" || receiver == module+"internal/das-basic-server/service.historyOperateService"
			}
		}
		return true
	})
	if assignments != 1 || !valid {
		return nil
	}
	implementation := s.methods[module+"internal/das-basic-server/service.historyOperateService.GetHistoryOperatePage"]
	if implementation == nil || implementation.source.rel != "internal/das-basic-server/service/history_operate_service.go" {
		return nil
	}
	local := s.environment(implementation)
	var fields []Field
	returns, uncertain := 0, false
	ast.Inspect(implementation.decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			s.assign(implementation.source, n, local)
		case *ast.ReturnStmt:
			if len(n.Results) == 0 {
				uncertain = true
				break
			}
			if id, ok := n.Results[0].(*ast.Ident); ok && id.Name == "nil" {
				break
			}
			returns++
			call, ok := n.Results[0].(*ast.CallExpr)
			if !ok || len(call.Args) != 4 {
				uncertain = true
				break
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "WrapDasResponsePage2" {
				uncertain = true
				break
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || implementation.source.imports[pkg.Name] != module+"internal/pkg/response" {
				uncertain = true
				break
			}
			items := s.shapeBase(s.infer(implementation.source, call.Args[0], local, 0))
			array, ok := items.expr.(*ast.ArrayType)
			if !ok || s.namedKey(typ{items.source, array.Elt}) != module+"internal/das-basic-server/api.HistoryOperateVO" {
				uncertain = true
				break
			}
			fields = s.exprFields(r, implementation.source, call, prefix, local, 0)
		}
		return true
	})
	if uncertain || returns != 1 {
		return nil
	}
	return fields
}

func successStatus(e ast.Expr) bool {
	if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.INT {
		v, err := strconv.Atoi(lit.Value)
		return err == nil && v >= 200 && v < 300
	}
	if sel, ok := e.(*ast.SelectorExpr); ok {
		switch sel.Sel.Name {
		case "StatusOK", "StatusCreated", "StatusAccepted", "StatusNoContent", "StatusPartialContent":
			return true
		}
		return false
	}
	// A dynamic status cannot establish a successful response shape.
	return false
}

func (s *scan) exprFields(r Route, src *source, e ast.Expr, p string, env map[string]typ, depth int) []Field {
	if depth > 64 || len(strings.Split(p, ".")) > fieldpath.MaxSegments || len(p) > fieldpath.MaxBytes {
		return nil
	}
	if call, ok := e.(*ast.CallExpr); ok {
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && len(call.Args) > 0 {
			switch sel.Sel.Name {
			case "WrapDasResponsePage", "WrapDasResponsePage2":
				key := "rows"
				if sel.Sel.Name == "WrapDasResponsePage2" {
					key = "records"
				}
				return s.exprFields(r, src, call.Args[0], p+"."+key, env, depth+1)
			}
		}
	}
	if unary, ok := e.(*ast.UnaryExpr); ok {
		return s.exprFields(r, src, unary.X, p, env, depth+1)
	}
	if composite, ok := e.(*ast.CompositeLit); ok {
		isMap := false
		switch t := composite.Type.(type) {
		case *ast.MapType:
			isMap = true
		case *ast.SelectorExpr:
			if id, ok := t.X.(*ast.Ident); ok && src.imports[id.Name] == "github.com/gin-gonic/gin" && t.Sel.Name == "H" {
				isMap = true
			}
		}
		if isMap {
			var fields []Field
			for _, elt := range composite.Elts {
				kv, ok := elt.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				key, ok := s.str(src, kv.Key)
				if !ok {
					continue
				}
				at := key
				if p != "" {
					at = p + "." + key
				}
				fields = append(fields, s.exprFields(r, src, kv.Value, at, env, depth+1)...)
			}
			if len(fields) > 0 {
				return fields
			}
			// A typed map literal with dynamic keys (or no entries) still has a
			// usable value contract. Preserve existing fixed-key literal paths.
			return s.typeFields(r, typ{src, composite.Type}, p, 0, map[string]bool{}, src, e.Pos())
		}
	}
	t := s.infer(src, e, env, 0)
	return s.typeFields(r, t, p, 0, map[string]bool{}, src, e.Pos())
}

func (s *scan) typeFields(r Route, t typ, p string, depth int, seen map[string]bool, evidence *source, pos token.Pos) []Field {
	if depth > 64 || len(strings.Split(p, ".")) > fieldpath.MaxSegments || len(p) > fieldpath.MaxBytes {
		return []Field{s.unknownField(r, p, "UNKNOWN", "响应路径超过16段或255字节，不支持该结构", evidence, pos)}
	}
	key := s.namedKey(t)
	if key != "" {
		prior := seen[key]
		if prior && !recursiveChildPath(p) {
			return []Field{s.unknownField(r, p, "UNKNOWN", "递归响应类型不支持自动展开", evidence, pos)}
		}
		seen[key] = true
		defer func() {
			if prior {
				seen[key] = true
			} else {
				delete(seen, key)
			}
		}()
	}
	shape := s.shape(t)
	if shape != nil && shape.conflict != "" {
		return []Field{s.unknownField(r, p, "UNKNOWN", shape.conflict, evidence, pos)}
	}
	if s.hasCustomJSONMarshaler(s.shapeBase(t), map[string]bool{}) {
		if s.customJSONReturnsString(s.shapeBase(t)) {
			return []Field{s.reviewField(r, p, "string", evidence, pos)}
		}
		return []Field{s.unknownField(r, p, "UNKNOWN", "自定义JSON序列化的实际响应形状无法静态确定", evidence, pos)}
	}
	t = s.expand(t, 0)
	switch n := t.expr.(type) {
	case *ast.ArrayType:
		element := typ{t.source, n.Elt}
		if shape != nil && shape.element != nil {
			element = *shape.element
		}
		return s.typeFields(r, element, p+"[*]", depth+1, seen, evidence, pos)
	case *ast.StructType:
		var fields []Field
		for _, field := range n.Fields.List {
			name := ""
			if len(field.Names) > 0 {
				name = field.Names[0].Name
				if !ast.IsExported(name) {
					continue
				}
			}
			if field.Tag != nil {
				tag, _ := strconv.Unquote(field.Tag.Value)
				if jsonName, ok := reflect.StructTag(tag).Lookup("json"); ok {
					name = strings.Split(jsonName, ",")[0]
					if name == "-" {
						continue
					}
				}
			}
			if len(field.Names) == 0 && name == "" {
				fields = append(fields, s.typeFields(r, typ{t.source, field.Type}, p, depth+1, seen, t.source, field.Pos())...)
				continue
			}
			if name == "" && len(field.Names) > 0 {
				name = field.Names[0].Name
			}
			at := name
			if p != "" {
				at = p + "." + name
			}
			nested := s.typeFields(r, s.jsonStructField(t, field, shape), at, depth+1, seen, t.source, field.Pos())
			for i := range nested {
				if nested[i].FieldPath == at {
					if field.Doc != nil && strings.TrimSpace(field.Doc.Text()) != "" {
						nested[i].Name = strings.TrimSpace(field.Doc.Text())
					} else if field.Comment != nil {
						nested[i].Name = strings.TrimSpace(field.Comment.Text())
					}
				}
			}
			fields = append(fields, nested...)
		}
		return fields
	case *ast.Ident:
		kind := "UNKNOWN"
		switch n.Name {
		case "string":
			kind = "string"
		case "bool":
			kind = "boolean"
		case "byte", "rune", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "float32", "float64", "number":
			kind = "number"
		}
		return []Field{s.reviewField(r, p, kind, evidence, pos)}
	case *ast.MapType:
		if !s.jsonMapKeySupported(typ{t.source, n.Key}) {
			return []Field{s.unknownField(r, p+".*", "UNKNOWN", "Map键的JSON对象编码无法静态确定", evidence, pos)}
		}
		value := typ{t.source, n.Value}
		if shape != nil && shape.element != nil {
			value = *shape.element
		}
		return s.typeFields(r, value, p+".*", depth+1, seen, evidence, pos)
	case *ast.SelectorExpr:
		if id, ok := n.X.(*ast.Ident); ok && t.source != nil && t.source.imports[id.Name] == "time" && n.Sel.Name == "Time" {
			return []Field{s.reviewField(r, p, "string", evidence, pos)}
		}
	}
	return []Field{s.unknownField(r, p, "UNKNOWN", "接口或动态返回值无法静态确定JSON形状，保持原值", evidence, pos)}
}

func (s *scan) reviewField(r Route, p, kind string, src *source, pos token.Pos) Field {
	f := s.unknownField(r, p, kind, "响应字段类型无法静态识别", src, pos)
	f.Name = strings.TrimSuffix(p[strings.LastIndex(p, ".")+1:], "[*]")
	f.ReviewStatus = "NOT_REQUIRED"
	if kind != "string" {
		f.Reason = "非字符串字段保持原值"
		return f
	}
	if fieldpath.Validate(p) != nil {
		f.Reason = "不支持该字段路径：必须符合公共响应路径语法及深度、长度限制"
		return f
	}
	// Legacy identities are compatibility metadata, never a whitelist. Every
	// other identified string field gets an automatic route/field identity.
	resource, fieldCode, legacy := legacyFieldIdentity(r, p, src, pos)
	if !legacy {
		resource, fieldCode = "route."+r.ID, "field."+f.ID
	}
	f.ResourceCode, f.FieldCode, f.SourceLang = resource, fieldCode, "zh-CN"
	f.CanTranslate = true
	f.Reason = "已识别的JSON字符串，可按需勾选；仅翻译响应副本，新增字段默认关闭"
	return f
}

// Preserve only previously used identities; these branches do not decide which
// ordinary fields may translate. New fields never need an entry here.
func legacyFieldIdentity(r Route, p string, src *source, pos token.Pos) (string, string, bool) {
	if resource, field, ok := legacyDevicePageIdentity(r, p, src, pos); ok {
		return resource, field, true
	}
	if legacyHistoryOperateContentIdentity(r, p, src, pos) {
		return "t_history_operate", "content", true
	}
	if resource, field, ok := legacyEquipmentDescriptionIdentity(r, p, src, pos); ok {
		return resource, field, true
	}
	modelContent := src != nil && strings.Contains(src.rel, "/model/") && strings.Contains(src.rel, "t_history_alarm")
	pageContent := src != nil && src.rel == "internal/das-config-server/api/alarm_vo.go" && r.HTTPMethod == "POST" && r.RoutePattern == "/alarm/history/queryHistoryAlarmPage" && p == "data.records[*].content"
	if legacyHistoryAlarmLocation(r, p) && (modelContent || pageContent) {
		return "t_history_alarm", "content", true
	}
	return "", "", false
}
func legacyHistoryOperateContentIdentity(r Route, fieldPath string, src *source, pos token.Pos) bool {
	if r.ServiceCode != "das-basic-server" || r.Behavior != "QUERY" || src == nil || src.rel != "internal/das-basic-server/api/history_operate.go" || !declaredStructField(src, "HistoryOperateVO", "Content", pos) {
		return false
	}
	switch r.HTTPMethod + " " + r.RoutePattern {
	case "POST /hisOperation/getHisOperateData":
		return fieldPath == "data.records[*].content"
	case "POST /hisOperation/getHisOperateList":
		return fieldPath == "data[*].content"
	case "GET /hisOperation/getHisOperateById":
		return fieldPath == "data.content"
	default:
		return false
	}
}

func legacyEquipmentDescriptionIdentity(r Route, fieldPath string, src *source, pos token.Pos) (string, string, bool) {
	if r.ServiceCode != "das-config-server" || r.HTTPMethod != "GET" || r.Behavior != "EDIT_QUERY" || src == nil || src.rel != "internal/das-config-server/api/equipment/equipment_vo.go" {
		return "", "", false
	}
	var resource, fieldCode, member string
	switch r.RoutePattern + " " + fieldPath {
	case "/config/base/equipment/page data[*].equipmentTypeDescription", "/config/base/equipment/pageOneNew data[*].equipmentTypeDescription", "/config/base/equipment/pageSecondNew data[*].equipmentTypeDescription":
		resource, fieldCode, member = "t_base_equipment_type", "name", "EquipmentTypeDescription"
	case "/config/base/equipment/pageSecondNew data[*].professionTypeDescription", "/config/base/equipment/listVo data.professionTypeDescription":
		resource, fieldCode, member = "t_base_profession_type", "description", "ProfessionTypeDescription"
	case "/config/base/equipment/listVo data.equipmentTypeDescription":
		resource, fieldCode, member = "t_base_equipment_type", "description", "EquipmentTypeDescription"
	case "/config/base/equipment/listVo data.equipmentClassDescription":
		resource, fieldCode, member = "t_base_equipment_class", "description", "EquipmentClassDescription"
	default:
		return "", "", false
	}
	if !declaredStructField(src, "EquipmentPageVO", member, pos) {
		return "", "", false
	}
	return resource, fieldCode, true
}

func declaredStructField(src *source, typeName, member string, pos token.Pos) bool {
	if src == nil || src.file == nil || pos == token.NoPos {
		return false
	}
	for _, decl := range src.file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range group.Specs {
			named, ok := spec.(*ast.TypeSpec)
			if !ok || named.Name.Name != typeName {
				continue
			}
			body, ok := named.Type.(*ast.StructType)
			if !ok {
				return false
			}
			for _, field := range body.Fields.List {
				if pos < field.Pos() || pos > field.End() {
					continue
				}
				for _, name := range field.Names {
					if name.Name == member {
						return true
					}
				}
			}
		}
	}
	return false
}

// The six original alarm locations retain their existing translation identity.
func legacyHistoryAlarmLocation(r Route, fieldPath string) bool {
	if r.ServiceCode != "das-config-server" {
		return false
	}
	switch r.HTTPMethod + " " + r.RoutePattern {
	case "GET /alarm/history/page", "POST /alarm/history/pageByMrids", "POST /alarm/history/queryHistoryAlarmPage":
		return fieldPath == "data.records[*].content"
	case "GET /alarm/history/queryHistoryAlarm", "POST /alarm/history/queryHistoryAlarmByDeviceMrid", "POST /alarm/history/queryHistoryAlarmListByFeederId":
		return fieldPath == "data[*].content"
	default:
		return false
	}
}

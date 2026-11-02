package scanner

import "go/ast"

// Build-time shape declarations fill gaps that a Go return type cannot express.
// They add selectable catalog candidates only, never enabled runtime rules.
// Dynamic endpoints can instead use the central manual-field directory.
type responseShapeDeclaration struct {
	service, method, route, handler, source string
	stringMapDepth                          int
	fields                                  []string
}

var responseShapeDeclarations = []responseShapeDeclaration{
	{
		service: "das-graph-server", method: "GET", route: "/graph/getEquipmentContainerMap",
		handler: "getEquipmentContainerMap", source: "internal/das-graph-server/controller/topo_analysis_controller.go",
		// Source: topoAnalysisService.GetEquipmentContainerMap in
		// internal/das-graph-server/service/topo_analysis_service.go constructs
		// each inner map by assigning only the literal keys id/name/type.
		// Keeping those object members explicit avoids a broad data.*.* rule.
		stringMapDepth: 2,
		fields:         []string{"data.*.id", "data.*.name", "data.*.type"},
	},
}

func (s *scan) declaredResponseFields(r Route, handler *fn, value ast.Expr, prefix string, env map[string]typ) []Field {
	if handler == nil || prefix != "data" {
		return nil
	}
	for _, declaration := range responseShapeDeclarations {
		if r.ServiceCode != declaration.service || r.HTTPMethod != declaration.method || r.RoutePattern != declaration.route ||
			handler.decl.Name.Name != declaration.handler || handler.source.rel != declaration.source {
			continue
		}
		if !s.hasStringMapShape(s.infer(handler.source, value, env, 0), declaration.stringMapDepth) {
			return nil
		}
		fields := make([]Field, 0, len(declaration.fields))
		for _, path := range declaration.fields {
			field := s.reviewField(r, path, "string", handler.source, value.Pos())
			if field.CanTranslate {
				field.Reason = "构建期固定键响应声明；可按需勾选，新增字段默认关闭"
			}
			fields = append(fields, field)
		}
		return fields
	}
	return nil
}

func (s *scan) hasStringMapShape(t typ, depth int) bool {
	if s.hasCustomJSONMarshaler(t, map[string]bool{}) {
		return false
	}
	t = s.expand(t, 0)
	if depth == 0 {
		ident, ok := t.expr.(*ast.Ident)
		return ok && ident.Name == "string"
	}
	value, ok := t.expr.(*ast.MapType)
	if !ok {
		return false
	}
	return s.jsonMapKeyKind(typ{t.source, value.Key}) == "string" && s.hasStringMapShape(typ{t.source, value.Value}, depth-1)
}

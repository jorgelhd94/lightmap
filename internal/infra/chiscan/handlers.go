package chiscan

import (
	"go/ast"
	"strings"

	"github.com/jorgelhd94/lightmap/internal/domain/endpoints"
)

// A route names its handler as an expression — deps.PayoutHandler.CreateBankPayout — and the
// citation it carries is where the route is registered, not where the handler is written. Reading
// the trace then costs a search, and in a real codebase the same method name sits on the handler,
// the service, the provider client and the portal handler; picking the wrong one sends a whole
// trace down a path that reads perfectly well.
//
// The resolution is syntactic and needs no types: the deps struct says what PayoutHandler is, and
// the method is declared on that type.
type handlerIndex struct {
	// struct type name -> field name -> the field's type name
	fields map[string]map[string]string
	// receiver type name -> method name -> where it is declared
	methods map[string]map[string]endpoints.Location
}

func newHandlerIndex() *handlerIndex {
	return &handlerIndex{
		fields:  map[string]map[string]string{},
		methods: map[string]map[string]endpoints.Location{},
	}
}

func (h *handlerIndex) read(s *scan, file *ast.File) {
	for _, decl := range file.Decls {
		switch node := decl.(type) {
		case *ast.GenDecl:
			h.structs(node)
		case *ast.FuncDecl:
			h.method(s, node)
		}
	}
}

func (h *handlerIndex) structs(gen *ast.GenDecl) {
	for _, spec := range gen.Specs {
		typeSpec, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		structType, ok := typeSpec.Type.(*ast.StructType)
		if !ok || structType.Fields == nil {
			continue
		}

		fields := map[string]string{}
		for _, field := range structType.Fields.List {
			name := typeName(field.Type)
			if name == "" {
				continue
			}
			for _, ident := range field.Names {
				fields[ident.Name] = name
			}
			// An embedded field is named by its own type.
			if len(field.Names) == 0 {
				fields[name] = name
			}
		}
		h.fields[typeSpec.Name.Name] = fields
	}
}

func (h *handlerIndex) method(s *scan, fn *ast.FuncDecl) {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return
	}
	receiver := typeName(fn.Recv.List[0].Type)
	if receiver == "" {
		return
	}
	if h.methods[receiver] == nil {
		h.methods[receiver] = map[string]endpoints.Location{}
	}
	file, line := s.position(fn.Name.Pos())
	h.methods[receiver][fn.Name.Name] = endpoints.Location{File: file, Line: line}
}

// locate walks deps.PayoutHandler.CreateBankPayout down to where CreateBankPayout is written.
func (h *handlerIndex) locate(expr string) (endpoints.Location, bool) {
	parts := strings.Split(strings.TrimSpace(expr), ".")
	if len(parts) < 2 {
		return endpoints.Location{}, false
	}

	method := parts[len(parts)-1]
	// The receiver is whatever the field before the method resolves to. Two hops is enough for
	// deps.X.Method, which is the shape every router in practice uses.
	for _, field := range parts[:len(parts)-1] {
		if at, ok := h.methodOn(field, method); ok {
			return at, true
		}
		for _, fields := range h.fields {
			if typed, ok := fields[field]; ok {
				if at, ok := h.methodOn(typed, method); ok {
					return at, true
				}
			}
		}
	}
	return endpoints.Location{}, false
}

func (h *handlerIndex) methodOn(receiver, method string) (endpoints.Location, bool) {
	at, ok := h.methods[receiver][method]
	return at, ok
}

// typeName reduces *pkg.Thing, pkg.Thing and Thing to Thing, which is how a method's receiver and
// a struct field's type are matched without resolving imports.
func typeName(expr ast.Expr) string {
	switch node := expr.(type) {
	case *ast.Ident:
		return node.Name
	case *ast.StarExpr:
		return typeName(node.X)
	case *ast.SelectorExpr:
		return node.Sel.Name
	case *ast.IndexExpr:
		return typeName(node.X)
	}
	return ""
}

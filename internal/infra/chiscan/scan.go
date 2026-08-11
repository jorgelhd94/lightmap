// Package chiscan reads a go-chi router out of source, without type-checking it. The router tree
// is syntax — Route nests, Use accumulates, With wraps one call — so parsing is enough, and that
// keeps the toolchain out of the runtime image.
package chiscan

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/jorgelhd94/lightmap/internal/domain/endpoints"
)

var verbs = map[string]string{
	"Get": "GET", "Post": "POST", "Put": "PUT", "Patch": "PATCH",
	"Delete": "DELETE", "Head": "HEAD", "Options": "OPTIONS", "Connect": "CONNECT", "Trace": "TRACE",
}

// Scan walks every Go file under dir and returns the HTTP surface it registers. skip names
// directories to leave out; a mock server under tests/ registers routes nobody can call.
func Scan(dir string, skip ...string) (endpoints.Inventory, error) {
	s := &scan{
		fset:     token.NewFileSet(),
		root:     dir,
		byFunc:   map[string]*routerFunc{},
		boundTo:  map[string]string{},
		mounts:   map[string]mount{},
		skip:     map[string]bool{"vendor": true, "node_modules": true},
		handlers: newHandlerIndex(),
	}
	for _, name := range skip {
		if name = strings.TrimSpace(name); name != "" {
			s.skip[name] = true
		}
	}

	if err := s.parse(dir); err != nil {
		return endpoints.Inventory{}, err
	}
	// Types and methods first, all of them: a handler is declared in one package and registered
	// in another, so whichever file the walk reaches first must not decide whether it resolves.
	for _, file := range s.files {
		s.handlers.read(s, file)
	}
	for _, file := range s.files {
		s.file(file)
	}

	inv := endpoints.Inventory{Endpoints: s.resolve()}
	inv.Sort()
	return inv, nil
}

type mount struct {
	prefix string
	// The router variable the mount hangs off, so nested mounts compose.
	parent string
}

// routerFunc is one function that registers routes into a router it was handed.
type routerFunc struct {
	name      string
	param     string
	endpoints []endpoints.Endpoint
	// Mounts and registrations discovered inside this function, keyed by router variable.
	mounts    map[string]mount
	registers map[string]string
}

type scan struct {
	fset *token.FileSet
	root string

	byFunc map[string]*routerFunc
	// router variable -> the function that registers into it
	boundTo map[string]string
	// router variable -> where it is mounted
	mounts   map[string]mount
	skip     map[string]bool
	handlers *handlerIndex
	files    []*ast.File
	// Routes registered directly on a router variable outside any router function.
	loose []looseRoute
}

type looseRoute struct {
	router string
	endpoints.Endpoint
}

func (s *scan) parse(dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if s.skip[name] || (strings.HasPrefix(name, ".") && path != dir) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, err := parser.ParseFile(s.fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			// A file that does not parse is not a reason to lose the rest of the surface.
			return nil
		}
		s.files = append(s.files, file)
		return nil
	})
}

func (s *scan) file(file *ast.File) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		s.function(fn)
	}
}

func (s *scan) function(fn *ast.FuncDecl) {
	rf := &routerFunc{
		name:      fn.Name.Name,
		param:     routerParam(fn),
		mounts:    map[string]mount{},
		registers: map[string]string{},
	}

	w := &walker{scan: s, fn: rf}
	w.body(fn.Body, scope{router: rf.param})

	if rf.param != "" {
		s.byFunc[rf.name] = rf
	}
	// Wiring found anywhere is global: a composition root is a function like any other.
	for name, m := range rf.mounts {
		s.mounts[name] = m
	}
	for variable, function := range rf.registers {
		s.boundTo[variable] = function
	}
	if rf.param == "" {
		for _, e := range rf.endpoints {
			s.loose = append(s.loose, looseRoute{router: w.looseRouter(e), Endpoint: e})
		}
	}
}

// routerParam names the chi.Router this function was handed, which is the identifier its routes
// hang off. A function without one still gets walked: it may be the composition root.
func routerParam(fn *ast.FuncDecl) string {
	if fn.Type.Params == nil {
		return ""
	}
	for _, field := range fn.Type.Params.List {
		if !isChiRouter(field.Type) {
			continue
		}
		if len(field.Names) > 0 {
			return field.Names[0].Name
		}
	}
	return ""
}

func isChiRouter(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	return ok && ident.Name == "chi" && sel.Sel.Name == "Router"
}

func (s *scan) exprString(expr ast.Expr) string {
	var b bytes.Buffer
	if err := printer.Fprint(&b, s.fset, expr); err != nil {
		return ""
	}
	return b.String()
}

func (s *scan) position(pos token.Pos) (string, int) {
	p := s.fset.Position(pos)
	rel, err := filepath.Rel(s.root, p.Filename)
	if err != nil {
		rel = p.Filename
	}
	return filepath.ToSlash(rel), p.Line
}

func stringLit(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return value, true
}

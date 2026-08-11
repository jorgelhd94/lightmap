// Package asynqscan reads the two halves of a queue out of source and joins them. Neither half
// calls the other — they agree on a string — so parsing is enough and no call graph would help.
package asynqscan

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

	"github.com/jorgelhd94/lightmap/internal/domain/tasks"
)

// Scan walks every Go file under the given roots and returns what they queue and what runs it.
// More than one root is not a convenience: a queue between two services has one half in each, and
// scanning either alone reports the other half as missing.
func Scan(dirs []string, skip ...string) (tasks.Registry, error) {
	s := &scan{
		fset:       token.NewFileSet(),
		roots:      dirs,
		constants:  map[string]string{},
		handlers:   map[string]handler{},
		producers:  map[string][]tasks.Site{},
		forwarders: map[string]int{},
		unresolved: map[string]bool{},
		skip:       map[string]bool{"vendor": true, "node_modules": true},
	}
	for _, name := range skip {
		if name = strings.TrimSpace(name); name != "" {
			s.skip[name] = true
		}
	}

	for _, dir := range dirs {
		if err := s.walk(dir); err != nil {
			return tasks.Registry{}, err
		}
	}
	// Constants first, all of them: a task is enqueued in one file and declared in another, and
	// whichever the directory walk reaches first must not decide whether the two halves join.
	for _, file := range s.files {
		s.constantsIn(file)
	}
	for _, file := range s.files {
		s.callsIn(file)
	}
	// A codebase can publish every event through one function that takes the type as a parameter, so
	// without this hop the producer side is empty for exactly the codebase it was built for.
	for _, file := range s.files {
		s.forwardedIn(file)
	}

	registry := tasks.Registry{Tasks: s.join()}
	registry.Sort()
	return registry, nil
}

type handler struct {
	name string
	at   tasks.Site
}

type scan struct {
	fset  *token.FileSet
	roots []string
	skip  map[string]bool

	// Declared string constants, so a task type reads as the value the queue carries.
	constants map[string]string
	handlers  map[string]handler
	producers map[string][]tasks.Site
	files     []*ast.File
	// Functions that hand their own argument to NewTask, and which argument it is.
	forwarders map[string]int
	unresolved map[string]bool
}

func (s *scan) walk(dir string) error {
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
			return nil
		}
		s.files = append(s.files, file)
		return nil
	})
}

func (s *scan) callsIn(file *ast.File) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		s.calls(fn)
	}
}

// constantsIn records `TypePayinReceived = "ledger:fund:received"` under both the bare name and the
// qualified one, because the two halves of the queue rarely refer to it the same way.
func (s *scan) constantsIn(file *ast.File) {
	pkg := file.Name.Name
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range value.Names {
				if i >= len(value.Values) {
					continue
				}
				literal, ok := stringLit(value.Values[i])
				if !ok {
					continue
				}
				s.constants[name.Name] = literal
				s.constants[pkg+"."+name.Name] = literal
			}
		}
	}
}

func (s *scan) calls(fn *ast.FuncDecl) {
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}

		switch sel.Sel.Name {
		case "NewTask":
			arg := argAt(call, 0)
			key, resolved := s.resolve(arg)
			if !resolved {
				// The type is whatever the caller passed in. Record which parameter carries it and
				// wait for the third pass rather than reporting the parameter name as a task.
				if i := paramIndex(fn, arg); i >= 0 {
					s.forwarders[fn.Name.Name] = i
					return true
				}
				s.unresolved[key] = true
			}
			if key != "" {
				s.producers[key] = append(s.producers[key], s.site(fn, call))
			}
		case "HandleFunc", "Handle":
			// The consumer side, registered against the same string and nothing else.
			key, resolved := s.resolve(argAt(call, 0))
			if !resolved {
				s.unresolved[key] = true
			}
			name := exprString(s.fset, argAt(call, 1))
			if key != "" && name != "" {
				s.handlers[key] = handler{name: name, at: s.site(fn, call)}
			}
		}
		return true
	})
}

// resolve keys both halves by the string the queue actually carries. The second return says
// whether that string is known, which is the difference between a finding and a blind spot.
func (s *scan) resolve(expr ast.Expr) (string, bool) {
	if expr == nil {
		return "", false
	}
	if literal, ok := stringLit(expr); ok {
		return literal, true
	}
	name := exprString(s.fset, expr)
	if name == "" {
		return "", false
	}
	if value, known := s.constants[name]; known {
		return value, true
	}
	if i := strings.LastIndex(name, "."); i >= 0 {
		if value, known := s.constants[name[i+1:]]; known {
			return value, true
		}
	}
	return name, false
}

// paramIndex reports which of the function's parameters the expression is, so a call to it can be
// read as a producer of whatever that caller passed.
func paramIndex(fn *ast.FuncDecl, expr ast.Expr) int {
	ident, ok := expr.(*ast.Ident)
	if !ok || fn.Type.Params == nil {
		return -1
	}
	at := 0
	for _, field := range fn.Type.Params.List {
		for _, name := range field.Names {
			if name.Name == ident.Name {
				return at
			}
			at++
		}
		if len(field.Names) == 0 {
			at++
		}
	}
	return -1
}

// forwardedIn reads calls to the forwarding functions, where the task type finally appears.
func (s *scan) forwardedIn(file *ast.File) {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			index, forwards := s.forwarders[calleeName(call)]
			if !forwards {
				return true
			}
			if key, resolved := s.resolve(argAt(call, index)); resolved {
				s.producers[key] = append(s.producers[key], s.site(fn, call))
			}
			return true
		})
	}
}

func calleeName(call *ast.CallExpr) string {
	switch fn := call.Fun.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	}
	return ""
}

func (s *scan) join() []tasks.Task {
	seen := map[string]*tasks.Task{}
	order := []string{}

	take := func(key string) *tasks.Task {
		if t, ok := seen[key]; ok {
			return t
		}
		t := &tasks.Task{Type: key, Value: s.valueOf(key), Unresolved: s.unresolved[key]}
		seen[key] = t
		order = append(order, key)
		return t
	}

	for key, h := range s.handlers {
		t := take(key)
		t.Handler, t.HandlerAt = h.name, h.at
	}
	for key, sites := range s.producers {
		t := take(key)
		t.Producers = append(t.Producers, sites...)
	}

	out := make([]tasks.Task, 0, len(order))
	for _, key := range order {
		out = append(out, *seen[key])
	}
	return out
}

// A key that is already a literal is its own value; one that is a constant name is not.
func (s *scan) valueOf(key string) string {
	if strings.Contains(key, ":") || !strings.Contains(key, ".") && !isIdentifier(key) {
		return key
	}
	return ""
}

func (s *scan) site(fn *ast.FuncDecl, call *ast.CallExpr) tasks.Site {
	p := s.fset.Position(call.Lparen)
	return tasks.Site{Func: fn.Name.Name, File: s.relative(p.Filename), Line: p.Line}
}

// With several roots the citation has to say which service it is in, or the same path appears in
// two of them and the reader cannot tell the halves apart.
func (s *scan) relative(filename string) string {
	for _, root := range s.roots {
		rel, err := filepath.Rel(root, filename)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		if len(s.roots) > 1 {
			rel = filepath.Join(filepath.Base(root), rel)
		}
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(filename)
}

func isIdentifier(s string) bool {
	for _, r := range s {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return s != ""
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

func argAt(call *ast.CallExpr, i int) ast.Expr {
	if i >= len(call.Args) {
		return nil
	}
	return call.Args[i]
}

func exprString(fset *token.FileSet, expr ast.Expr) string {
	if expr == nil {
		return ""
	}
	var b bytes.Buffer
	if err := printer.Fprint(&b, fset, expr); err != nil {
		return ""
	}
	return b.String()
}

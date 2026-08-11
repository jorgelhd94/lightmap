package chiscan

import (
	"go/ast"

	"github.com/jorgelhd94/lightmap/internal/domain/endpoints"
)

// scope is one nesting level of the router: what Route prefixed it with, and what Use put in front
// of everything inside it. Both are inherited downwards and neither escapes upwards.
type scope struct {
	router      string
	prefix      string
	guards      []endpoints.Guard
	conditional bool
}

func (s scope) with(prefix string, guards []endpoints.Guard, conditional bool) scope {
	next := scope{
		router:      s.router,
		prefix:      endpoints.JoinPath(s.prefix, prefix),
		guards:      append(append([]endpoints.Guard{}, s.guards...), guards...),
		conditional: s.conditional || conditional,
	}
	return next
}

type walker struct {
	scan *scan
	fn   *routerFunc
	// The router each emitted endpoint belongs to, for the functions that build one locally.
	owners map[int]string
}

func (w *walker) looseRouter(e endpoints.Endpoint) string {
	if w.owners == nil {
		return ""
	}
	return w.owners[e.Line]
}

// body walks statements in order, because Use applies to what follows it in the same scope.
func (w *walker) body(block *ast.BlockStmt, sc scope) {
	for _, stmt := range block.List {
		sc = w.stmt(stmt, sc)
	}
}

// stmt returns the scope the following statements see, which only Use changes.
func (w *walker) stmt(stmt ast.Stmt, sc scope) scope {
	switch node := stmt.(type) {
	case *ast.ExprStmt:
		if call, ok := node.X.(*ast.CallExpr); ok {
			return w.call(call, sc)
		}
	case *ast.AssignStmt:
		for _, rhs := range node.Rhs {
			if call, ok := rhs.(*ast.CallExpr); ok {
				w.call(call, sc)
			}
		}
		w.newRouters(node)
	case *ast.IfStmt:
		// A route behind a condition may not exist in a given deployment, and saying so is more
		// useful than either dropping it or presenting it as unconditional.
		inner := sc
		inner.conditional = true
		w.body(node.Body, inner)
		if node.Else != nil {
			w.elseBranch(node.Else, inner)
		}
	case *ast.BlockStmt:
		w.body(node, sc)
	case *ast.ForStmt:
		w.body(node.Body, sc)
	case *ast.RangeStmt:
		w.body(node.Body, sc)
	case *ast.SwitchStmt:
		inner := sc
		inner.conditional = true
		w.body(node.Body, inner)
	case *ast.CaseClause:
		for _, s := range node.Body {
			sc = w.stmt(s, sc)
		}
	}
	return sc
}

func (w *walker) elseBranch(stmt ast.Stmt, sc scope) {
	switch node := stmt.(type) {
	case *ast.BlockStmt:
		w.body(node, sc)
	case *ast.IfStmt:
		w.body(node.Body, sc)
		if node.Else != nil {
			w.elseBranch(node.Else, sc)
		}
	}
}

// newRouters records `x := chi.NewRouter()`, which is how a second router enters a composition root.
func (w *walker) newRouters(assign *ast.AssignStmt) {
	for i, lhs := range assign.Lhs {
		if i >= len(assign.Rhs) {
			break
		}
		ident, ok := lhs.(*ast.Ident)
		if !ok || !isNewRouter(assign.Rhs[i]) {
			continue
		}
		if w.owners == nil {
			w.owners = map[int]string{}
		}
		// Declared and not yet mounted: until something mounts it, it is a root of its own.
		if _, known := w.scan.mounts[ident.Name]; !known {
			w.scan.mounts[ident.Name] = mount{}
		}
	}
}

func isNewRouter(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "NewRouter" && sel.Sel.Name != "NewMux" {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	return ok && ident.Name == "chi"
}

// call is where the router vocabulary is read: the verbs emit, Route and Group nest, Use widens
// the scope, With wraps a single call, and Mount hangs another router off a path.
func (w *walker) call(call *ast.CallExpr, sc scope) scope {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		w.registration(call)
		return sc
	}

	receiver, chained := w.receiver(sel.X)
	if receiver == "" {
		return sc
	}
	// Routes on a router this function was not handed still count; they belong to that variable.
	local := sc
	if receiver != sc.router {
		local = scope{router: receiver}
	}

	switch name := sel.Sel.Name; {
	case verbs[name] != "":
		w.emit(verbs[name], call, local.with("", chained, false))
	case name == "Route":
		prefix, ok := stringLit(argAt(call, 0))
		if !ok {
			return sc
		}
		w.descend(argAt(call, 1), local.with(prefix, chained, false))
	case name == "Group":
		w.descend(argAt(call, 0), local.with("", chained, false))
	case name == "Use":
		// Use applies to the rest of this scope, so it is returned rather than pushed.
		if receiver != sc.router {
			return sc
		}
		return sc.with("", guardsOf(w.scan, call.Args), false)
	case name == "Mount":
		w.mount(call, local)
	case name == "Handle", name == "HandleFunc":
		// A catch-all handler is still surface, and its method is whatever the handler accepts.
		w.emit("ANY", call, local.with("", chained, false))
	case name == "Method", name == "MethodFunc":
		if method, ok := stringLit(argAt(call, 0)); ok {
			w.emitAt(method, argAt(call, 1), argAt(call, 2), call, local.with("", chained, false))
		}
	default:
		// routesv1.RegisterAdminRoutes(adminRouter, …) is a selector call like any other, and it
		// is the only thing tying those routes to the path their Mount gives them.
		w.registration(call)
	}
	return sc
}

// receiver unwraps `r.With(a).With(b)` down to the identifier, collecting what each With adds.
func (w *walker) receiver(expr ast.Expr) (string, []endpoints.Guard) {
	switch node := expr.(type) {
	case *ast.Ident:
		return node.Name, nil
	case *ast.CallExpr:
		sel, ok := node.Fun.(*ast.SelectorExpr)
		if !ok {
			return "", nil
		}
		name, inherited := w.receiver(sel.X)
		if sel.Sel.Name != "With" {
			return name, inherited
		}
		return name, append(inherited, guardsOf(w.scan, node.Args)...)
	}
	return "", nil
}

func (w *walker) emit(method string, call *ast.CallExpr, sc scope) {
	w.emitAt(method, argAt(call, 0), argAt(call, 1), call, sc)
}

func (w *walker) emitAt(method string, pathArg, handlerArg ast.Expr, call *ast.CallExpr, sc scope) {
	path, ok := stringLit(pathArg)
	if !ok {
		return
	}
	// A route is a path and something to serve it. Without the second argument this is any other
	// method that happens to be called Get — url.Values.Get("search") reads exactly like a route.
	handler := w.scan.exprString(handlerArg)
	if handler == "" {
		return
	}
	file, line := w.scan.position(call.Lparen)

	e := endpoints.Endpoint{
		Method:      method,
		Path:        endpoints.JoinPath(sc.prefix, path),
		Handler:     handler,
		Guards:      sc.guards,
		File:        file,
		Line:        line,
		Conditional: sc.conditional,
	}
	if at, ok := w.scan.handlers.locate(handler); ok {
		e.HandlerAt = at
	}
	w.fn.endpoints = append(w.fn.endpoints, e)
	if w.owners == nil {
		w.owners = map[int]string{}
	}
	w.owners[line] = sc.router
}

func (w *walker) mount(call *ast.CallExpr, sc scope) {
	prefix, ok := stringLit(argAt(call, 0))
	if !ok {
		return
	}
	ident, ok := argAt(call, 1).(*ast.Ident)
	if !ok {
		return
	}
	w.fn.mounts[ident.Name] = mount{
		prefix: endpoints.JoinPath(sc.prefix, prefix),
		parent: sc.router,
	}
}

// registration records `RegisterAdminRoutes(adminRouter, …)`: the routes that function declares
// belong to that variable, and the variable is what carries the mount prefix.
func (w *walker) registration(call *ast.CallExpr) {
	name := ""
	switch fn := call.Fun.(type) {
	case *ast.Ident:
		name = fn.Name
	case *ast.SelectorExpr:
		name = fn.Sel.Name
	default:
		return
	}
	if len(call.Args) == 0 {
		return
	}
	ident, ok := call.Args[0].(*ast.Ident)
	if !ok || !w.isRouter(ident.Name) {
		return
	}
	w.fn.registers[ident.Name] = name
}

// A router is one this function was handed or one it built with chi.NewRouter, which keeps an
// ordinary call taking an identifier first from being read as a registration.
func (w *walker) isRouter(name string) bool {
	if name == w.fn.param {
		return true
	}
	_, known := w.scan.mounts[name]
	return known
}

func guardsOf(s *scan, args []ast.Expr) []endpoints.Guard {
	var out []endpoints.Guard
	for _, arg := range args {
		if name := s.exprString(arg); name != "" {
			out = append(out, endpoints.NewGuard(name))
		}
	}
	return out
}

func argAt(call *ast.CallExpr, i int) ast.Expr {
	if i >= len(call.Args) {
		return nil
	}
	return call.Args[i]
}

// descend walks the closure Route and Group hand the nested router to. The parameter it names is
// almost never the one outside — chi convention is that every level calls it r — so the scope has
// to be re-pointed at it or everything inside registers against a router nobody recognises.
func (w *walker) descend(expr ast.Expr, sc scope) {
	lit, ok := expr.(*ast.FuncLit)
	if !ok {
		return
	}
	if name := funcLitRouter(lit); name != "" {
		sc.router = name
	}
	w.body(lit.Body, sc)
}

func funcLitRouter(lit *ast.FuncLit) string {
	if lit.Type.Params == nil {
		return ""
	}
	for _, field := range lit.Type.Params.List {
		if isChiRouter(field.Type) && len(field.Names) > 0 {
			return field.Names[0].Name
		}
	}
	return ""
}

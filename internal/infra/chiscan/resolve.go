package chiscan

import "github.com/jorgelhd94/lightmap/internal/domain/endpoints"

// resolve joins what each function declared to where its router ended up. RegisterAdminRoutes
// writes "/imports/csv-payins-upload" with no prefix at all; the "/api/v1/admin" it answers on
// lives in the Mount, in another file, in another function.
func (s *scan) resolve() []endpoints.Endpoint {
	var out []endpoints.Endpoint

	for _, rf := range s.byFunc {
		prefix := s.prefixOf(s.routerFor(rf.name))
		for _, e := range rf.endpoints {
			e.Path = endpoints.JoinPath(prefix, e.Path)
			out = append(out, e)
		}
	}

	for _, loose := range s.loose {
		e := loose.Endpoint
		e.Path = endpoints.JoinPath(s.prefixOf(loose.router), e.Path)
		out = append(out, e)
	}

	return out
}

// routerFor finds the variable a registration function was handed, if anything ever handed it one.
func (s *scan) routerFor(function string) string {
	for variable, bound := range s.boundTo {
		if bound == function {
			return variable
		}
	}
	return ""
}

// prefixOf walks the mounts up to the root. A router nobody mounted answers at the root, which is
// the case for the one the server itself creates.
func (s *scan) prefixOf(router string) string {
	if router == "" {
		return ""
	}

	var parts []string
	// Bounded because a router mounted into itself would otherwise never stop.
	for depth := 0; router != "" && depth < 16; depth++ {
		m, ok := s.mounts[router]
		if !ok || m.prefix == "" {
			break
		}
		parts = append([]string{m.prefix}, parts...)
		if m.parent == router {
			break
		}
		router = m.parent
	}
	return endpoints.JoinPath(parts...)
}

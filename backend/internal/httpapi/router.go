package httpapi

import "net/http"

type Router struct {
	routes map[string]http.Handler
}

func NewRouter() *Router {
	return &Router{routes: make(map[string]http.Handler)}
}

func (r *Router) HandleGET(path string, handler http.Handler) {
	r.routes[path] = handler
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	handler, ok := r.routes[req.URL.Path]
	if !ok {
		WriteError(w, ErrNotFound)
		return
	}
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		WriteError(w, ErrMethodNotAllowed)
		return
	}
	handler.ServeHTTP(w, req)
}

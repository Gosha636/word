package router

import (
	"github.com/gorilla/mux"
	"net/http"
	"word/internal/app/domain/config"
)

type Router struct {
	router *mux.Router
	config config.Router
}

func New(config config.Router) *Router {
	router := mux.NewRouter()

	router.PathPrefix("/debug/pprof/").Handler(http.DefaultServeMux)

	r := Router{
		router: router,
		config: config,
	}
	return &r
}

type Route struct {
	Name    string
	Method  string
	Path    string
	Handler http.Handler
}

func (r *Router) Router() http.Handler {
	return r.router
}

func (r *Router) appendRoutesToRouter(subrouter *mux.Router, routes []Route) {
	for _, route := range routes {
		subrouter.
			Methods(route.Method).
			Name(route.Name).
			Path(route.Path).
			Handler(route.Handler)
	}
}

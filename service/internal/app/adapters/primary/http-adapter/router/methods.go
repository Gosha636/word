package router

import (
	"net/http"
	api_controller "word/internal/app/adapters/primary/http-adapter/api-controller"
)

const (
	apiPrefix = "/api/v1"
)

func (r *Router) AppendRoutes(controller *api_controller.Controller) {
	apiSubrouter := r.router.PathPrefix(apiPrefix).Subrouter()

	routes := []Route{
		{
			Name:    "GetWordsFromText",
			Path:    "/words-from-text/get",
			Method:  http.MethodPost,
			Handler: http.HandlerFunc(controller.GetWordsFromText),
		},
		{
			Name:    "InsertWordsFreq",
			Path:    "/words/freq/insert",
			Method:  http.MethodPost,
			Handler: http.HandlerFunc(controller.InsertWordsFreq),
		},
		{
			Name:    "GetWordsFromTextParametersByProgress",
			Path:    "/words-from-text/parameters-by-progress/get",
			Method:  http.MethodPost,
			Handler: http.HandlerFunc(controller.GetWordsFromTextParametersByProgress),
		},
	}

	r.appendRoutesToRouter(apiSubrouter, routes)
}

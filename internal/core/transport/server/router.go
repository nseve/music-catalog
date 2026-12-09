package server

import (
	"fmt"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/transport/middleware"
)

type ApiVersion string

const (
	ApiVersion1 = ApiVersion("v1")
)

type APIVersionRouter struct {
	*http.ServeMux
	apiVersion ApiVersion
}

func NewAPIVersionRouter(apiVersion ApiVersion) *APIVersionRouter {
	return &APIVersionRouter{
		ServeMux:   http.NewServeMux(),
		apiVersion: apiVersion,
	}
}

func (r *APIVersionRouter) RegisterRoutes(routes ...Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
		handler := middleware.ChainMiddleware(route.Handler, route.Middlewares...)
		r.Handle(pattern, handler)
	}
}

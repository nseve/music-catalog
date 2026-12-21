package transport

import (
	"context"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	"github.com/nseve/music-catalog/internal/core/transport/server"
)

type TrackService interface {
	List(ctx context.Context, filter domain.TrackFilter, page domain.Pagination) ([]domain.Track, error)
	GetByID(ctx context.Context, id int) (domain.Track, error)
	Create(ctx context.Context, track domain.Track) (domain.Track, error)
	Update(ctx context.Context, id int, patch domain.TrackPatch) (domain.Track, error)
	Delete(ctx context.Context, id int) error
}

type Handler struct {
	trackService TrackService
}

func New(trackService TrackService) *Handler {
	return &Handler{
		trackService: trackService,
	}
}

func (h *Handler) Routes(write ...middleware.Middleware) []server.Route {
	return []server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/tracks",
			Handler: h.List,
		},
		{
			Method:  http.MethodGet,
			Path:    "/tracks/{id}",
			Handler: h.GetByID,
		},
		{
			Method:      http.MethodPost,
			Path:        "/tracks",
			Handler:     h.Create,
			Middlewares: write,
		},
		{
			Method:      http.MethodPatch,
			Path:        "/tracks/{id}",
			Handler:     h.Update,
			Middlewares: write,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/tracks/{id}",
			Handler:     h.Delete,
			Middlewares: write,
		},
	}
}

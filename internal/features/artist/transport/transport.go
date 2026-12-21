package transport

import (
	"context"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	"github.com/nseve/music-catalog/internal/core/transport/server"
)

type ArtistService interface {
	List(ctx context.Context, limit *int, offset *int) ([]domain.Artist, error)
	GetByID(ctx context.Context, id int) (domain.Artist, error)
	Create(ctx context.Context, artist domain.Artist) (domain.Artist, error)
	Update(ctx context.Context, id int, patch domain.ArtistPatch) (domain.Artist, error)
	Delete(ctx context.Context, id int) error
}

type Handler struct {
	artistService ArtistService
}

func New(artistService ArtistService) *Handler {
	return &Handler{
		artistService: artistService,
	}
}

func (h *Handler) Routes(write ...middleware.Middleware) []server.Route {
	return []server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/artists",
			Handler: h.List,
		},
		{
			Method:  http.MethodGet,
			Path:    "/artists/{id}",
			Handler: h.GetByID,
		},
		{
			Method:      http.MethodPost,
			Path:        "/artists",
			Handler:     h.Create,
			Middlewares: write,
		},
		{
			Method:      http.MethodPatch,
			Path:        "/artists/{id}",
			Handler:     h.Update,
			Middlewares: write,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/artists/{id}",
			Handler:     h.Delete,
			Middlewares: write,
		},
	}
}

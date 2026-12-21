package transport

import (
	"context"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	"github.com/nseve/music-catalog/internal/core/transport/server"
)

type GenreService interface {
	List(ctx context.Context, limit *int, offset *int) ([]domain.Genre, error)
	GetByID(ctx context.Context, id int) (domain.Genre, error)
	Create(ctx context.Context, genre domain.Genre) (domain.Genre, error)
	Update(ctx context.Context, id int, patch domain.GenrePatch) (domain.Genre, error)
	Delete(ctx context.Context, id int) error
}

type Handler struct {
	genreService GenreService
}

func New(genreService GenreService) *Handler {
	return &Handler{
		genreService: genreService,
	}
}

func (h *Handler) Routes(write ...middleware.Middleware) []server.Route {
	return []server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/genres",
			Handler: h.List,
		},
		{
			Method:  http.MethodGet,
			Path:    "/genres/{id}",
			Handler: h.GetByID,
		},
		{
			Method:      http.MethodPost,
			Path:        "/genres",
			Handler:     h.Create,
			Middlewares: write,
		},
		{
			Method:      http.MethodPatch,
			Path:        "/genres/{id}",
			Handler:     h.Update,
			Middlewares: write,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/genres/{id}",
			Handler:     h.Delete,
			Middlewares: write,
		},
	}
}

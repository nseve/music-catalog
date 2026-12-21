package transport

import (
	"context"
	"io"
	"net/http"
	"os"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	"github.com/nseve/music-catalog/internal/core/transport/server"
)

type AlbumService interface {
	List(ctx context.Context, artistID *int, limit *int, offset *int) ([]domain.Album, error)
	Create(ctx context.Context, album domain.Album) (domain.Album, error)
	GetByID(ctx context.Context, id int) (domain.Album, error)
	Update(ctx context.Context, id int, patch domain.AlbumPatch) (domain.Album, error)
	Delete(ctx context.Context, id int) error

	SetCover(ctx context.Context, id int, src io.Reader) (domain.Album, error)
	GetCover(ctx context.Context, id int) (*os.File, error)
	DeleteCover(ctx context.Context, id int) error
}

type Handler struct {
	albumService AlbumService
}

func New(albumService AlbumService) *Handler {
	return &Handler{
		albumService: albumService,
	}
}

func (h *Handler) Routes(write ...middleware.Middleware) []server.Route {
	return []server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/albums",
			Handler: h.List,
		},
		{
			Method:  http.MethodGet,
			Path:    "/albums/{id}",
			Handler: h.GetByID,
		},
		{
			Method:      http.MethodPost,
			Path:        "/albums",
			Handler:     h.Create,
			Middlewares: write,
		},
		{
			Method:      http.MethodPatch,
			Path:        "/albums/{id}",
			Handler:     h.Update,
			Middlewares: write,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/albums/{id}",
			Handler:     h.Delete,
			Middlewares: write,
		},
		{
			Method:      http.MethodPut,
			Path:        "/albums/{id}/cover",
			Handler:     h.SetCover,
			Middlewares: write,
		},
		{
			Method:  http.MethodGet,
			Path:    "/albums/{id}/cover",
			Handler: h.GetCover,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/albums/{id}/cover",
			Handler:     h.DeleteCover,
			Middlewares: write,
		},
	}
}

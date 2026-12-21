package transport

import (
	"context"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	"github.com/nseve/music-catalog/internal/core/transport/server"
)

type CollectionService interface {
	List(ctx context.Context, filter domain.CollectionFilter, page domain.Pagination) ([]domain.Collection, error)
	GetByID(ctx context.Context, id int, viewer domain.Viewer) (domain.Collection, error)
	Create(ctx context.Context, collection domain.Collection) (domain.Collection, error)
	Update(ctx context.Context, id int, patch domain.CollectionPatch, actor domain.Viewer) (domain.Collection, error)
	Delete(ctx context.Context, id int, actor domain.Viewer) error
	ListTracks(ctx context.Context, collectionID int, viewer domain.Viewer, page domain.Pagination) ([]domain.CollectionTrack, error)
	AddTrack(ctx context.Context, collectionID int, trackID int, actor domain.Viewer) error
	RemoveTrack(ctx context.Context, collectionID int, trackID int, actor domain.Viewer) error
}

type Handler struct {
	collectionService CollectionService
}

func New(collectionService CollectionService) *Handler {
	return &Handler{
		collectionService: collectionService,
	}
}

func (h *Handler) Routes(required, optional middleware.Middleware) []server.Route {
	write := []middleware.Middleware{required}
	read := []middleware.Middleware{optional}
	return []server.Route{
		{
			Method:      http.MethodGet,
			Path:        "/collections",
			Handler:     h.List,
			Middlewares: read,
		},
		{
			Method:      http.MethodGet,
			Path:        "/collections/{id}",
			Handler:     h.GetByID,
			Middlewares: read,
		},
		{
			Method:      http.MethodPost,
			Path:        "/collections",
			Handler:     h.Create,
			Middlewares: write,
		},
		{
			Method:      http.MethodPatch,
			Path:        "/collections/{id}",
			Handler:     h.Update,
			Middlewares: write,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/collections/{id}",
			Handler:     h.Delete,
			Middlewares: write,
		},
		{
			Method:      http.MethodGet,
			Path:        "/collections/{id}/tracks",
			Handler:     h.ListTracks,
			Middlewares: read,
		},
		{
			Method:      http.MethodPut,
			Path:        "/collections/{id}/tracks/{track_id}",
			Handler:     h.AddTrack,
			Middlewares: write,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/collections/{id}/tracks/{track_id}",
			Handler:     h.RemoveTrack,
			Middlewares: write,
		},
	}
}

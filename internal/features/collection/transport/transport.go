package transport

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/auth"
	"github.com/nseve/music-catalog/internal/core/domain"
	errs "github.com/nseve/music-catalog/internal/core/errors"
	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	"github.com/nseve/music-catalog/internal/core/transport/request"
	"github.com/nseve/music-catalog/internal/core/transport/response"
	"github.com/nseve/music-catalog/internal/core/transport/server"
	"github.com/nseve/music-catalog/internal/core/transport/utils"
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

func viewerFromContext(ctx context.Context) domain.Viewer {
	claims, ok := auth.FromContext(ctx)
	if !ok {
		return domain.Viewer{}
	}

	return domain.NewViewer(claims.UserID, claims.Role)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	filter, err := getCollectionFilter(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get collection filter query parameters")
		return
	}

	page, err := utils.GetPagination(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get pagination")
		return
	}

	collections, err := h.collectionService.List(ctx, filter, page)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to list collections")
		return
	}

	responses := make([]CollectionResponse, 0, len(collections))
	for _, c := range collections {
		responses = append(responses, CollectionResponseFromDomain(c))
	}

	responseHandler.JSONResponse(responses, http.StatusOK)
}

func getCollectionFilter(r *http.Request) (domain.CollectionFilter, error) {
	userID, err := utils.GetIntQueryParam(r, "user_id")
	if err != nil {
		return domain.CollectionFilter{}, err
	}

	return domain.CollectionFilter{
		UserID: userID,
		Viewer: viewerFromContext(r.Context()),
	}, nil
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	collection, err := h.collectionService.GetByID(ctx, id, viewerFromContext(ctx))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get collection")
		return
	}

	responseHandler.JSONResponse(CollectionResponseFromDomain(collection), http.StatusOK)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	viewer := viewerFromContext(ctx)
	if viewer.IsAnonymous() {
		responseHandler.ErrorResponse(
			fmt.Errorf("no claims in context: %w", errs.ErrUnauthorized),
			"authentication required",
		)
		return
	}

	var req CreateCollectionRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	created, err := h.collectionService.Create(ctx, req.ToDomain(viewer.UserID))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create collection")
		return
	}

	responseHandler.JSONResponse(CollectionResponseFromDomain(created), http.StatusCreated)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	var req PatchCollectionRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	updated, err := h.collectionService.Update(ctx, id, req.ToDomain(), viewerFromContext(ctx))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to update collection")
		return
	}

	responseHandler.JSONResponse(CollectionResponseFromDomain(updated), http.StatusOK)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	if err := h.collectionService.Delete(ctx, id, viewerFromContext(ctx)); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete collection")
		return
	}

	responseHandler.NoContentResponse()
}

func (h *Handler) ListTracks(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	page, err := utils.GetPagination(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get pagination")
		return
	}

	tracks, err := h.collectionService.ListTracks(ctx, id, viewerFromContext(ctx), page)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to list collection tracks")
		return
	}

	responses := make([]TrackResponse, 0, len(tracks))
	for _, t := range tracks {
		responses = append(responses, CollectionTrackResponseFromDomain(t))
	}

	responseHandler.JSONResponse(responses, http.StatusOK)
}

func (h *Handler) AddTrack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	trackID, err := utils.GetIntPathValue(r, "track_id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"track_id\"")
		return
	}

	if err := h.collectionService.AddTrack(ctx, id, trackID, viewerFromContext(ctx)); err != nil {
		responseHandler.ErrorResponse(err, "failed to add track to collection")
		return
	}

	responseHandler.NoContentResponse()
}

func (h *Handler) RemoveTrack(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	trackID, err := utils.GetIntPathValue(r, "track_id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"track_id\"")
		return
	}

	if err := h.collectionService.RemoveTrack(ctx, id, trackID, viewerFromContext(ctx)); err != nil {
		responseHandler.ErrorResponse(err, "failed to remove track from collection")
		return
	}

	responseHandler.NoContentResponse()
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

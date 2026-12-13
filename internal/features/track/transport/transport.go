package transport

import (
	"context"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	"github.com/nseve/music-catalog/internal/core/transport/request"
	"github.com/nseve/music-catalog/internal/core/transport/response"
	"github.com/nseve/music-catalog/internal/core/transport/server"
	"github.com/nseve/music-catalog/internal/core/transport/utils"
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

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	filter, err := getTrackFilter(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get track filter query parameters")
		return
	}

	page, err := utils.GetPagination(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get pagination query parameters")
		return
	}

	trackDomains, err := h.trackService.List(ctx, filter, page)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to list tracks")
		return
	}

	trackResponses := make([]TrackResponse, 0, len(trackDomains))
	for _, d := range trackDomains {
		trackResponses = append(trackResponses, ResponseFromDomain(d))
	}

	responseHandler.JSONResponse(trackResponses, http.StatusOK)
}

func getTrackFilter(r *http.Request) (domain.TrackFilter, error) {
	albumID, err := utils.GetIntQueryParam(r, "album_id")
	if err != nil {
		return domain.TrackFilter{}, err
	}

	genreID, err := utils.GetIntQueryParam(r, "genre_id")
	if err != nil {
		return domain.TrackFilter{}, err
	}

	return domain.TrackFilter{
		AlbumID: albumID,
		GenreID: genreID,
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

	trackDomain, err := h.trackService.GetByID(ctx, id)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get track")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(trackDomain), http.StatusOK)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	var req CreateTrackRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	created, err := h.trackService.Create(ctx, req.ToDomain())
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create track")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(created), http.StatusCreated)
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

	var req PatchTrackRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	updated, err := h.trackService.Update(ctx, id, req.ToDomain())
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to update track")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(updated), http.StatusOK)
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

	if err := h.trackService.Delete(ctx, id); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete track")
		return
	}

	responseHandler.NoContentResponse()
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

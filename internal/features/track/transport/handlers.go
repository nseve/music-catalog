package transport

import (
	"net/http"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/transport/request"
	"github.com/nseve/music-catalog/internal/core/transport/response"
	"github.com/nseve/music-catalog/internal/core/transport/utils"
)

// List godoc
// @Summary  Список треков
// @Tags     tracks
// @Produce  json
// @Param    album_id  query     int  false  "Только треки этого альбома"
// @Param    genre_id  query     int  false  "Только треки этого жанра"
// @Param    limit     query     int  false  "Количество элементов"  minimum(1)  maximum(200)  default(50)
// @Param    offset    query     int  false  "Смещение"              minimum(0)  default(0)
// @Success  200       {array}   TrackResponse
// @Failure  400       {object}  response.ErrorResponse  "Некорректные параметры запроса"
// @Failure  500       {object}  response.ErrorResponse
// @Router   /tracks [get]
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

// GetByID godoc
// @Summary  Получить трек
// @Tags     tracks
// @Produce  json
// @Param    id   path      int  true  "ID трека"
// @Success  200  {object}  TrackResponse
// @Failure  400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure  404  {object}  response.ErrorResponse  "Трек не найден"
// @Failure  500  {object}  response.ErrorResponse
// @Router   /tracks/{id} [get]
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

// Create godoc
// @Summary      Создать трек
// @Description  Доступно ролям moderator и admin. Название от 1 до 255 символов, длительность и номер трека положительные. Жанр необязателен.
// @Tags         tracks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateTrackRequest  true  "Данные трека"
// @Success      201      {object}  TrackResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректное тело запроса или значения полей"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      409      {object}  response.ErrorResponse  "Такой трек уже существует"
// @Failure      422      {object}  response.ErrorResponse  "Альбом или жанр не существует"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /tracks [post]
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

// Update godoc
// @Summary      Изменить трек
// @Description  Доступно ролям moderator и admin. Частичное обновление. Чтобы убрать жанр, передайте genre_id: null.
// @Tags         tracks
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      int                true  "ID трека"
// @Param        request  body      PatchTrackRequest  true  "Изменяемые поля"
// @Success      200      {object}  TrackResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректный ID, тело запроса или значения полей"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404      {object}  response.ErrorResponse  "Трек не найден"
// @Failure      409      {object}  response.ErrorResponse  "Такой трек уже существует"
// @Failure      422      {object}  response.ErrorResponse  "Альбом или жанр не существует"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /tracks/{id} [patch]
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

// Delete godoc
// @Summary      Удалить трек
// @Description  Доступно ролям moderator и admin.
// @Tags         tracks
// @Security     BearerAuth
// @Param        id   path  int  true  "ID трека"
// @Success      204  "Трек удалён"
// @Failure      400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure      401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403  {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404  {object}  response.ErrorResponse  "Трек не найден"
// @Failure      500  {object}  response.ErrorResponse
// @Router       /tracks/{id} [delete]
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

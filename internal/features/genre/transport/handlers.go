package transport

import (
	"net/http"

	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/transport/request"
	"github.com/nseve/music-catalog/internal/core/transport/response"
	"github.com/nseve/music-catalog/internal/core/transport/utils"
)

// List godoc
// @Summary  Список жанров
// @Tags     genres
// @Produce  json
// @Param    limit   query     int  false  "Количество элементов"  minimum(1)  maximum(200)  default(50)
// @Param    offset  query     int  false  "Смещение"              minimum(0)  default(0)
// @Success  200     {array}   GenreResponse
// @Failure  400     {object}  response.ErrorResponse  "Некорректные параметры запроса"
// @Failure  500     {object}  response.ErrorResponse
// @Router   /genres [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	limit, offset, err := getLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get query parameters")
		return
	}

	genreDomains, err := h.genreService.List(ctx, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to list genres")
		return
	}

	genreResponses := make([]GenreResponse, 0, len(genreDomains))
	for _, d := range genreDomains {
		genreResponses = append(genreResponses, GenreResponse{
			ID:   d.ID,
			Name: d.Name,
		})
	}

	responseHandler.JSONResponse(genreResponses, http.StatusOK)
}

func getLimitOffsetQueryParams(r *http.Request) (*int, *int, error) {
	const (
		limitQueryParamKey  = "limit"
		offsetQueryParamKey = "offset"
	)

	limit, err := utils.GetIntQueryParam(r, limitQueryParamKey)
	if err != nil {
		return nil, nil, err
	}

	offset, err := utils.GetIntQueryParam(r, offsetQueryParamKey)
	if err != nil {
		return nil, nil, err
	}

	return limit, offset, nil
}

// GetByID godoc
// @Summary  Получить жанр
// @Tags     genres
// @Produce  json
// @Param    id   path      int  true  "ID жанра"
// @Success  200  {object}  GenreResponse
// @Failure  400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure  404  {object}  response.ErrorResponse  "Жанр не найден"
// @Failure  500  {object}  response.ErrorResponse
// @Router   /genres/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	genre, err := h.genreService.GetByID(ctx, id)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get genre")
		return
	}

	responseHandler.JSONResponse(GenreResponse{
		ID:   genre.ID,
		Name: genre.Name,
	}, http.StatusOK)
}

// Create godoc
// @Summary      Создать жанр
// @Description  Доступно ролям moderator и admin. Название от 1 до 255 символов, уникальное.
// @Tags         genres
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateGenreRequest  true  "Данные жанра"
// @Success      201      {object}  GenreResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректное тело запроса или название"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      409      {object}  response.ErrorResponse  "Жанр с таким названием уже существует"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /genres [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	var req CreateGenreRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	created, err := h.genreService.Create(ctx, req.ToDomain())
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create genre")
		return
	}

	responseHandler.JSONResponse(GenreResponse{
		ID:   created.ID,
		Name: created.Name,
	}, http.StatusCreated)
}

// Update godoc
// @Summary      Изменить жанр
// @Description  Доступно ролям moderator и admin.
// @Tags         genres
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      int                true  "ID жанра"
// @Param        request  body      PatchGenreRequest  true  "Изменяемые поля"
// @Success      200      {object}  GenreResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректный ID, тело запроса или название"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404      {object}  response.ErrorResponse  "Жанр не найден"
// @Failure      409      {object}  response.ErrorResponse  "Жанр с таким названием уже существует"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /genres/{id} [patch]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	var req PatchGenreRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	updated, err := h.genreService.Update(ctx, id, req.ToDomain())
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to update genre")
		return
	}

	responseHandler.JSONResponse(GenreResponse{
		ID:   updated.ID,
		Name: updated.Name,
	}, http.StatusOK)
}

// Delete godoc
// @Summary      Удалить жанр
// @Description  Доступно ролям moderator и admin.
// @Tags         genres
// @Security     BearerAuth
// @Param        id   path  int  true  "ID жанра"
// @Success      204  "Жанр удалён"
// @Failure      400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure      401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403  {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404  {object}  response.ErrorResponse  "Жанр не найден"
// @Failure      500  {object}  response.ErrorResponse
// @Router       /genres/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	if err := h.genreService.Delete(ctx, id); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete genre")
		return
	}

	responseHandler.NoContentResponse()
}

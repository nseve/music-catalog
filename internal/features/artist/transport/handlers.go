package transport

import (
	"net/http"

	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/transport/request"
	"github.com/nseve/music-catalog/internal/core/transport/response"
	"github.com/nseve/music-catalog/internal/core/transport/utils"
)

// List godoc
// @Summary  Список исполнителей
// @Tags     artists
// @Produce  json
// @Param    limit   query     int  false  "Количество элементов"  minimum(1)  maximum(200)  default(50)
// @Param    offset  query     int  false  "Смещение"              minimum(0)  default(0)
// @Success  200     {array}   ArtistResponse
// @Failure  400     {object}  response.ErrorResponse  "Некорректные параметры запроса"
// @Failure  500     {object}  response.ErrorResponse
// @Router   /artists [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	limit, offset, err := getLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get query parameters")
		return
	}

	artistDomains, err := h.artistService.List(ctx, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to list artists")
		return
	}

	artistResponses := make([]ArtistResponse, 0, len(artistDomains))
	for _, d := range artistDomains {
		artistResponses = append(artistResponses, ArtistResponse{
			ID:      d.ID,
			Name:    d.Name,
			Country: d.Country,
		})
	}

	responseHandler.JSONResponse(artistResponses, http.StatusOK)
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
// @Summary  Получить исполнителя
// @Tags     artists
// @Produce  json
// @Param    id   path      int  true  "ID исполнителя"
// @Success  200  {object}  ArtistResponse
// @Failure  400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure  404  {object}  response.ErrorResponse  "Исполнитель не найден"
// @Failure  500  {object}  response.ErrorResponse
// @Router   /artists/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	artist, err := h.artistService.GetByID(ctx, id)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get artist")
		return
	}

	responseHandler.JSONResponse(ArtistResponse{
		ID:      artist.ID,
		Name:    artist.Name,
		Country: artist.Country,
	}, http.StatusOK)
}

// Create godoc
// @Summary      Создать исполнителя
// @Description  Доступно ролям moderator и admin. Имя от 1 до 255 символов, страна (необязательно) двухбуквенный код.
// @Tags         artists
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateArtistRequest  true  "Данные исполнителя"
// @Success      201      {object}  ArtistResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректное тело запроса, имя или код страны"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /artists [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	var req CreateArtistRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	created, err := h.artistService.Create(ctx, req.ToDomain())
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create artist")
		return
	}

	responseHandler.JSONResponse(ArtistResponse{
		ID:      created.ID,
		Name:    created.Name,
		Country: created.Country,
	}, http.StatusCreated)
}

// Update godoc
// @Summary      Изменить исполнителя
// @Description  Доступно ролям moderator и admin.
// @Tags         artists
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      int                 true  "ID исполнителя"
// @Param        request  body      PatchArtistRequest  true  "Изменяемые поля"
// @Success      200      {object}  ArtistResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректный ID, тело запроса, имя или код страны"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404      {object}  response.ErrorResponse  "Исполнитель не найден"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /artists/{id} [patch]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	var req PatchArtistRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	updated, err := h.artistService.Update(ctx, id, req.ToDomain())
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to update artist")
		return
	}

	responseHandler.JSONResponse(ArtistResponse{
		ID:      updated.ID,
		Name:    updated.Name,
		Country: updated.Country,
	}, http.StatusOK)
}

// Delete godoc
// @Summary      Удалить исполнителя
// @Description  Доступно ролям moderator и admin. Нельзя удалить исполнителя, у которого есть альбомы.
// @Tags         artists
// @Security     BearerAuth
// @Param        id   path  int  true  "ID исполнителя"
// @Success      204  "Исполнитель удалён"
// @Failure      400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure      401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403  {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404  {object}  response.ErrorResponse  "Исполнитель не найден"
// @Failure      409  {object}  response.ErrorResponse  "У исполнителя есть альбомы"
// @Failure      500  {object}  response.ErrorResponse
// @Router       /artists/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	if err := h.artistService.Delete(ctx, id); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete artist")
		return
	}

	responseHandler.NoContentResponse()
}

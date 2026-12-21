package transport

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/auth"
	"github.com/nseve/music-catalog/internal/core/domain"
	errs "github.com/nseve/music-catalog/internal/core/errors"
	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/transport/request"
	"github.com/nseve/music-catalog/internal/core/transport/response"
	"github.com/nseve/music-catalog/internal/core/transport/utils"
)

func viewerFromContext(ctx context.Context) domain.Viewer {
	claims, ok := auth.FromContext(ctx)
	if !ok {
		return domain.Viewer{}
	}

	return domain.NewViewer(claims.UserID, claims.Role)
}

// List godoc
// @Summary      Список коллекций
// @Description	 Возвращает публичные коллекции. Авторизованный пользователь дополнительно видит свои приватные коллекции.
// @Tags         collections
// @Produce      json
// @Security     BearerAuth
// @Param        user_id  query     int  false  "Только коллекции этого пользователя"
// @Param        limit    query     int  false  "Количество элементов"  minimum(1)  maximum(200)  default(50)
// @Param        offset   query     int  false  "Смещение"             minimum(0)  default(0)
// @Success      200      {array}   CollectionResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректные параметры запроса"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /collections [get]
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

// GetByID godoc
// @Summary      Получить коллекцию
// @Description  Публичная коллекция доступна всем. Приватная доступна только владельцу, для остальных отвечает 404.
// @Tags         collections
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "ID коллекции"
// @Success      200  {object}  CollectionResponse
// Failure       400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure      404  {object}  response.ErrorResponse  "Коллекция не найдена или недоступна"
// @Failure      500  {object}  response.ErrorResponse
// @Router       /collections/{id} [get]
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

// Create godoc
// @Summary      Создать коллекцию
// @Description  Создаёт коллекцию от имени текущего пользователя. Название от 1 до 255 символов.
// @Tags         collections
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateCollectionRequest true "Данные коллекции"
// @Success      201      {object}  CollectionResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректное тело запроса"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /collections [post]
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

// Update godoc
// @Summary      Изменить коллекцию
// @Description  Частичное обновление: передаются только изменяемые поля. Доступно только владельцу.
// @Tags         collections
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      int                     true  "ID коллекции"
// @Param        request  body      PatchCollectionRequest  true  "Изменяемые поля"
// @Success      200      {object}  CollectionResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректный ID, тело запроса или название"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Коллекция доступна для просмотра, но не для изменения"
// @Failure      404      {object}  response.ErrorResponse  "Коллекция не найдена или недоступна"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /collections/{id} [patch]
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

// Delete godoc
// @Summary      Удалить коллекцию
// @Description  Удаляет коллекцию вместе со связями с треками. Доступно только владельцу.
// @Tags         collections
// @Security     BearerAuth
// @Param        id   path  int  true  "ID коллекции"
// @Success      204  "Коллекция удалена"
// @Failure      400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure      401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403  {object}  response.ErrorResponse  "Коллекция доступна для просмотра, но не для удаления"
// @Failure      404  {object}  response.ErrorResponse  "Коллекция не найдена"
// @Failure      500  {object}  response.ErrorResponse
// @Router       /collections/{id} [delete]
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

// ListTracks godoc
// @Summary      Треки коллекции
// @Description  Возвращает треки коллекции в порядке добавления вместе с датой добавления (added_at).
// @Tags         collections
// @Produce      json
// @Security     BearerAuth
// @Param        id      path      int  true   "ID коллекции"
// @Param        limit   query     int  false  "Количество элементов"  minimum(1)  maximum(200)  default(50)
// @Param        offset  query     int  false  "Смещение"              minimum(0)  default(0)
// @Success      200     {array}   CollectionTrackResponse
// @Failure      400     {object}  response.ErrorResponse  "Некорректные параметры запроса"
// @Failure      404     {object}  response.ErrorResponse  "Коллекция не найдена или недоступна"
// @Failure      500     {object}  response.ErrorResponse
// @Router       /collections/{id}/tracks [get]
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

	responses := make([]CollectionTrackResponse, 0, len(tracks))
	for _, t := range tracks {
		responses = append(responses, CollectionTrackResponseFromDomain(t))
	}

	responseHandler.JSONResponse(responses, http.StatusOK)
}

// AddTrack godoc
// @Summary      Добавить трек в коллекцию
// @Description  Идемпотентная операция: повторное добавление того же трека не меняет состояние и тоже возвращает 204. Доступно только владельцу.
// @Tags         collections
// @Security     BearerAuth
// @Param        id        path  int  true  "ID коллекции"
// @Param        track_id  path  int  true  "ID трека"
// @Success      204       "Трек добавлен"
// @Failure      400       {object}  response.ErrorResponse  "Некорректные ID"
// @Failure      401       {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403       {object}  response.ErrorResponse  "Коллекция доступна для просмотра, но не для изменения"
// @Failure      404       {object}  response.ErrorResponse  "Коллекция или трек не найдены"
// @Failure      500       {object}  response.ErrorResponse
// @Router       /collections/{id}/tracks/{track_id} [put]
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

// RemoveTrack godoc
// @Summary      Убрать трек из коллекции
// @Description  Удаляет связь трека с коллекцией, сам трек остаётся в каталоге. Доступно только владельцу.
// @Tags         collections
// @Security     BearerAuth
// @Param        id        path  int  true  "ID коллекции"
// @Param        track_id  path  int  true  "ID трека"
// @Success      204       "Трек убран из коллекции"
// @Failure      400       {object}  response.ErrorResponse  "Некорректные ID"
// @Failure      401       {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403       {object}  response.ErrorResponse  "Коллекция доступна для просмотра, но не для изменения"
// @Failure      404       {object}  response.ErrorResponse  "Коллекция или трек не найдены"
// @Failure      500       {object}  response.ErrorResponse
// @Router       /collections/{id}/tracks/{track_id} [delete]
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

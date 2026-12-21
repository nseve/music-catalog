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
// @Summary  Список альбомов
// @Tags     albums
// @Produce  json
// @Param    artist_id  query     int  false  "Только альбомы этого исполнителя"
// @Param    limit      query     int  false  "Количество элементов"  minimum(1)  maximum(200)  default(50)
// @Param    offset     query     int  false  "Смещение"              minimum(0)  default(0)
// @Success  200        {array}   AlbumResponse
// @Failure  400        {object}  response.ErrorResponse  "Некорректные параметры запроса"
// @Failure  500        {object}  response.ErrorResponse
// @Router   /albums [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	queryParams, err := getArtistIDLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get query parameters")
		return
	}

	albumDomains, err := h.albumService.List(ctx, queryParams.artistID, queryParams.limit, queryParams.offset)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to list albums")
		return
	}

	albumResponses := make([]AlbumResponse, 0, len(albumDomains))
	for _, d := range albumDomains {
		albumResponses = append(albumResponses, ResponseFromDomain(d))
	}

	responseHandler.JSONResponse(albumResponses, http.StatusOK)
}

type queryParams struct {
	artistID *int
	limit    *int
	offset   *int
}

func getArtistIDLimitOffsetQueryParams(r *http.Request) (queryParams, error) {
	const (
		artistIDQueryParamKey = "artist_id"
		limitQueryParamKey    = "limit"
		offsetQueryParamKey   = "offset"
	)

	artistID, err := utils.GetIntQueryParam(r, artistIDQueryParamKey)
	if err != nil {
		return queryParams{}, err
	}

	limit, err := utils.GetIntQueryParam(r, limitQueryParamKey)
	if err != nil {
		return queryParams{}, err
	}

	offset, err := utils.GetIntQueryParam(r, offsetQueryParamKey)
	if err != nil {
		return queryParams{}, err
	}

	return queryParams{
		artistID: artistID,
		limit:    limit,
		offset:   offset,
	}, nil
}

// GetByID godoc
// @Summary  Получить альбом
// @Tags     albums
// @Produce  json
// @Param    id   path      int  true  "ID альбома"
// @Success  200  {object}  AlbumResponse
// @Failure  400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure  404  {object}  response.ErrorResponse  "Альбом не найден"
// @Failure  500  {object}  response.ErrorResponse
// @Router   /albums/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	albumDomain, err := h.albumService.GetByID(ctx, id)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get album")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(albumDomain), http.StatusOK)
}

// Create godoc
// @Summary      Создать альбом
// @Description  Доступно ролям moderator и admin. Название от 1 до 255 символов. Тип: album, single, ep или compilation. Дата релиза в формате YYYY-MM-DD.
// @Tags         albums
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateAlbumRequest  true  "Данные альбома"
// @Success      201      {object}  AlbumResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректное тело запроса, название, тип или дата"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      422      {object}  response.ErrorResponse  "Исполнитель не существует"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /albums [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	var req CreateAlbumRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	created, err := h.albumService.Create(ctx, req.ToDomain())
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create album")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(created), http.StatusCreated)
}

// Update godoc
// @Summary      Изменить альбом
// @Description  Доступно ролям moderator и admin. Частичное обновление.
// @Tags         albums
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      int                true  "ID альбома"
// @Param        request  body      PatchAlbumRequest  true  "Изменяемые поля"
// @Success      200      {object}  AlbumResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректный ID, тело запроса, название, тип или дата"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404      {object}  response.ErrorResponse  "Альбом не найден"
// @Failure      422      {object}  response.ErrorResponse  "Исполнитель не существует"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /albums/{id} [patch]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	var req PatchAlbumRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	updated, err := h.albumService.Update(ctx, id, req.ToDomain())
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to update album")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(updated), http.StatusOK)
}

// Delete godoc
// @Summary      Удалить альбом
// @Description  Доступно ролям moderator и admin.
// @Tags         albums
// @Security     BearerAuth
// @Param        id   path  int  true  "ID альбома"
// @Success      204  "Альбом удалён"
// @Failure      400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure      401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403  {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404  {object}  response.ErrorResponse  "Альбом не найден"
// @Failure      500  {object}  response.ErrorResponse
// @Router       /albums/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	if err := h.albumService.Delete(ctx, id); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete album")
		return
	}

	responseHandler.NoContentResponse()
}

// SetCover godoc
// @Summary      Загрузить обложку альбома
// @Description  Доступно ролям moderator и admin. Файл передаётся в поле cover. Форматы: JPEG, PNG, WebP. Максимальный размер 5 МБ. Существующая обложка заменяется.
// @Tags         albums
// @Accept       mpfd
// @Produce      json
// @Security     BearerAuth
// @Param        id     path      int   true  "ID альбома"
// @Param        cover  formData  file  true  "Файл обложки"
// @Success      200    {object}  AlbumResponse
// @Failure      400    {object}  response.ErrorResponse  "Некорректный ID, отсутствует файл, неподдерживаемый формат или слишком большой размер"
// @Failure      401    {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403    {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404    {object}  response.ErrorResponse  "Альбом не найден"
// @Failure      500    {object}  response.ErrorResponse
// @Router       /albums/{id}/cover [put]
func (h *Handler) SetCover(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	file, err := request.ParseFile(w, r, "cover", domain.MaxCoverSize)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to read cover")
		return
	}
	defer file.Close()

	updated, err := h.albumService.SetCover(ctx, id, file)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to set album cover")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(updated), http.StatusOK)
}

// GetCover godoc
// @Summary  Получить обложку альбома
// @Tags     albums
// @Produce  image/jpeg,image/png,image/webp
// @Param    id   path      int  true  "ID альбома"
// @Success  200  {file}    file  "Изображение обложки"
// @Failure  400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure  404  {object}  response.ErrorResponse  "Альбом не найден или у него нет обложки"
// @Failure  500  {object}  response.ErrorResponse
// @Router   /albums/{id}/cover [get]
func (h *Handler) GetCover(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	f, err := h.albumService.GetCover(ctx, id)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get album cover")
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to stat cover file")
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	http.ServeContent(w, r, f.Name(), info.ModTime(), f)
}

// DeleteCover godoc
// @Summary      Удалить обложку альбома
// @Description  Доступно ролям moderator и admin.
// @Tags         albums
// @Security     BearerAuth
// @Param        id   path  int  true  "ID альбома"
// @Success      204  "Обложка удалена"
// @Failure      400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure      401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403  {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404  {object}  response.ErrorResponse  "Альбом не найден или у него нет обложки"
// @Failure      500  {object}  response.ErrorResponse
// @Router       /albums/{id}/cover [delete]
func (h *Handler) DeleteCover(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	if err := h.albumService.DeleteCover(ctx, id); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete album cover")
		return
	}

	responseHandler.NoContentResponse()
}

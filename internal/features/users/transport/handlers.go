package transport

import (
	"net/http"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/transport/request"
	"github.com/nseve/music-catalog/internal/core/transport/response"
	"github.com/nseve/music-catalog/internal/core/transport/utils"
)

// Me godoc
// @Summary   Текущий пользователь
// @Tags      users
// @Produce   json
// @Security  BearerAuth
// @Success   200  {object}  UserResponse
// @Failure   401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure   404  {object}  response.ErrorResponse  "Пользователь не найден"
// @Failure   500  {object}  response.ErrorResponse
// @Router    /users/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	claims, err := currentClaims(ctx)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get claims")
		return
	}

	user, err := h.userService.GetByID(ctx, claims.UserID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get current user")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(user), http.StatusOK)
}

// UpdateMe godoc
// @Summary      Изменить свой профиль
// @Description  Частичное обновление: передаются только изменяемые поля (username, email).
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      PatchUserRequest  true  "Изменяемые поля"
// @Success      200      {object}  UserResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректное тело запроса, имя пользователя или email"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      404      {object}  response.ErrorResponse  "Пользователь не найден"
// @Failure      409      {object}  response.ErrorResponse  "Имя пользователя или email уже заняты"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /users/me [patch]
func (h *Handler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	claims, err := currentClaims(ctx)
	if err != nil {
		responseHandler.ErrorResponse(err, "authentication required")
		return
	}

	var req PatchUserRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	updated, err := h.userService.Update(ctx, claims.UserID, req.ToDomain())
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to update user")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(updated), http.StatusOK)
}

// ChangeMyPassword godoc
// @Summary   Сменить свой пароль
// @Tags      users
// @Accept    json
// @Security  BearerAuth
// @Param     request  body      ChangePasswordRequest  true  "Старый и новый пароли"
// @Success   204      "Пароль изменён"
// @Failure   400      {object}  response.ErrorResponse  "Некорректное тело запроса, неверный старый пароль или новый пароль не подходит"
// @Failure   401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure   404      {object}  response.ErrorResponse  "Пользователь не найден"
// @Failure   500      {object}  response.ErrorResponse
// @Router    /users/me/password [put]
func (h *Handler) ChangeMyPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	claims, err := currentClaims(ctx)
	if err != nil {
		responseHandler.ErrorResponse(err, "authentication required")
		return
	}

	var req ChangePasswordRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	if err := h.userService.ChangePassword(ctx, claims.UserID, req.OldPassword, req.NewPassword); err != nil {
		responseHandler.ErrorResponse(err, "failed to change password")
		return
	}

	responseHandler.NoContentResponse()
}

// DeleteMe godoc
// @Summary   Удалить свой профиль
// @Tags      users
// @Security  BearerAuth
// @Success   204  "Аккаунт удалён"
// @Failure   401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure   404  {object}  response.ErrorResponse  "Пользователь не найден"
// @Failure   500  {object}  response.ErrorResponse
// @Router    /users/me [delete]
func (h *Handler) DeleteMe(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	claims, err := currentClaims(ctx)
	if err != nil {
		responseHandler.ErrorResponse(err, "authentication required")
		return
	}

	if err := h.userService.Delete(ctx, claims.UserID); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete user")
		return
	}

	responseHandler.NoContentResponse()
}

// List godoc
// @Summary      Список пользователей
// @Description  Доступно только роли admin.
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        limit   query     int  false  "Количество элементов"  minimum(1)  maximum(200)  default(50)
// @Param        offset  query     int  false  "Смещение"              minimum(0)  default(0)
// @Success      200     {array}   UserResponse
// @Failure      400     {object}  response.ErrorResponse  "Некорректные параметры запроса"
// @Failure      401     {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403     {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      500     {object}  response.ErrorResponse
// @Router       /users [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	page, err := utils.GetPagination(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get pagination query parameters")
		return
	}

	userDomains, err := h.userService.List(ctx, page)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to list users")
		return
	}

	userResponses := make([]UserResponse, 0, len(userDomains))
	for _, d := range userDomains {
		userResponses = append(userResponses, ResponseFromDomain(d))
	}

	responseHandler.JSONResponse(userResponses, http.StatusOK)
}

// GetByID godoc
// @Summary      Получить пользователя
// @Description  Доступно только роли admin.
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "ID пользователя"
// @Success      200  {object}  UserResponse
// @Failure      400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure      401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403  {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404  {object}  response.ErrorResponse  "Пользователь не найден"
// @Failure      500  {object}  response.ErrorResponse
// @Router       /users/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	user, err := h.userService.GetByID(ctx, id)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(user), http.StatusOK)
}

// ChangeRole godoc
// @Summary      Изменить роль пользователя
// @Description  Доступно только роли admin. Допустимые роли: customer, moderator, admin. Свою роль изменить нельзя.
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      int                true  "ID пользователя"
// @Param        request  body      ChangeRoleRequest  true  "Новая роль"
// @Success      200      {object}  UserResponse
// @Failure      400      {object}  response.ErrorResponse  "Некорректный ID, тело запроса или роль"
// @Failure      401      {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403      {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404      {object}  response.ErrorResponse  "Пользователь не найден"
// @Failure      422      {object}  response.ErrorResponse  "Нельзя изменить собственную роль"
// @Failure      500      {object}  response.ErrorResponse
// @Router       /users/{id}/role [patch]
func (h *Handler) ChangeRole(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	claims, err := currentClaims(ctx)
	if err != nil {
		responseHandler.ErrorResponse(err, "authentication required")
		return
	}

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	var req ChangeRoleRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode request body")
		return
	}

	updated, err := h.userService.ChangeRole(ctx, claims.UserID, id, domain.Role(req.Role))
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to change user role")
		return
	}

	responseHandler.JSONResponse(ResponseFromDomain(updated), http.StatusOK)
}

// Delete godoc
// @Summary      Удалить пользователя
// @Description  Доступно только роли admin. Удалить самого себя через этот эндпоинт нельзя, используйте DELETE /users/me.
// @Tags         users
// @Security     BearerAuth
// @Param        id   path  int  true  "ID пользователя"
// @Success      204  "Пользователь удалён"
// @Failure      400  {object}  response.ErrorResponse  "Некорректный ID"
// @Failure      401  {object}  response.ErrorResponse  "Требуется авторизация"
// @Failure      403  {object}  response.ErrorResponse  "Недостаточно прав"
// @Failure      404  {object}  response.ErrorResponse  "Пользователь не найден"
// @Failure      422  {object}  response.ErrorResponse  "Нельзя удалить самого себя"
// @Failure      500  {object}  response.ErrorResponse
// @Router       /users/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := logger.FromContext(ctx)
	responseHandler := response.NewResponseHandler(log, w)

	claims, err := currentClaims(ctx)
	if err != nil {
		responseHandler.ErrorResponse(err, "authentication required")
		return
	}

	id, err := utils.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get path parameter \"id\"")
		return
	}

	if err := h.userService.DeleteByAdmin(ctx, claims.UserID, id); err != nil {
		responseHandler.ErrorResponse(err, "failed to delete user")
		return
	}

	responseHandler.NoContentResponse()
}

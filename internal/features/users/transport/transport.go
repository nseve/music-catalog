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

type UserService interface {
	List(ctx context.Context, page domain.Pagination) ([]domain.User, error)
	GetByID(ctx context.Context, id int) (domain.User, error)
	Create(ctx context.Context, user domain.User) (domain.User, error)
	Update(ctx context.Context, id int, patch domain.UserPatch) (domain.User, error)
	ChangePassword(ctx context.Context, id int, oldPassword string, newPassword string) error
	ChangeRole(ctx context.Context, actorID int, id int, role domain.Role) (domain.User, error)
	Delete(ctx context.Context, id int) error
	DeleteByAdmin(ctx context.Context, actorID int, id int) error
}

type Handler struct {
	userService UserService
}

func New(userService UserService) *Handler {
	return &Handler{
		userService: userService,
	}
}

func currentClaims(ctx context.Context) (auth.Claims, error) {
	claims, ok := auth.FromContext(ctx)
	if !ok {
		return auth.Claims{}, fmt.Errorf("no claims in context: %w", errs.ErrUnauthorized)
	}

	return claims, nil
}

// users/me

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
	}

	if err := h.userService.ChangePassword(ctx, claims.UserID, req.OldPassword, req.NewPassword); err != nil {
		responseHandler.ErrorResponse(err, "failed to change password")
		return
	}

	responseHandler.NoContentResponse()
}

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

// admin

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

func (h *Handler) Routes(authn, admin middleware.Middleware) []server.Route {
	self := []middleware.Middleware{authn}
	adminOnly := []middleware.Middleware{authn, admin}

	return []server.Route{
		{
			Method:      http.MethodGet,
			Path:        "/users/me",
			Handler:     h.Me,
			Middlewares: self,
		},
		{
			Method:      http.MethodPatch,
			Path:        "/users/me",
			Handler:     h.UpdateMe,
			Middlewares: self,
		},
		{
			Method:      http.MethodPut,
			Path:        "/users/me/password",
			Handler:     h.ChangeMyPassword,
			Middlewares: self,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/users/me",
			Handler:     h.DeleteMe,
			Middlewares: self,
		},
		{
			Method:      http.MethodGet,
			Path:        "/users",
			Handler:     h.List,
			Middlewares: adminOnly,
		},
		{
			Method:      http.MethodGet,
			Path:        "/users/{id}",
			Handler:     h.GetByID,
			Middlewares: adminOnly,
		},
		{
			Method:      http.MethodPatch,
			Path:        "/users/{id}/role",
			Handler:     h.ChangeRole,
			Middlewares: adminOnly,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/users/{id}",
			Handler:     h.Delete,
			Middlewares: adminOnly,
		},
	}
}

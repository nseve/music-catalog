package transport

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/auth"
	"github.com/nseve/music-catalog/internal/core/domain"
	errs "github.com/nseve/music-catalog/internal/core/errors"
	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	"github.com/nseve/music-catalog/internal/core/transport/server"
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

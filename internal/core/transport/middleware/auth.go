package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/nseve/music-catalog/internal/core/auth"
	"github.com/nseve/music-catalog/internal/core/domain"
	errs "github.com/nseve/music-catalog/internal/core/errors"
	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/transport/response"
)

const bearerPrefix = "Bearer "

func RequiredAuth(tokenManager *auth.TokenManager) Middleware {
	return authenticate(tokenManager, true)
}

func OptionalAuth(tokenManager *auth.TokenManager) Middleware {
	return authenticate(tokenManager, false)
}

func authenticate(tokenManager *auth.TokenManager, isRequired bool) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := logger.FromContext(ctx)
			responseHandler := response.NewResponseHandler(log, w)

			header := r.Header.Get("Authorization")
			if header == "" && !isRequired {
				next.ServeHTTP(w, r)
				return
			}

			raw, ok := strings.CutPrefix(header, bearerPrefix)
			if !ok || raw == "" {
				w.Header().Set("WWW-Authenticate", "Bearer")
				responseHandler.ErrorResponse(
					fmt.Errorf("missing bearer token: %w", errs.ErrUnauthorized),
					"authentication required",
				)
				return
			}

			claims, err := tokenManager.Parse(raw)
			if err != nil {
				w.Header().Set("WWW-Authenticate", "Bearer")
				responseHandler.ErrorResponse(err, "invalid access token")
				return
			}

			ctx = auth.ToContext(ctx, claims)
			ctx = logger.ToContext(ctx, log.With(
				slog.Int("user_id", claims.UserID),
				slog.String("user_role", string(claims.Role)),
			))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(roles ...domain.Role) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := logger.FromContext(ctx)
			responseHandler := response.NewResponseHandler(log, w)

			claims, ok := auth.FromContext(ctx)
			if !ok {
				responseHandler.ErrorResponse(
					fmt.Errorf("no claims in context: %w", errs.ErrUnauthorized),
					"authentication required",
				)
				return
			}

			if !slices.Contains(roles, claims.Role) {
				responseHandler.ErrorResponse(
					fmt.Errorf("role %q is not allowed: %w", claims.Role, errs.ErrForbidden),
					"insufficient permissions",
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

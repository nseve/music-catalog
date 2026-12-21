package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/nseve/music-catalog/internal/core/auth"
	"github.com/nseve/music-catalog/internal/core/db"
	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/logger"
	"github.com/nseve/music-catalog/internal/core/storage"
	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	"github.com/nseve/music-catalog/internal/core/transport/server"
	album_repository "github.com/nseve/music-catalog/internal/features/album/repository"
	album_service "github.com/nseve/music-catalog/internal/features/album/service"
	album_transport "github.com/nseve/music-catalog/internal/features/album/transport"
	artist_repository "github.com/nseve/music-catalog/internal/features/artist/repository"
	artist_service "github.com/nseve/music-catalog/internal/features/artist/service"
	artist_transport "github.com/nseve/music-catalog/internal/features/artist/transport"
	auth_service "github.com/nseve/music-catalog/internal/features/auth/service"
	auth_transport "github.com/nseve/music-catalog/internal/features/auth/transport"
	collection_repository "github.com/nseve/music-catalog/internal/features/collection/repository"
	collection_service "github.com/nseve/music-catalog/internal/features/collection/service"
	collection_transport "github.com/nseve/music-catalog/internal/features/collection/transport"
	genre_repository "github.com/nseve/music-catalog/internal/features/genre/repository"
	genre_service "github.com/nseve/music-catalog/internal/features/genre/service"
	genre_transport "github.com/nseve/music-catalog/internal/features/genre/transport"
	track_repository "github.com/nseve/music-catalog/internal/features/track/repository"
	track_service "github.com/nseve/music-catalog/internal/features/track/service"
	track_transport "github.com/nseve/music-catalog/internal/features/track/transport"
	user_repository "github.com/nseve/music-catalog/internal/features/users/repository"
	user_service "github.com/nseve/music-catalog/internal/features/users/service"
	user_transport "github.com/nseve/music-catalog/internal/features/users/transport"

	_ "github.com/nseve/music-catalog/docs"
)

// @title           Music Catalog API
// @version         1.0
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Формат: "Bearer <token>"
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	log, logFileClose, err := logger.New(logger.NewConfigMust())
	if err != nil {
		fmt.Println("create logger:", err)
		os.Exit(1)
	}
	defer func() {
		if err := logFileClose(); err != nil {
			fmt.Println("close log file:", err)
		}
	}()

	log.Info("initializing postgres connection pool")
	pool, err := db.New(ctx, db.NewConfigMust())
	if err != nil {
		log.Error("failed to create connection pool", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	txManager := db.NewTransactor(pool)

	coverStorage, err := storage.NewLocal(storage.NewConfigMust().Dir, log)
	if err != nil {
		log.Error("failed to init cover storage", slog.Any("error", err))
		os.Exit(1)
	}
	defer coverStorage.Close()

	tokenManager, err := auth.NewTokenManager(auth.NewConfigMust())
	if err != nil {
		log.Error("failed to init token manager", slog.Any("error", err))
		os.Exit(1)
	}

	log.Info("initializing feature", slog.String("feature", "genre"))
	genreRepository := genre_repository.New(pool)
	genreService := genre_service.New(genreRepository, txManager)
	genreHandler := genre_transport.New(genreService)

	log.Info("initializing feature", slog.String("feature", "artist"))
	artistRepository := artist_repository.New(pool)
	artistService := artist_service.New(artistRepository, txManager)
	artistHandler := artist_transport.New(artistService)

	log.Info("initializing feature", slog.String("feature", "album"))
	albumRepository := album_repository.New(pool)
	albumService := album_service.New(albumRepository, txManager, coverStorage)
	albumHandler := album_transport.New(albumService)

	log.Info("initializing feature", slog.String("feature", "track"))
	trackRepository := track_repository.New(pool)
	trackService := track_service.New(trackRepository, txManager)
	trackHandler := track_transport.New(trackService)

	log.Info("initializing feature", slog.String("feature", "user"))
	userRepository := user_repository.New(pool)
	userService := user_service.New(userRepository, txManager)
	userHandler := user_transport.New(userService)

	log.Info("initializing feature", slog.String("feature", "auth"))
	authService, err := auth_service.New(userService, tokenManager)
	if err != nil {
		log.Error("failed to init auth service", slog.Any("error", err))
		os.Exit(1)
	}
	authHandler := auth_transport.New(authService)

	log.Info("initializing feature", slog.String("feature", "collection"))
	collectionRepository := collection_repository.New(pool)
	collectionService := collection_service.New(collectionRepository, txManager)
	collectionHandler := collection_transport.New(collectionService)

	requiredAuth := middleware.RequiredAuth(tokenManager)
	optionalAuth := middleware.OptionalAuth(tokenManager)
	staff := middleware.RequireRole(domain.RoleModerator, domain.RoleAdmin)
	admin := middleware.RequireRole(domain.RoleAdmin)

	srv := server.New(
		server.NewConfigMust(),
		log,
		middleware.RequestID(),
		middleware.Logger(log),
		middleware.Panic(),
		middleware.Trace(),
	)

	v1 := server.NewAPIVersionRouter(server.ApiVersion1)
	v1.RegisterRoutes(authHandler.Routes()...)
	v1.RegisterRoutes(userHandler.Routes(requiredAuth, admin)...)
	v1.RegisterRoutes(genreHandler.Routes(requiredAuth, staff)...)
	v1.RegisterRoutes(artistHandler.Routes(requiredAuth, staff)...)
	v1.RegisterRoutes(albumHandler.Routes(requiredAuth, staff)...)
	v1.RegisterRoutes(trackHandler.Routes(requiredAuth, staff)...)
	v1.RegisterRoutes(collectionHandler.Routes(requiredAuth, optionalAuth)...)

	srv.RegisterAPIRouters(v1)
	srv.RegisterSwagger()

	if err := srv.Run(ctx); err != nil {
		log.Error("server run error", slog.Any("error", err))
	}
}

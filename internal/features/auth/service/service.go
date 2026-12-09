package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/nseve/music-catalog/internal/core/auth"
	"github.com/nseve/music-catalog/internal/core/domain"
	errs "github.com/nseve/music-catalog/internal/core/errors"
)

type UserService interface {
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	Create(ctx context.Context, user domain.User) (domain.User, error)
}

type TokenIssuer interface {
	Issue(user domain.User) (string, error)
}

type Service struct {
	userService UserService
	tokenIssuer TokenIssuer

	dummyHash string
}

func New(userService UserService, tokenIssuer TokenIssuer) (*Service, error) {
	dummyHash, err := auth.HashPassword("timing-equalizer-password")
	if err != nil {
		return nil, fmt.Errorf("create dummy hash: %w", err)
	}

	return &Service{
		userService: userService,
		tokenIssuer: tokenIssuer,
		dummyHash:   dummyHash,
	}, nil
}

func (s *Service) Register(
	ctx context.Context,
	username string,
	email string,
	password string,
) (domain.User, error) {
	if err := auth.ValidatePassword(password); err != nil {
		return domain.User{}, fmt.Errorf("vaildate password: %w", err)
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}

	user := domain.NewUserUninitialized(username, email, hash, domain.RoleCustomer)

	created, err := s.userService.Create(ctx, user)
	if err != nil {
		return domain.User{}, err
	}

	return created, nil
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.userService.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			_ = auth.ComparePassword(s.dummyHash, password)
			return "", fmt.Errorf("invalid credentials: %w", errs.ErrUnauthorized)
		}
		return "", err
	}

	if err := auth.ComparePassword(user.PasswordHash, password); err != nil {
		if errors.Is(err, auth.ErrPasswordMismatch) {
			return "", fmt.Errorf("invalid credentials: %w", errs.ErrUnauthorized)
		}
		return "", fmt.Errorf("compare password: %w", err)
	}

	token, err := s.tokenIssuer.Issue(user)
	if err != nil {
		return "", fmt.Errorf("issue token: %w", err)
	}

	return token, nil
}

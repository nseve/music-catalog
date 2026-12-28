package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/nseve/music-catalog/internal/core/auth"
	"github.com/nseve/music-catalog/internal/core/domain"
	errs "github.com/nseve/music-catalog/internal/core/errors"
)

type UserRepository interface {
	List(ctx context.Context, page domain.Pagination) ([]domain.User, error)
	GetByID(ctx context.Context, id int) (domain.User, error)
	GetByIDForUpdate(ctx context.Context, id int) (domain.User, error)
	GetByEmail(ctx context.Context, email string) (domain.User, error)
	Create(ctx context.Context, user domain.User) (domain.User, error)
	Update(ctx context.Context, id int, user domain.User) (domain.User, error)
	UpdateRole(ctx context.Context, id int, role domain.Role) (domain.User, error)
	Delete(ctx context.Context, id int) error
}

type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	userRepository UserRepository
	txManager      TxManager
}

func New(userRepository UserRepository, txManager TxManager) *Service {
	return &Service{
		userRepository: userRepository,
		txManager:      txManager,
	}
}

func (s *Service) List(ctx context.Context, page domain.Pagination) ([]domain.User, error) {
	if err := page.Validate(); err != nil {
		return nil, fmt.Errorf("validate pagination: %w", err)
	}

	users, err := s.userRepository.List(ctx, page)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	return users, nil
}

func (s *Service) GetByID(ctx context.Context, id int) (domain.User, error) {
	user, err := s.userRepository.GetByID(ctx, id)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (s *Service) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	user, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

func (s *Service) Create(ctx context.Context, user domain.User) (domain.User, error) {
	if err := user.Validate(); err != nil {
		return domain.User{}, fmt.Errorf("validate user: %w", err)
	}

	created, err := s.userRepository.Create(ctx, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return created, nil
}

func (s *Service) Update(ctx context.Context, id int, patch domain.UserPatch) (domain.User, error) {
	var updated domain.User
	err := s.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		user, err := s.userRepository.GetByIDForUpdate(ctx, id)
		if err != nil {
			return fmt.Errorf("get user for update: %w", err)
		}

		if err := user.ApplyPatch(patch); err != nil {
			return fmt.Errorf("apply user patch: %w", err)
		}

		updated, err = s.userRepository.Update(ctx, id, user)
		if err != nil {
			return fmt.Errorf("update user: %w", err)
		}

		return nil
	})
	if err != nil {
		return domain.User{}, err
	}

	return updated, nil
}

func (s *Service) ChangePassword(ctx context.Context, id int, oldPassword string, newPassword string) error {
	if err := auth.ValidatePassword(newPassword); err != nil {
		return fmt.Errorf("validate new password: %w", err)
	}

	return s.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		user, err := s.userRepository.GetByIDForUpdate(ctx, id)
		if err != nil {
			return fmt.Errorf("get user for update: %w", err)
		}

		if err := auth.ComparePassword(user.PasswordHash, oldPassword); err != nil {
			if errors.Is(err, auth.ErrPasswordMismatch) {
				return fmt.Errorf("old password is incorrect: %w", errs.ErrInvalidArgument)
			}
			return fmt.Errorf("compare password: %w", err)
		}

		if user.PasswordHash, err = auth.HashPassword(newPassword); err != nil {
			return fmt.Errorf("hash password: %w", err)
		}

		_, err = s.userRepository.Update(ctx, id, user)
		if err != nil {
			return fmt.Errorf("update password hash: %w", err)
		}

		return nil
	})
}

func (s *Service) ChangeRole(ctx context.Context, actorID int, id int, role domain.Role) (domain.User, error) {
	if !role.IsValid() {
		return domain.User{}, fmt.Errorf("inalid role: %w", errs.ErrInvalidArgument)
	}

	if actorID == id {
		return domain.User{}, fmt.Errorf("cannot change own role: %w", errs.ErrUnprocessableEntity)
	}

	updated, err := s.userRepository.UpdateRole(ctx, id, role)
	if err != nil {
		return domain.User{}, fmt.Errorf("update user role: %w", err)
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if err := s.userRepository.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	return nil
}

func (s *Service) DeleteByAdmin(ctx context.Context, actorID int, id int) error {
	if actorID == id {
		return fmt.Errorf("admin cannot delete themselves here: %w", errs.ErrUnprocessableEntity)
	}

	return s.Delete(ctx, id)
}

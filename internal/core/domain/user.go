package domain

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	errs "github.com/nseve/music-catalog/internal/core/errors"
)

const (
	usernameMinLen = 3
	usernameMaxLen = 50
	emailMaxLen    = 255
)

type Role string

const (
	RoleCustomer  Role = "customer"
	RoleModerator Role = "moderator"
	RoleAdmin     Role = "admin"
)

func (r Role) IsValid() bool {
	switch r {
	case RoleCustomer, RoleModerator, RoleAdmin:
		return true
	}
	return false
}

type User struct {
	ID           int
	Username     string
	Email        string
	PasswordHash string
	Role         Role
}

func NewUser(id int, username, email, passwordHash string, role Role) User {
	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))

	return User{
		ID:           id,
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		Role:         role,
	}
}

func NewUserUninitialized(username, email, passwordHash string, role Role) User {
	return NewUser(UninitializedID, username, email, passwordHash, role)
}

func (u *User) Validate() error {
	usernameLen := utf8.RuneCountInString(u.Username)
	if usernameLen < usernameMinLen || usernameLen > usernameMaxLen {
		return fmt.Errorf(
			"username length must be between %d and %d (got %d): %w",
			usernameMinLen, usernameMaxLen, usernameLen, errs.ErrInvalidArgument,
		)
	}

	if len(u.Email) > emailMaxLen {
		return fmt.Errorf("email is too long: %w", errs.ErrInvalidArgument)
	}

	addr, err := mail.ParseAddress(u.Email)
	if err != nil || addr.Address != u.Email {
		return fmt.Errorf("invalid email: %w", errs.ErrInvalidArgument)
	}

	if !u.Role.IsValid() {
		return fmt.Errorf("inalid role: %w", errs.ErrInvalidArgument)
	}

	return nil
}

type UserPatch struct {
	Username *string
	Email    *string
}

func NewUserPatch(username *string, email *string) UserPatch {
	return UserPatch{
		Username: username,
		Email:    email,
	}
}

func (u *User) ApplyPatch(patch UserPatch) error {
	tmp := *u

	if patch.Username != nil {
		tmp.Username = *patch.Username
	}

	if patch.Email != nil {
		tmp.Email = *patch.Email
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched user: %w", err)
	}

	*u = tmp

	return nil
}

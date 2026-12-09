package auth

import (
	"errors"
	"fmt"
	"unicode/utf8"

	errs "github.com/nseve/music-catalog/internal/core/errors"
	"golang.org/x/crypto/bcrypt"
)

const (
	passwordMinLen   = 8
	passwordMaxBytes = 72
)

var ErrPasswordMismatch = errors.New("password mismatch")

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("generate bcrypt hash: %w", err)
	}

	return string(hash), nil
}

func ComparePassword(hash string, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return ErrPasswordMismatch
	}

	if err != nil {
		return fmt.Errorf("compare bcrypt hash: %w", err)
	}

	return nil
}

func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < passwordMinLen {
		return fmt.Errorf(
			"password must be at least %d characters: %w",
			passwordMinLen,
			errs.ErrInvalidArgument,
		)
	}

	if len(password) > passwordMaxBytes {
		return fmt.Errorf(
			"password must be at most %d bytes: %w",
			passwordMaxBytes,
			errs.ErrInvalidArgument,
		)
	}

	return nil
}

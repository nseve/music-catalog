package auth

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/nseve/music-catalog/internal/core/domain"
	errs "github.com/nseve/music-catalog/internal/core/errors"
)

const (
	minSecretLen = 32
	issuer       = "music-catalog"
)

type Claims struct {
	UserID int
	Role   domain.Role
}

type tokenClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	secret []byte
	ttl    time.Duration
}

func NewTokenManager(cfg Config) (*TokenManager, error) {
	if len(cfg.Secret) < minSecretLen {
		return nil, fmt.Errorf("jwt secret must be at least %d bytes", minSecretLen)
	}

	if cfg.AccessTTL <= 0 {
		return nil, fmt.Errorf("jwt access ttl must be positive")
	}

	return &TokenManager{
		secret: []byte(cfg.Secret),
		ttl:    cfg.AccessTTL,
	}, nil
}

func (m *TokenManager) Issue(user domain.User) (string, error) {
	now := time.Now()

	claims := tokenClaims{
		Role: string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   strconv.Itoa(user.ID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return signed, nil
}

func (m *TokenManager) Parse(raw string) (Claims, error) {
	var tc tokenClaims

	_, err := jwt.ParseWithClaims(
		raw,
		&tc,
		func(*jwt.Token) (any, error) {
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuer(issuer),
	)
	if err != nil {
		return Claims{}, fmt.Errorf("invalid or expired token: %w", errs.ErrUnauthorized)
	}

	id, err := strconv.Atoi(tc.Subject)
	if err != nil {
		return Claims{}, fmt.Errorf("invalid token subject: %w", errs.ErrUnauthorized)
	}

	role := domain.Role(tc.Role)
	if !role.IsValid() {
		return Claims{}, fmt.Errorf("invalid token role: %w", errs.ErrUnauthorized)
	}

	return Claims{
		UserID: id,
		Role:   role,
	}, nil
}

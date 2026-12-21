package transport

import "github.com/nseve/music-catalog/internal/core/domain"

type RegisterRequest struct {
	Username string `json:"username" example:"user"`
	Email    string `json:"email"    example:"user@mail.com"`
	Password string `json:"password" example:"password"`
}

type RegisterResponse struct {
	ID       int    `json:"id"       example:"1"`
	Username string `json:"username" example:"user"`
	Email    string `json:"email"    example:"user@mail.com"`
	Role     string `json:"role"     example:"customer"`
}

func RegisterResponseFromDomain(user domain.User) RegisterResponse {
	return RegisterResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     string(user.Role),
	}
}

type LoginRequest struct {
	Email    string `json:"email"    example:"user@mail.com"`
	Password string `json:"password" example:"password"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token" example:"your.jwt.token"`
	TokenType   string `json:"token_type"   example:"Bearer"`
}

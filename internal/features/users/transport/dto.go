package transport

import "github.com/nseve/music-catalog/internal/core/domain"

type PatchUserRequest struct {
	Username *string `json:"username" example:"user"`
	Email    *string `json:"email"    example:"user@email.com"`
}

func (p *PatchUserRequest) ToDomain() domain.UserPatch {
	return domain.NewUserPatch(p.Username, p.Email)
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" example:"oldPassword"`
	NewPassword string `json:"new_password" example:"newPassword"`
}

type ChangeRoleRequest struct {
	Role string `json:"role" example:"moderator"`
}

type UserResponse struct {
	ID       int    `json:"id"       example:"1"`
	Username string `json:"username" example:"user"`
	Email    string `json:"email"    example:"user@email.com"`
	Role     string `json:"role"     example:"customer"`
}

func ResponseFromDomain(user domain.User) UserResponse {
	return UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     string(user.Role),
	}
}

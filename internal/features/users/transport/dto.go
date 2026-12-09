package transport

import "github.com/nseve/music-catalog/internal/core/domain"

type PatchUserRequest struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
}

func (p *PatchUserRequest) ToDomain() domain.UserPatch {
	return domain.NewUserPatch(p.Username, p.Email)
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type ChangeRoleRequest struct {
	Role string `json:"role"`
}

type UserResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

func ResponseFromDomain(user domain.User) UserResponse {
	return UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     string(user.Role),
	}
}

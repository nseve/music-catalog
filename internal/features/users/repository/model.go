package repository

import "github.com/nseve/music-catalog/internal/core/domain"

type UserModel struct {
	ID           int
	Username     string
	Email        string
	PasswordHash string
	Role         string
}

func (m *UserModel) ToDomain() domain.User {
	return domain.NewUser(
		m.ID,
		m.Username,
		m.Email,
		m.PasswordHash,
		domain.Role(m.Role),
	)
}

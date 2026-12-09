package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/nseve/music-catalog/internal/core/db"
	"github.com/nseve/music-catalog/internal/core/domain"
	errs "github.com/nseve/music-catalog/internal/core/errors"
)

type Repository struct {
	pool *db.Pool
}

func New(pool *db.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}

func (r *Repository) List(ctx context.Context, page domain.Pagination) ([]domain.User, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		SELECT id, username, email, password_hash, role
		FROM mc.users
		ORDER BY id ASC
		LIMIT $1
		OFFSET $2;
	`

	rows, err := r.pool.Querier(ctx).Query(queryCtx, sqlQuery, page.Limit, page.Offset)
	if err != nil {
		return nil, fmt.Errorf("pool query: %w", err)
	}
	defer rows.Close()

	var userModels []UserModel
	for rows.Next() {
		var userModel UserModel
		if err := rows.Scan(
			&userModel.ID,
			&userModel.Username,
			&userModel.Email,
			&userModel.PasswordHash,
			&userModel.Role,
		); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		userModels = append(userModels, userModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	userDomains := make([]domain.User, 0, len(userModels))
	for _, m := range userModels {
		userDomains = append(userDomains, m.ToDomain())
	}

	return userDomains, nil
}

func (r *Repository) GetByID(ctx context.Context, id int) (domain.User, error) {
	return r.getByID(ctx, id, false)
}

func (r *Repository) GetByIDForUpdate(ctx context.Context, id int) (domain.User, error) {
	return r.getByID(ctx, id, true)
}

func (r *Repository) getByID(ctx context.Context, id int, forUpdate bool) (domain.User, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		SELECT id, username, email, password_hash, role
		FROM mc.users
		WHERE id = $1
		%s;
	`

	if forUpdate {
		sqlQuery = fmt.Sprintf(sqlQuery, "FOR UPDATE")
	} else {
		sqlQuery = fmt.Sprintf(sqlQuery, "")
	}

	row := r.pool.Querier(ctx).QueryRow(queryCtx, sqlQuery, id)

	var userModel UserModel
	if err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.Email,
		&userModel.PasswordHash,
		&userModel.Role,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with id: %d: %w", id, errs.ErrNotFound)
		}
		return domain.User{}, fmt.Errorf("scan row: %w", err)
	}

	return userModel.ToDomain(), nil
}

func (r *Repository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		SELECT id, username, email, password_hash, role
		FROM mc.users
		WHERE email = $1;
	`

	row := r.pool.Querier(ctx).QueryRow(queryCtx, sqlQuery, email)

	var userModel UserModel
	if err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.Email,
		&userModel.PasswordHash,
		&userModel.Role,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with email: %s: %w", email, errs.ErrNotFound)
		}
		return domain.User{}, fmt.Errorf("scan row: %w", err)
	}

	return userModel.ToDomain(), nil
}

func (r *Repository) Create(ctx context.Context, user domain.User) (domain.User, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		INSERT INTO mc.users(username, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, username, email, password_hash, role;
	`

	row := r.pool.Querier(ctx).QueryRow(
		queryCtx,
		sqlQuery,
		user.Username,
		user.Email,
		user.PasswordHash,
		string(user.Role),
	)

	var userModel UserModel
	if err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.Email,
		&userModel.PasswordHash,
		&userModel.Role,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == db.CodeUniqueViolation {
			return domain.User{}, fmt.Errorf("user already exists: %w", errs.ErrConflict)
		}
		return domain.User{}, fmt.Errorf("scan row: %w", err)
	}

	return userModel.ToDomain(), nil
}

func (r *Repository) Update(ctx context.Context, id int, user domain.User) (domain.User, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		UPDATE mc.users
		SET
			username = $1,
			email = $2,
			password_hash = $3,
			role = $4
		WHERE id = $5
		RETURNING id, username, email, password_hash, role;
	`

	row := r.pool.Querier(ctx).QueryRow(
		queryCtx,
		sqlQuery,
		user.Username,
		user.Email,
		user.PasswordHash,
		string(user.Role),
		id,
	)

	var userModel UserModel
	if err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.Email,
		&userModel.PasswordHash,
		&userModel.Role,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == db.CodeUniqueViolation {
			return domain.User{}, fmt.Errorf("user already exists: %w", errs.ErrConflict)
		}
		return domain.User{}, fmt.Errorf("scan row: %w", err)
	}

	return userModel.ToDomain(), nil
}

func (r *Repository) UpdateRole(ctx context.Context, id int, role domain.Role) (domain.User, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		UPDATE mc.users
		SET
			role = $1
		WHERE id = $2
		RETURNING id, username, email, password_hash, role;
	`

	row := r.pool.Querier(ctx).QueryRow(queryCtx, sqlQuery, string(role), id)

	var userModel UserModel
	if err := row.Scan(
		&userModel.ID,
		&userModel.Username,
		&userModel.Email,
		&userModel.PasswordHash,
		&userModel.Role,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with id: %d: %w", id, errs.ErrNotFound)
		}
		return domain.User{}, fmt.Errorf("scan row: %w", err)
	}

	return userModel.ToDomain(), nil
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		DELETE FROM mc.users
		WHERE id = $1;
	`

	cmdTag, err := r.pool.Querier(ctx).Exec(queryCtx, sqlQuery, id)
	if err != nil {
		return fmt.Errorf("pool exec: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("user with id: %d: %w", id, errs.ErrNotFound)
	}

	return nil
}

package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

func (r *Repository) List(ctx context.Context, filter domain.TrackFilter, page domain.Pagination) ([]domain.Track, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		SELECT id, album_id, genre_id, title, duration, track_number, is_explicit
		FROM mc.track
		%s
		ORDER BY album_id ASC, track_number ASC
		LIMIT $1
		OFFSET $2;
	`

	args := []any{page.Limit, page.Offset}

	var conds []string
	if filter.AlbumID != nil {
		args = append(args, filter.AlbumID)
		conds = append(conds, fmt.Sprintf("album_id = $%d", len(args)))
	}

	if filter.GenreID != nil {
		args = append(args, filter.GenreID)
		conds = append(conds, fmt.Sprintf("genre_id = $%d", len(args)))
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	sqlQuery = fmt.Sprintf(sqlQuery, where)

	rows, err := r.pool.Querier(ctx).Query(queryCtx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("pool query: %w", err)
	}
	defer rows.Close()

	var trackModels []TrackModel
	for rows.Next() {
		var trackModel TrackModel
		if err := rows.Scan(
			&trackModel.ID,
			&trackModel.AlbumID,
			&trackModel.GenreID,
			&trackModel.Title,
			&trackModel.Duration,
			&trackModel.TrackNumber,
			&trackModel.IsExplicit,
		); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		trackModels = append(trackModels, trackModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	trackDomains := make([]domain.Track, 0, len(trackModels))
	for _, m := range trackModels {
		trackDomains = append(trackDomains, m.ToDomain())
	}

	return trackDomains, nil
}

func (r *Repository) GetByID(ctx context.Context, id int) (domain.Track, error) {
	return r.getByID(ctx, id, false)
}

func (r *Repository) GetByIDForUpdate(ctx context.Context, id int) (domain.Track, error) {
	return r.getByID(ctx, id, true)
}

func (r *Repository) getByID(ctx context.Context, id int, forUpdate bool) (domain.Track, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		SELECT id, album_id, genre_id, title, duration, track_number, is_explicit
		FROM mc.track
		WHERE id = $1
		%s;
	`

	if forUpdate {
		sqlQuery = fmt.Sprintf(sqlQuery, "FOR UPDATE;")
	} else {
		sqlQuery = fmt.Sprintf(sqlQuery, "")
	}

	row := r.pool.Querier(ctx).QueryRow(queryCtx, sqlQuery, id)

	var trackModel TrackModel
	if err := row.Scan(
		&trackModel.ID,
		&trackModel.AlbumID,
		&trackModel.GenreID,
		&trackModel.Title,
		&trackModel.Duration,
		&trackModel.TrackNumber,
		&trackModel.IsExplicit,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Track{}, fmt.Errorf("track with id: %d: %w", id, errs.ErrNotFound)
		}
		return domain.Track{}, fmt.Errorf("scan row: %w", err)
	}

	return trackModel.ToDomain(), nil
}

func (r *Repository) Create(ctx context.Context, track domain.Track) (domain.Track, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		INSERT INTO mc.track(album_id, genre_id, title, duration, track_number, is_explicit)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, album_id, genre_id, title, duration, track_number, is_explicit;
	`

	row := r.pool.Querier(ctx).QueryRow(
		queryCtx,
		sqlQuery,
		track.AlbumID,
		track.GenreID,
		track.Title,
		track.Duration,
		track.TrackNumber,
		track.IsExplicit,
	)

	var trackModel TrackModel
	if err := row.Scan(
		&trackModel.ID,
		&trackModel.AlbumID,
		&trackModel.GenreID,
		&trackModel.Title,
		&trackModel.Duration,
		&trackModel.TrackNumber,
		&trackModel.IsExplicit,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case db.CodeUniqueViolation:
				return domain.Track{}, fmt.Errorf(
					"track already exists: %w",
					errs.ErrConflict,
				)
			case db.CodeForeignKeyViolation:
				return domain.Track{}, fmt.Errorf(
					"album or genre does not exist: %w",
					errs.ErrUnprocessableEntity,
				)
			}
		}

		return domain.Track{}, fmt.Errorf("scan row: %w", err)
	}

	return trackModel.ToDomain(), nil
}

func (r *Repository) Update(ctx context.Context, id int, track domain.Track) (domain.Track, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		UPDATE mc.track
		SET
			album_id = $1,
			genre_id = $2,
			title = $3,
			duration = $4,
			track_number = $5,
			is_explicit = $6
		WHERE id = $7
		RETURNING id, album_id, genre_id, title, duration, track_number, is_explicit;
	`

	row := r.pool.Querier(ctx).QueryRow(
		queryCtx,
		sqlQuery,
		track.AlbumID,
		track.GenreID,
		track.Title,
		track.Duration,
		track.TrackNumber,
		track.IsExplicit,
		id,
	)

	var trackModel TrackModel
	if err := row.Scan(
		&trackModel.ID,
		&trackModel.AlbumID,
		&trackModel.GenreID,
		&trackModel.Title,
		&trackModel.Duration,
		&trackModel.TrackNumber,
		&trackModel.IsExplicit,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case db.CodeUniqueViolation:
				return domain.Track{}, fmt.Errorf(
					"track already exists: %w",
					errs.ErrConflict,
				)
			case db.CodeForeignKeyViolation:
				return domain.Track{}, fmt.Errorf(
					"album or genre does not exist: %w",
					errs.ErrUnprocessableEntity,
				)
			}
		}

		return domain.Track{}, fmt.Errorf("scan row: %w", err)
	}

	return trackModel.ToDomain(), nil
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		DELETE FROM mc.track
		WHERE id = $1;
	`

	cmdTag, err := r.pool.Querier(ctx).Exec(queryCtx, sqlQuery, id)
	if err != nil {
		return fmt.Errorf("pool exec: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("track with id: %d: %w", id, errs.ErrNotFound)
	}

	return nil
}

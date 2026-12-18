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

func (r *Repository) List(
	ctx context.Context,
	filter domain.CollectionFilter,
	page domain.Pagination,
) ([]domain.Collection, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		SELECT id, user_id, title, is_public
		FROM mc.collection
		%s
		ORDER BY id ASC
		LIMIT $1
		OFFSET $2;
	`

	args := []any{page.Limit, page.Offset}

	var conds []string
	if filter.UserID != nil {
		args = append(args, filter.UserID)
		conds = append(conds, fmt.Sprintf("user_id = $%d", len(args)))
	}

	if filter.Viewer.IsAnonymous() {
		conds = append(conds, "is_public")
	} else {
		args = append(args, filter.Viewer.UserID)
		conds = append(conds, fmt.Sprintf("(is_public OR user_id = $%d)", len(args)))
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

	var collections []domain.Collection
	for rows.Next() {
		var model CollectionModel
		if err := rows.Scan(
			&model.ID,
			&model.UserID,
			&model.Title,
			&model.IsPublic,
		); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		collections = append(collections, model.ToDomain())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	return collections, nil
}

func (r *Repository) GetByID(
	ctx context.Context,
	id int,
) (domain.Collection, error) {
	return r.getByID(ctx, id, false)
}

func (r *Repository) GetByIDForUpdate(
	ctx context.Context,
	id int,
) (domain.Collection, error) {
	return r.getByID(ctx, id, true)
}

func (r *Repository) getByID(
	ctx context.Context,
	id int,
	forUpdate bool,
) (domain.Collection, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		SELECT id, user_id, title, is_public
		FROM mc.collection
		WHERE id = $1
		%s;
	`

	if forUpdate {
		sqlQuery = fmt.Sprintf(sqlQuery, "FOR UPDATE")
	} else {
		sqlQuery = fmt.Sprintf(sqlQuery, "")
	}

	row := r.pool.Querier(ctx).QueryRow(queryCtx, sqlQuery, id)

	var model CollectionModel
	if err := row.Scan(
		&model.ID,
		&model.UserID,
		&model.Title,
		&model.IsPublic,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Collection{}, fmt.Errorf("collection with id: %d: %w", id, errs.ErrNotFound)
		}
		return domain.Collection{}, fmt.Errorf("scan row: %w", err)
	}

	return model.ToDomain(), nil
}

func (r *Repository) Create(
	ctx context.Context,
	collection domain.Collection,
) (domain.Collection, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		INSERT INTO mc.collection(user_id, title, is_public)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, title, is_public;
	`

	row := r.pool.Querier(ctx).QueryRow(
		queryCtx,
		sqlQuery,
		collection.UserID,
		collection.Title,
		collection.IsPublic,
	)

	var model CollectionModel
	if err := row.Scan(
		&model.ID,
		&model.UserID,
		&model.Title,
		&model.IsPublic,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == db.CodeForeignKeyViolation {
			return domain.Collection{}, fmt.Errorf(
				"user does not exist: %w",
				errs.ErrUnprocessableEntity,
			)
		}
		return domain.Collection{}, fmt.Errorf("scan row: %w", err)
	}

	return model.ToDomain(), nil
}

func (r *Repository) Update(
	ctx context.Context,
	id int,
	collection domain.Collection,
) (domain.Collection, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		UPDATE mc.collection
		SET
			title = $1,
			is_public = $2
		WHERE id = $3
		RETURNING id, user_id, title, is_public;
	`

	row := r.pool.Querier(ctx).QueryRow(
		queryCtx,
		sqlQuery,
		collection.Title,
		collection.IsPublic,
		id,
	)

	var model CollectionModel
	if err := row.Scan(
		&model.ID,
		&model.UserID,
		&model.Title,
		&model.IsPublic,
	); err != nil {
		return domain.Collection{}, fmt.Errorf("scan row: %w", err)
	}

	return model.ToDomain(), nil
}

func (r *Repository) Delete(
	ctx context.Context,
	id int,
) error {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		DELETE FROM mc.collection
		WHERE id = $1;
	`

	cmdTag, err := r.pool.Querier(ctx).Exec(queryCtx, sqlQuery, id)
	if err != nil {
		return fmt.Errorf("pool exec: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"collection with id: %d: %w",
			id, errs.ErrNotFound,
		)
	}

	return nil
}

func (r *Repository) ListTracks(
	ctx context.Context,
	collectionID int,
	page domain.Pagination,
) ([]domain.CollectionTrack, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		SELECT t.id, t.album_id, t.genre_id, t.title, t.duration,
			   t.track_number, t.is_explicit, ct.added_at
		FROM mc.collection_track ct
		JOIN mc.track t
		ON ct.track_id = t.id
		WHERE ct.collection_id = $1
		ORDER BY ct.added_at ASC, t.id ASC
		LIMIT $2
		OFFSET $3;
	`
	rows, err := r.pool.Querier(ctx).Query(
		queryCtx,
		sqlQuery,
		collectionID,
		page.Limit,
		page.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("pool query: %w", err)
	}
	defer rows.Close()

	var tracks []domain.CollectionTrack
	for rows.Next() {
		var model CollectionTrackModel
		if err := rows.Scan(
			&model.ID,
			&model.AlbumID,
			&model.GenreID,
			&model.Title,
			&model.Duration,
			&model.TrackNumber,
			&model.IsExplicit,
			&model.AddedAt,
		); err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		tracks = append(tracks, model.ToDomain())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}

	return tracks, nil
}

func (r *Repository) AddTrack(
	ctx context.Context,
	collectionID int,
	trackID int,
) error {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		INSERT INTO mc.collection_track(collection_id, track_id)
		VALUES ($1, $2)
		ON CONFLICT (collection_id, track_id) DO NOTHING;
	`

	if _, err := r.pool.Querier(ctx).Exec(
		queryCtx,
		sqlQuery,
		collectionID,
		trackID,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == db.CodeForeignKeyViolation {
			return fmt.Errorf("track with id: %d: %w", trackID, errs.ErrNotFound)
		}
		return fmt.Errorf("pool exec: %w", err)
	}

	return nil
}

func (r *Repository) RemoveTrack(ctx context.Context,
	collectionID int,
	trackID int,
) error {
	queryCtx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	sqlQuery := `
		DELETE FROM mc.collection_track
		WHERE collection_id = $1 AND track_id = $2;
	`

	cmdTag, err := r.pool.Querier(ctx).Exec(queryCtx, sqlQuery, collectionID, trackID)
	if err != nil {
		return fmt.Errorf("pool exec: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"track with id: %d in collection with id: %d: %w",
			trackID, collectionID, errs.ErrNotFound,
		)
	}

	return nil
}

package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"

	errs "github.com/nseve/music-catalog/internal/core/errors"
)

type Track struct {
	ID          int
	AlbumID     int
	GenreID     *int
	Title       string
	Duration    int
	TrackNumber int
	IsExplicit  bool
}

func NewTrack(
	id int,
	albumID int,
	genreID *int,
	title string,
	duration int,
	trackNumber int,
	isExplicit bool,
) Track {
	title = strings.TrimSpace(title)

	return Track{
		ID:          id,
		AlbumID:     albumID,
		GenreID:     genreID,
		Title:       title,
		Duration:    duration,
		TrackNumber: trackNumber,
		IsExplicit:  isExplicit,
	}
}

func NewTrackUninitialized(
	albumID int,
	genreID *int,
	title string,
	duration int,
	trackNumber int,
	isExplicit bool,
) Track {
	return NewTrack(
		UninitializedID,
		albumID,
		genreID,
		title,
		duration,
		trackNumber,
		isExplicit,
	)
}

func (t *Track) Validate() error {
	if t.AlbumID <= 0 {
		return fmt.Errorf("invalid album_id: %d: %w", t.AlbumID, errs.ErrInvalidArgument)
	}

	if t.GenreID != nil && *t.GenreID <= 0 {
		return fmt.Errorf("invalid genre_id: %d: %w", *t.GenreID, errs.ErrInvalidArgument)
	}

	titleLen := utf8.RuneCountInString(t.Title)
	if titleLen < 1 || titleLen > 255 {
		return fmt.Errorf("invalid title length: %d: %w", titleLen, errs.ErrInvalidArgument)
	}

	if t.Duration <= 0 {
		return fmt.Errorf("invalid duration: %d: %w", t.Duration, errs.ErrInvalidArgument)
	}

	if t.TrackNumber <= 0 {
		return fmt.Errorf("invalid track_number: %d: %w", t.TrackNumber, errs.ErrInvalidArgument)
	}

	return nil
}

type TrackFilter struct {
	AlbumID *int
	GenreID *int
}

func (f *TrackFilter) Validate() error {
	if f.AlbumID != nil && *f.AlbumID <= 0 {
		return fmt.Errorf("album_id must be positive: %w", errs.ErrInvalidArgument)
	}

	if f.GenreID != nil && *f.GenreID <= 0 {
		return fmt.Errorf("genre_id must be positive: %w", errs.ErrInvalidArgument)
	}

	return nil
}

type TrackPatch struct {
	AlbumID     *int
	GenreID     Nullable[int]
	Title       *string
	Duration    *int
	TrackNumber *int
	IsExplicit  *bool
}

func NewTrackPatch(
	albumID *int,
	genreID Nullable[int],
	title *string,
	duration *int,
	trackNumber *int,
	isExplicit *bool,
) TrackPatch {
	return TrackPatch{
		AlbumID:     albumID,
		GenreID:     genreID,
		Title:       title,
		Duration:    duration,
		TrackNumber: trackNumber,
		IsExplicit:  isExplicit,
	}
}

func (t *Track) ApplyPatch(patch TrackPatch) error {
	tmp := *t

	if patch.AlbumID != nil {
		tmp.AlbumID = *patch.AlbumID
	}

	if patch.GenreID.Set {
		tmp.GenreID = patch.GenreID.Value
	}

	if patch.Title != nil {
		tmp.Title = *patch.Title
	}

	if patch.Duration != nil {
		tmp.Duration = *patch.Duration
	}

	if patch.TrackNumber != nil {
		tmp.TrackNumber = *patch.TrackNumber
	}

	if patch.IsExplicit != nil {
		tmp.IsExplicit = *patch.IsExplicit
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched track: %w", err)
	}

	*t = tmp

	return nil
}

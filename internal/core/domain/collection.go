package domain

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	errs "github.com/nseve/music-catalog/internal/core/errors"
)

type Collection struct {
	ID       int
	UserID   int
	Title    string
	IsPublic bool
}

func NewCollection(id int, userID int, title string, isPublic bool) Collection {
	title = strings.TrimSpace(title)
	return Collection{
		ID:       id,
		UserID:   userID,
		Title:    title,
		IsPublic: isPublic,
	}
}

func NewCollectionUninitialized(userID int, title string, isPublic bool) Collection {
	return NewCollection(UninitializedID, userID, title, isPublic)
}

func (c *Collection) Validate() error {
	if c.UserID <= 0 {
		return fmt.Errorf("invalid user_id: %d: %w", c.UserID, errs.ErrInvalidArgument)
	}

	titleLen := utf8.RuneCountInString(strings.TrimSpace(c.Title))
	if titleLen < 1 || titleLen > 255 {
		return fmt.Errorf("invalid title length: %d: %w", titleLen, errs.ErrInvalidArgument)
	}

	return nil
}

func (c Collection) CanBeViewedBy(v Viewer) bool {
	return c.IsPublic || (!v.IsAnonymous() && c.UserID == v.UserID)
}

func (c Collection) CanBeEditedBy(v Viewer) bool {
	return c.UserID == v.UserID
}

type CollectionFilter struct {
	UserID *int
	Viewer Viewer
}

func (f *CollectionFilter) Validate() error {
	if f.UserID != nil && *f.UserID <= 0 {
		return fmt.Errorf("user_id must be positive: %w", errs.ErrInvalidArgument)
	}

	return nil
}

type CollectionPatch struct {
	Title    Nullable[string]
	IsPublic Nullable[bool]
}

func NewCollectionPatch(title Nullable[string], isPublic Nullable[bool]) CollectionPatch {
	return CollectionPatch{
		Title:    title,
		IsPublic: isPublic,
	}
}

func (p *CollectionPatch) Validate() error {
	if p.Title.Set && p.Title.Value == nil {
		return fmt.Errorf("title cannot be patched to NULL: %w", errs.ErrInvalidArgument)
	}

	if p.IsPublic.Set && p.IsPublic.Value == nil {
		return fmt.Errorf("is_public cannot be patched to NULL: %w", errs.ErrInvalidArgument)
	}

	return nil
}

func (c *Collection) ApplyPatch(patch CollectionPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate patch: %w", err)
	}

	tmp := *c

	if patch.Title.Set {
		tmp.Title = *patch.Title.Value
	}

	if patch.IsPublic.Set {
		tmp.IsPublic = *patch.IsPublic.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched collection: %w", err)
	}

	*c = tmp

	return nil
}

type CollectionTrack struct {
	Track   Track
	AddedAt time.Time
}

func NewCollectionTrack(track Track, addedAt time.Time) CollectionTrack {
	return CollectionTrack{
		Track:   track,
		AddedAt: addedAt,
	}
}

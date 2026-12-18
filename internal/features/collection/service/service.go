package service

import (
	"context"
	"fmt"

	"github.com/nseve/music-catalog/internal/core/domain"
	errs "github.com/nseve/music-catalog/internal/core/errors"
)

type CollectionRepository interface {
	List(ctx context.Context, filter domain.CollectionFilter, page domain.Pagination) ([]domain.Collection, error)
	GetByID(ctx context.Context, id int) (domain.Collection, error)
	GetByIDForUpdate(ctx context.Context, id int) (domain.Collection, error)
	Create(ctx context.Context, collection domain.Collection) (domain.Collection, error)
	Update(ctx context.Context, id int, collection domain.Collection) (domain.Collection, error)
	Delete(ctx context.Context, id int) error
	ListTracks(ctx context.Context, collectionID int, page domain.Pagination) ([]domain.CollectionTrack, error)
	AddTrack(ctx context.Context, collectionID int, trackID int) error
	RemoveTrack(ctx context.Context, collectionID int, trackID int) error
}

type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	collectionRepository CollectionRepository
	txManager            TxManager
}

func New(collectionRepository CollectionRepository, txManager TxManager) *Service {
	return &Service{
		collectionRepository: collectionRepository,
		txManager:            txManager,
	}
}

func (s *Service) List(
	ctx context.Context,
	filter domain.CollectionFilter,
	page domain.Pagination,
) ([]domain.Collection, error) {
	if err := filter.Validate(); err != nil {
		return nil, fmt.Errorf("validate collection filter: %w", err)
	}

	if err := page.Validate(); err != nil {
		return nil, fmt.Errorf("validate pagination: %w", err)
	}

	collections, err := s.collectionRepository.List(ctx, filter, page)
	if err != nil {
		return nil, fmt.Errorf("list collections: %w", err)
	}

	return collections, nil
}

func (s *Service) GetByID(
	ctx context.Context,
	id int,
	viewer domain.Viewer,
) (domain.Collection, error) {
	collection, err := s.collectionRepository.GetByID(ctx, id)
	if err != nil {
		return domain.Collection{}, fmt.Errorf("get collection by id: %w", err)
	}

	if err := s.authorizeView(collection, viewer); err != nil {
		return domain.Collection{}, fmt.Errorf("get collection by id: %w", err)
	}

	return collection, nil
}

func (s *Service) Create(
	ctx context.Context,
	collection domain.Collection,
) (domain.Collection, error) {
	if err := collection.Validate(); err != nil {
		return domain.Collection{}, fmt.Errorf("validate collection: %w", err)
	}

	created, err := s.collectionRepository.Create(ctx, collection)
	if err != nil {
		return domain.Collection{}, fmt.Errorf("create collection: %w", err)
	}

	return created, nil
}

func (s *Service) Update(
	ctx context.Context,
	id int,
	patch domain.CollectionPatch,
	actor domain.Viewer,
) (domain.Collection, error) {
	var updated domain.Collection
	err := s.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		collection, err := s.collectionRepository.GetByIDForUpdate(ctx, id)
		if err != nil {
			return fmt.Errorf("get collection by id: %w", err)
		}

		if err := s.authorizeEdit(collection, actor); err != nil {
			return fmt.Errorf("get collection by id: %w", err)
		}

		if err := collection.ApplyPatch(patch); err != nil {
			return fmt.Errorf("apply collection patch: %w", err)
		}

		updated, err = s.collectionRepository.Update(ctx, id, collection)
		if err != nil {
			return fmt.Errorf("update collection: %w", err)
		}

		return nil
	})
	if err != nil {
		return domain.Collection{}, err
	}

	return updated, nil
}

func (s *Service) Delete(
	ctx context.Context,
	id int,
	actor domain.Viewer,
) error {
	collection, err := s.collectionRepository.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get collection by id: %w", err)
	}

	if err := s.authorizeEdit(collection, actor); err != nil {
		return fmt.Errorf("get collection by id: %w", err)
	}

	if err := s.collectionRepository.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete collection: %w", err)
	}

	return nil
}

func (s *Service) ListTracks(
	ctx context.Context,
	collectionID int,
	viewer domain.Viewer,
	page domain.Pagination,
) ([]domain.CollectionTrack, error) {
	if err := page.Validate(); err != nil {
		return nil, fmt.Errorf("validate pagination: %w", err)
	}

	collection, err := s.collectionRepository.GetByID(ctx, collectionID)
	if err != nil {
		return nil, fmt.Errorf("get collection by id: %w", err)
	}

	if err := s.authorizeView(collection, viewer); err != nil {
		return nil, fmt.Errorf("get collection by id: %w", err)
	}

	tracks, err := s.collectionRepository.ListTracks(ctx, collectionID, page)
	if err != nil {
		return nil, fmt.Errorf("list collection tracks: %w", err)
	}

	return tracks, nil
}

func (s *Service) AddTrack(
	ctx context.Context,
	collectionID int,
	trackID int,
	actor domain.Viewer,
) error {
	collection, err := s.collectionRepository.GetByID(ctx, collectionID)
	if err != nil {
		return fmt.Errorf("get collection by id: %w", err)
	}

	if err := s.authorizeEdit(collection, actor); err != nil {
		return fmt.Errorf("get collection by id: %w", err)
	}

	if err := s.collectionRepository.AddTrack(ctx, collectionID, trackID); err != nil {
		return fmt.Errorf("add track to collection: %w", err)
	}

	return nil
}

func (s *Service) RemoveTrack(ctx context.Context,
	collectionID int,
	trackID int,
	actor domain.Viewer,
) error {
	collection, err := s.collectionRepository.GetByID(ctx, collectionID)
	if err != nil {
		return fmt.Errorf("get collection by id: %w", err)
	}

	if err := s.authorizeEdit(collection, actor); err != nil {
		return fmt.Errorf("get collection by id: %w", err)
	}

	if err := s.collectionRepository.RemoveTrack(ctx, collectionID, trackID); err != nil {
		return fmt.Errorf("remove track from collection: %w", err)
	}

	return nil
}

func (s *Service) authorizeView(c domain.Collection, viewer domain.Viewer) error {
	if !c.CanBeViewedBy(viewer) {
		return fmt.Errorf("collection with id: %d: %w", c.ID, errs.ErrNotFound)
	}

	return nil
}

func (s *Service) authorizeEdit(c domain.Collection, actor domain.Viewer) error {
	if !c.CanBeViewedBy(actor) {
		return fmt.Errorf("collection with id: %d: %w", c.ID, errs.ErrNotFound)
	}

	if !c.CanBeEditedBy(actor) {
		return fmt.Errorf("collection with id: %d: %w", c.ID, errs.ErrForbidden)
	}

	return nil
}

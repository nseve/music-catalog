package service

import (
	"context"
	"fmt"

	"github.com/nseve/music-catalog/internal/core/domain"
)

type TrackRepository interface {
	List(ctx context.Context, filter domain.TrackFilter, page domain.Pagination) ([]domain.Track, error)
	GetByID(ctx context.Context, id int) (domain.Track, error)
	GetByIDForUpdate(ctx context.Context, id int) (domain.Track, error)
	Create(ctx context.Context, track domain.Track) (domain.Track, error)
	Update(ctx context.Context, id int, track domain.Track) (domain.Track, error)
	Delete(ctx context.Context, id int) error
}

type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service struct {
	trackRepository TrackRepository
	txManager       TxManager
}

func New(trackRepository TrackRepository, txManager TxManager) *Service {
	return &Service{
		trackRepository: trackRepository,
		txManager:       txManager,
	}
}

func (s *Service) List(ctx context.Context, filter domain.TrackFilter, page domain.Pagination) ([]domain.Track, error) {
	if err := filter.Validate(); err != nil {
		return nil, fmt.Errorf("validate filter: %w", err)
	}

	if err := page.Validate(); err != nil {
		return nil, fmt.Errorf("validate pagination: %w", err)
	}

	tracks, err := s.trackRepository.List(ctx, filter, page)
	if err != nil {
		return nil, fmt.Errorf("list tracks: %w", err)
	}

	return tracks, nil
}

func (s *Service) GetByID(ctx context.Context, id int) (domain.Track, error) {
	track, err := s.trackRepository.GetByID(ctx, id)
	if err != nil {
		return domain.Track{}, fmt.Errorf("get track by id: %w", err)
	}

	return track, nil
}

func (s *Service) Create(ctx context.Context, track domain.Track) (domain.Track, error) {
	if err := track.Validate(); err != nil {
		return domain.Track{}, fmt.Errorf("validate track: %w", err)
	}

	created, err := s.trackRepository.Create(ctx, track)
	if err != nil {
		return domain.Track{}, fmt.Errorf("create track: %w", err)
	}

	return created, nil
}

func (s *Service) Update(ctx context.Context, id int, patch domain.TrackPatch) (domain.Track, error) {
	var updated domain.Track
	err := s.txManager.WithinTransaction(ctx, func(ctx context.Context) error {
		track, err := s.trackRepository.GetByIDForUpdate(ctx, id)
		if err != nil {
			return fmt.Errorf("get track by id: %w", err)
		}

		if err := track.ApplyPatch(patch); err != nil {
			return fmt.Errorf("apply track patch: %w", err)
		}

		updated, err = s.trackRepository.Update(ctx, id, track)
		if err != nil {
			return fmt.Errorf("update album: %w", err)
		}

		return nil
	})
	if err != nil {
		return domain.Track{}, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int) error {
	if err := s.trackRepository.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete track: %w", err)
	}

	return nil
}

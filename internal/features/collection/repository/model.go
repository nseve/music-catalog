package repository

import (
	"time"

	"github.com/nseve/music-catalog/internal/core/domain"
)

type CollectionModel struct {
	ID       int
	UserID   int
	Title    string
	IsPublic bool
}

func (m *CollectionModel) ToDomain() domain.Collection {
	return domain.NewCollection(m.ID, m.UserID, m.Title, m.IsPublic)
}

type TrackModel struct {
	ID          int
	AlbumID     int
	GenreID     *int
	Title       string
	Duration    int
	TrackNumber int
	IsExplicit  bool
}

func (m *TrackModel) ToDomain() domain.Track {
	return domain.NewTrack(
		m.ID,
		m.AlbumID,
		m.GenreID,
		m.Title,
		m.Duration,
		m.TrackNumber,
		m.IsExplicit,
	)
}

type CollectionTrackModel struct {
	TrackModel
	AddedAt time.Time
}

func (m *CollectionTrackModel) ToDomain() domain.CollectionTrack {
	return domain.NewCollectionTrack(
		m.TrackModel.ToDomain(),
		m.AddedAt.UTC(),
	)
}

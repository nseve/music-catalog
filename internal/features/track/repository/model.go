package repository

import "github.com/nseve/music-catalog/internal/core/domain"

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

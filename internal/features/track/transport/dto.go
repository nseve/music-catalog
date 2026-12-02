package transport

import (
	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/types"
)

type CreateTrackRequest struct {
	AlbumID     int    `json:"album_id"`
	GenreID     *int   `json:"genre_id"`
	Title       string `json:"title"`
	Duration    int    `json:"duration"`
	TrackNumber int    `json:"track_number"`
	IsExplicit  bool   `json:"is_explicit"`
}

func (r *CreateTrackRequest) ToDomain() domain.Track {
	return domain.NewTrackUninitialized(
		r.AlbumID,
		r.GenreID,
		r.Title,
		r.Duration,
		r.TrackNumber,
		r.IsExplicit,
	)
}

type PatchTrackRequest struct {
	AlbumID     *int                `json:"album_id"`
	GenreID     types.Nullable[int] `json:"genre_id"`
	Title       *string             `json:"title"`
	Duration    *int                `json:"duration"`
	TrackNumber *int                `json:"track_number"`
	IsExplicit  *bool               `json:"is_explicit"`
}

func (p *PatchTrackRequest) ToDomain() domain.TrackPatch {
	return domain.NewTrackPatch(
		p.AlbumID,
		p.GenreID.ToDomain(),
		p.Title,
		p.Duration,
		p.TrackNumber,
		p.IsExplicit,
	)
}

type TrackResponse struct {
	ID          int    `json:"id"`
	AlbumID     int    `json:"album_id"`
	GenreID     *int   `json:"genre_id"`
	Title       string `json:"title"`
	Duration    int    `json:"duration"`
	TrackNumber int    `json:"track_number"`
	IsExplicit  bool   `json:"is_explicit"`
}

func ResponseFromDomain(track domain.Track) TrackResponse {
	return TrackResponse{
		ID:          track.ID,
		AlbumID:     track.AlbumID,
		GenreID:     track.GenreID,
		Title:       track.Title,
		Duration:    track.Duration,
		TrackNumber: track.TrackNumber,
		IsExplicit:  track.IsExplicit,
	}
}

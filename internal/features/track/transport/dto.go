package transport

import (
	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/types"
)

type CreateTrackRequest struct {
	AlbumID     int    `json:"album_id"     example:"2"`
	GenreID     *int   `json:"genre_id"     example:"1"`
	Title       string `json:"title"        example:"It Was A Good Day"`
	Duration    int    `json:"duration"     example:"260"`
	TrackNumber int    `json:"track_number" example:"7"`
	IsExplicit  bool   `json:"is_explicit"  example:"true"`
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
	AlbumID     *int                `json:"album_id"     example:"3"`
	GenreID     types.Nullable[int] `json:"genre_id"     swaggertype:"integer" example:"1"`
	Title       *string             `json:"title"        example:"Still D.R.E."`
	Duration    *int                `json:"duration"     example:"270"`
	TrackNumber *int                `json:"track_number" example:"4"`
	IsExplicit  *bool               `json:"is_explicit"  example:"true"`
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
	ID          int    `json:"id"           example:"1"`
	AlbumID     int    `json:"album_id"     example:"2"`
	GenreID     *int   `json:"genre_id"     example:"1"`
	Title       string `json:"title"        example:"It Was A Good Day"`
	Duration    int    `json:"duration"     example:"260"`
	TrackNumber int    `json:"track_number" example:"7"`
	IsExplicit  bool   `json:"is_explicit"  example:"true"`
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

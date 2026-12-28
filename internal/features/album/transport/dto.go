package transport

import (
	"fmt"
	"time"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/types"
)

type CreateAlbumRequest struct {
	ArtistID    int        `json:"artist_id"    example:"1"`
	Title       string     `json:"title"        example:"The Marshall Mathers LP"`
	Type        string     `json:"type"         example:"album"`
	ReleaseDate types.Date `json:"release_date" swaggertype:"string" format:"date" example:"2000-05-23"`
}

func (r *CreateAlbumRequest) ToDomain() domain.Album {
	return domain.NewAlbumUninitialized(
		r.ArtistID,
		r.Title,
		domain.AlbumType(r.Type),
		r.ReleaseDate.Time,
	)
}

type PatchAlbumRequest struct {
	ArtistID    types.Nullable[int]        `json:"artist_id"    swaggertype:"integer"    example:"1"`
	Title       types.Nullable[string]     `json:"title"        swaggertype:"string" example:"Lose Yourself"`
	Type        types.Nullable[string]     `json:"type"         swaggertype:"string" example:"single"`
	ReleaseDate types.Nullable[types.Date] `json:"release_date" swaggertype:"string" format:"date" example:"2002-10-28"`
}

func (p *PatchAlbumRequest) ToDomain() domain.AlbumPatch {
	albumType := types.MapNullable(
		p.Type.ToDomain(),
		func(s string) domain.AlbumType {
			return domain.AlbumType(s)
		},
	)

	releaseDate := types.MapNullable(
		p.ReleaseDate.ToDomain(),
		func(d types.Date) time.Time {
			return d.Time
		},
	)

	return domain.NewAlbumPatch(
		p.ArtistID.ToDomain(),
		p.Title.ToDomain(),
		albumType,
		releaseDate,
	)
}

type AlbumResponse struct {
	ID          int        `json:"id"           example:"1"`
	ArtistID    int        `json:"artist_id"    example:"1"`
	Title       string     `json:"title"        example:"The Marshall Mathers LP"`
	Type        string     `json:"type"         example:"album"`
	ReleaseDate types.Date `json:"release_date" swaggertype:"string" format:"date" example:"2000-05-23"`
	CoverURL    *string    `json:"cover_url"    example:"null"`
}

func ResponseFromDomain(album domain.Album) AlbumResponse {
	var coverURL *string
	if album.CoverKey != nil {
		u := fmt.Sprintf("/api/v1/albums/%d/cover", album.ID)
		coverURL = &u
	}

	return AlbumResponse{
		ID:          album.ID,
		ArtistID:    album.ArtistID,
		Title:       album.Title,
		Type:        string(album.Type),
		ReleaseDate: types.Date{Time: album.ReleaseDate},
		CoverURL:    coverURL,
	}
}

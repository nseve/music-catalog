package transport

import (
	"time"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/types"
)

type CollectionResponse struct {
	ID       int    `json:"id"        example:"1"`
	UserID   int    `json:"user_id"   example:"2"`
	Title    string `json:"title"     example:"My Collection"`
	IsPublic bool   `json:"is_public" example:"true"`
}

func CollectionResponseFromDomain(collection domain.Collection) CollectionResponse {
	return CollectionResponse{
		ID:       collection.ID,
		UserID:   collection.UserID,
		Title:    collection.Title,
		IsPublic: collection.IsPublic,
	}
}

type CreateCollectionRequest struct {
	Title    string `json:"title"     example:"My Collection"`
	IsPublic bool   `json:"is_public" example:"true"`
}

func (r *CreateCollectionRequest) ToDomain(userID int) domain.Collection {
	return domain.NewCollectionUninitialized(
		userID,
		r.Title,
		r.IsPublic,
	)
}

type PatchCollectionRequest struct {
	Title    types.Nullable[string] `json:"title"     swaggertype:"string"  example:"Updated Collection"`
	IsPublic types.Nullable[bool]   `json:"is_public" swaggertype:"boolean" example:"false"`
}

func (p *PatchCollectionRequest) ToDomain() domain.CollectionPatch {
	return domain.NewCollectionPatch(
		p.Title.ToDomain(),
		p.IsPublic.ToDomain(),
	)
}

type CollectionTrackResponse struct {
	ID          int       `json:"id"           example:"1"`
	AlbumID     int       `json:"album_id"     example:"2"`
	GenreID     *int      `json:"genre_id"     example:"3"`
	Title       string    `json:"title"        example:"Song 2"`
	Duration    int       `json:"duration"     example:"122"`
	TrackNumber int       `json:"track_number" example:"1"`
	IsExplicit  bool      `json:"is_explicit"  example:"false"`
	AddedAt     time.Time `json:"added_at"     example:"2026-12-18T13:46:58.282681Z"`
}

func CollectionTrackResponseFromDomain(ct domain.CollectionTrack) CollectionTrackResponse {
	return CollectionTrackResponse{
		ID:          ct.Track.ID,
		AlbumID:     ct.Track.AlbumID,
		GenreID:     ct.Track.GenreID,
		Title:       ct.Track.Title,
		Duration:    ct.Track.Duration,
		TrackNumber: ct.Track.TrackNumber,
		IsExplicit:  ct.Track.IsExplicit,
		AddedAt:     ct.AddedAt,
	}
}

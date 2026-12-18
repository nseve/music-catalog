package transport

import (
	"time"

	"github.com/nseve/music-catalog/internal/core/domain"
	"github.com/nseve/music-catalog/internal/core/transport/types"
)

type CollectionResponse struct {
	ID       int    `json:"id"`
	UserID   int    `json:"user_id"`
	Title    string `json:"title"`
	IsPublic bool   `json:"is_public"`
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
	Title    string `json:"title"`
	IsPublic bool   `json:"is_public"`
}

func (r *CreateCollectionRequest) ToDomain(userID int) domain.Collection {
	return domain.NewCollectionUninitialized(
		userID,
		r.Title,
		r.IsPublic,
	)
}

type PatchCollectionRequest struct {
	Title    types.Nullable[string] `json:"title"`
	IsPublic types.Nullable[bool]   `json:"is_public"`
}

func (p *PatchCollectionRequest) ToDomain() domain.CollectionPatch {
	return domain.NewCollectionPatch(
		p.Title.ToDomain(),
		p.IsPublic.ToDomain(),
	)
}

type TrackResponse struct {
	ID          int       `json:"id"`
	AlbumID     int       `json:"album_id"`
	GenreID     *int      `json:"genre_id"`
	Title       string    `json:"title"`
	Duration    int       `json:"duration"`
	TrackNumber int       `json:"track_number"`
	IsExplicit  bool      `json:"is_explicit"`
	AddedAt     time.Time `json:"added_at"`
}

func CollectionTrackResponseFromDomain(ct domain.CollectionTrack) TrackResponse {
	return TrackResponse{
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

package models

import "time"

type GalleryProvider string

const (
	ProviderGooglePhotos GalleryProvider = "google_photos"
	ProviderImmich       GalleryProvider = "immich"
	ProviderCustom       GalleryProvider = "custom"
)

type Gallery struct {
	ID              int             `json:"id"`
	Name            string          `json:"name"`
	ThumbnailURL    string          `json:"thumbnail_url"`
	ExternalURL     string          `json:"external_url"`
	Provider        GalleryProvider `json:"provider"`
	Tags            string          `json:"tags"`
	SourceCreatedAt time.Time       `json:"source_created_at"`
	CreatedAt       time.Time       `json:"created_at"`
}

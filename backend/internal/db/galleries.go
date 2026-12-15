package db

import (
	"database/sql"
	"time"

	"github.com/biff999/grillomillo/backend/internal/models"
)

func ListGalleries(db *sql.DB) ([]models.Gallery, error) {
	rows, err := db.Query(
		`SELECT id, name, thumbnail_url, external_url, provider, tags, source_created_at, created_at
		 FROM galleries ORDER BY source_created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var galleries []models.Gallery
	for rows.Next() {
		var g models.Gallery
		if err := rows.Scan(&g.ID, &g.Name, &g.ThumbnailURL, &g.ExternalURL, &g.Provider, &g.Tags, &g.SourceCreatedAt, &g.CreatedAt); err != nil {
			return nil, err
		}
		galleries = append(galleries, g)
	}
	return galleries, rows.Err()
}

func CreateGallery(db *sql.DB, name, thumbnailURL, externalURL string, provider models.GalleryProvider, tags string, sourceCreatedAt time.Time) (*models.Gallery, error) {
	g := &models.Gallery{}
	err := db.QueryRow(
		`INSERT INTO galleries (name, thumbnail_url, external_url, provider, tags, source_created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, name, thumbnail_url, external_url, provider, tags, source_created_at, created_at`,
		name, thumbnailURL, externalURL, provider, tags, sourceCreatedAt,
	).Scan(&g.ID, &g.Name, &g.ThumbnailURL, &g.ExternalURL, &g.Provider, &g.Tags, &g.SourceCreatedAt, &g.CreatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func UpdateGalleryTags(db *sql.DB, id int, tags string) (*models.Gallery, error) {
	g := &models.Gallery{}
	err := db.QueryRow(
		`UPDATE galleries SET tags = $1 WHERE id = $2
		 RETURNING id, name, thumbnail_url, external_url, provider, tags, source_created_at, created_at`,
		tags, id,
	).Scan(&g.ID, &g.Name, &g.ThumbnailURL, &g.ExternalURL, &g.Provider, &g.Tags, &g.SourceCreatedAt, &g.CreatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func DeleteGallery(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM galleries WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

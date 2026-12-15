package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"

	"github.com/biff999/grillomillo/backend/internal/models"
)

func CreateInvite(db *sql.DB, email string) (*models.Invite, error) {
	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(48 * time.Hour)

	inv := &models.Invite{}
	err = db.QueryRow(
		`INSERT INTO invites (email, token, expires_at)
		 VALUES ($1, $2, $3)
		 RETURNING id, email, token, expires_at, created_at`,
		email, token, expiresAt,
	).Scan(&inv.ID, &inv.Email, &inv.Token, &inv.ExpiresAt, &inv.CreatedAt)
	if err != nil {
		return nil, err
	}
	return inv, nil
}

func GetInviteByToken(db *sql.DB, token string) (*models.Invite, error) {
	inv := &models.Invite{}
	err := db.QueryRow(
		`SELECT id, email, token, expires_at, used_at, created_at
		 FROM invites WHERE token = $1`,
		token,
	).Scan(&inv.ID, &inv.Email, &inv.Token, &inv.ExpiresAt, &inv.UsedAt, &inv.CreatedAt)
	if err != nil {
		return nil, err
	}
	return inv, nil
}

func MarkInviteUsed(db *sql.DB, id int) error {
	_, err := db.Exec("UPDATE invites SET used_at = NOW() WHERE id = $1", id)
	return err
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

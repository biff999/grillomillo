package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"

	"github.com/biff999/grillomillo/backend/internal/models"
)

func CreateInvite(db *sql.DB, email, role string) (*models.Invite, error) {
	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(48 * time.Hour)

	inv := &models.Invite{}
	err = db.QueryRow(
		`INSERT INTO invites (email, token, role, expires_at)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, email, token, role, expires_at, created_at`,
		email, token, role, expiresAt,
	).Scan(&inv.ID, &inv.Email, &inv.Token, &inv.Role, &inv.ExpiresAt, &inv.CreatedAt)
	if err != nil {
		return nil, err
	}
	return inv, nil
}

func GetInviteByToken(db *sql.DB, token string) (*models.Invite, error) {
	inv := &models.Invite{}
	err := db.QueryRow(
		`SELECT id, email, token, role, expires_at, used_at, created_at
		 FROM invites WHERE token = $1`,
		token,
	).Scan(&inv.ID, &inv.Email, &inv.Token, &inv.Role, &inv.ExpiresAt, &inv.UsedAt, &inv.CreatedAt)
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

// ListOpenInvites returns the most recent unused invite per email address,
// skipping addresses that already belong to a registered user.
func ListOpenInvites(db *sql.DB) ([]models.Invite, error) {
	rows, err := db.Query(
		`SELECT * FROM (
			SELECT DISTINCT ON (LOWER(i.email)) i.id, i.email, i.role, i.expires_at, i.created_at
			FROM invites i
			WHERE i.used_at IS NULL
			  AND NOT EXISTS (SELECT 1 FROM users u WHERE LOWER(u.email) = LOWER(i.email))
			ORDER BY LOWER(i.email), i.created_at DESC
		) latest
		ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	invites := []models.Invite{}
	for rows.Next() {
		var inv models.Invite
		if err := rows.Scan(&inv.ID, &inv.Email, &inv.Role, &inv.ExpiresAt, &inv.CreatedAt); err != nil {
			return nil, err
		}
		invites = append(invites, inv)
	}
	return invites, rows.Err()
}

// RevokeInvite deletes all unused invites for the email address of the given
// invite, so an older invite does not resurface. Returns sql.ErrNoRows if the
// invite does not exist or was already used.
func RevokeInvite(db *sql.DB, id int) error {
	res, err := db.Exec(
		`DELETE FROM invites
		 WHERE used_at IS NULL
		   AND LOWER(email) = (SELECT LOWER(email) FROM invites WHERE id = $1 AND used_at IS NULL)`,
		id,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

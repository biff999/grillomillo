package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"
)

type PasswordReset struct {
	ID        int
	Email     string
	Token     string
	ExpiresAt time.Time
	UsedAt    *time.Time
}

func CreatePasswordReset(db *sql.DB, email string) (*PasswordReset, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	token := hex.EncodeToString(b)
	expiresAt := time.Now().Add(1 * time.Hour)

	pr := &PasswordReset{}
	err := db.QueryRow(
		`INSERT INTO password_resets (email, token, expires_at)
		 VALUES ($1, $2, $3)
		 RETURNING id, email, token, expires_at`,
		email, token, expiresAt,
	).Scan(&pr.ID, &pr.Email, &pr.Token, &pr.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return pr, nil
}

func GetPasswordResetByToken(db *sql.DB, token string) (*PasswordReset, error) {
	pr := &PasswordReset{}
	err := db.QueryRow(
		`SELECT id, email, token, expires_at, used_at
		 FROM password_resets WHERE token = $1`,
		token,
	).Scan(&pr.ID, &pr.Email, &pr.Token, &pr.ExpiresAt, &pr.UsedAt)
	if err != nil {
		return nil, err
	}
	return pr, nil
}

func MarkPasswordResetUsed(db *sql.DB, id int) error {
	_, err := db.Exec("UPDATE password_resets SET used_at = NOW() WHERE id = $1", id)
	return err
}

func UpdateUserPassword(db *sql.DB, email, passwordHash string) error {
	_, err := db.Exec("UPDATE users SET password = $1 WHERE email = $2", passwordHash, email)
	return err
}

package db

import (
	"database/sql"

	"github.com/biff999/grillomillo/backend/internal/models"
)

// userColumns is the public column list of a user, matching scanUser.
const userColumns = "id, email, name, role, to_char(birthday, 'YYYY-MM-DD') AS birthday, avatar, created_at"

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (*models.User, error) {
	u := &models.User{}
	if err := row.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Birthday, &u.Avatar, &u.CreatedAt); err != nil {
		return nil, err
	}
	return u, nil
}

func GetUserByEmail(db *sql.DB, email string) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRow(
		"SELECT password, "+userColumns+" FROM users WHERE email = $1",
		email,
	).Scan(&u.Password, &u.ID, &u.Email, &u.Name, &u.Role, &u.Birthday, &u.Avatar, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func GetUserByID(db *sql.DB, id int) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRow(
		"SELECT password, "+userColumns+" FROM users WHERE id = $1",
		id,
	).Scan(&u.Password, &u.ID, &u.Email, &u.Name, &u.Role, &u.Birthday, &u.Avatar, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func ListUsers(db *sql.DB) ([]models.User, error) {
	rows, err := db.Query("SELECT " + userColumns + " FROM users ORDER BY created_at")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

func UpdateUserName(db *sql.DB, id int, name string) (*models.User, error) {
	return scanUser(db.QueryRow(
		"UPDATE users SET name = $1 WHERE id = $2 RETURNING "+userColumns,
		name, id,
	))
}

func UpdateUserProfile(db *sql.DB, id int, name string, birthday *string) (*models.User, error) {
	return scanUser(db.QueryRow(
		"UPDATE users SET name = $1, birthday = $2 WHERE id = $3 RETURNING "+userColumns,
		name, birthday, id,
	))
}

func UpdateUserRole(db *sql.DB, id int, role models.Role) (*models.User, error) {
	return scanUser(db.QueryRow(
		"UPDATE users SET role = $1 WHERE id = $2 RETURNING "+userColumns,
		role, id,
	))
}

// SetUserAvatar stores a new avatar file name (nil removes it) and returns the
// updated user together with the previous file name, so the caller can delete
// the old file.
func SetUserAvatar(db *sql.DB, id int, avatar *string) (user *models.User, previous *string, err error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	if err := tx.QueryRow("SELECT avatar FROM users WHERE id = $1 FOR UPDATE", id).Scan(&previous); err != nil {
		return nil, nil, err
	}
	user, err = scanUser(tx.QueryRow(
		"UPDATE users SET avatar = $1 WHERE id = $2 RETURNING "+userColumns,
		avatar, id,
	))
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return user, previous, nil
}

func CreateUser(db *sql.DB, email, passwordHash, name string, role models.Role) (*models.User, error) {
	return scanUser(db.QueryRow(
		"INSERT INTO users (email, password, name, role) VALUES ($1, $2, $3, $4) RETURNING "+userColumns,
		email, passwordHash, name, role,
	))
}

// DeleteUser removes a user. Events and tastings they created are handed over
// to newOwnerID so the shared history stays intact; their RSVPs, votes and
// tasting participations are removed. Returns the user's avatar file name so
// the caller can delete the file, or sql.ErrNoRows if the user does not exist.
func DeleteUser(db *sql.DB, id, newOwnerID int) (avatar *string, err error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var email string
	if err := tx.QueryRow("SELECT email, avatar FROM users WHERE id = $1 FOR UPDATE", id).Scan(&email, &avatar); err != nil {
		return nil, err
	}

	stmts := []struct {
		query string
		args  []any
	}{
		{"UPDATE events SET created_by = $1 WHERE created_by = $2", []any{newOwnerID, id}},
		{"UPDATE tastings SET created_by = $1 WHERE created_by = $2", []any{newOwnerID, id}},
		{"UPDATE rules SET updated_by = NULL WHERE updated_by = $1", []any{id}},
		{"DELETE FROM event_responses WHERE user_id = $1", []any{id}},
		{"DELETE FROM tasting_votes WHERE user_id = $1", []any{id}},
		{"DELETE FROM tasting_participants WHERE user_id = $1", []any{id}},
		{"DELETE FROM password_resets WHERE email = $1", []any{email}},
		// notification_preferences and birthday events cascade
		{"DELETE FROM users WHERE id = $1", []any{id}},
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s.query, s.args...); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return avatar, nil
}

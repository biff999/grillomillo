package db

import (
	"database/sql"

	"github.com/biff999/grillomillo/backend/internal/models"
)

func GetUserByEmail(db *sql.DB, email string) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRow(
		"SELECT id, email, password, name, role, to_char(birthday, 'YYYY-MM-DD') AS birthday, created_at FROM users WHERE email = $1",
		email,
	).Scan(&u.ID, &u.Email, &u.Password, &u.Name, &u.Role, &u.Birthday, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func GetUserByID(db *sql.DB, id int) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRow(
		"SELECT id, email, password, name, role, to_char(birthday, 'YYYY-MM-DD') AS birthday, created_at FROM users WHERE id = $1",
		id,
	).Scan(&u.ID, &u.Email, &u.Password, &u.Name, &u.Role, &u.Birthday, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func ListUsers(db *sql.DB) ([]models.User, error) {
	rows, err := db.Query("SELECT id, email, name, role, to_char(birthday, 'YYYY-MM-DD') AS birthday, created_at FROM users ORDER BY created_at")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Birthday, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func UpdateUserName(db *sql.DB, id int, name string) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRow(
		"UPDATE users SET name = $1 WHERE id = $2 RETURNING id, email, name, role, to_char(birthday, 'YYYY-MM-DD') AS birthday, created_at",
		name, id,
	).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Birthday, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func UpdateUserProfile(db *sql.DB, id int, name string, birthday *string) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRow(
		"UPDATE users SET name = $1, birthday = $2 WHERE id = $3 RETURNING id, email, name, role, to_char(birthday, 'YYYY-MM-DD') AS birthday, created_at",
		name, birthday, id,
	).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Birthday, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func UpdateUserRole(db *sql.DB, id int, role models.Role) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRow(
		"UPDATE users SET role = $1 WHERE id = $2 RETURNING id, email, name, role, to_char(birthday, 'YYYY-MM-DD') AS birthday, created_at",
		role, id,
	).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Birthday, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func CreateUser(db *sql.DB, email, passwordHash, name string, role models.Role) (*models.User, error) {
	u := &models.User{}
	err := db.QueryRow(
		"INSERT INTO users (email, password, name, role) VALUES ($1, $2, $3, $4) RETURNING id, email, name, role, to_char(birthday, 'YYYY-MM-DD') AS birthday, created_at",
		email, passwordHash, name, role,
	).Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.Birthday, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}


package db

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func SeedAdmin(db *sql.DB, email, password string) error {
	if email == "" || password == "" {
		return nil
	}

	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE role = 'admin')").Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Exec(
		"INSERT INTO users (email, password, name, role) VALUES ($1, $2, $3, $4)",
		email, string(hash), "Admin", "admin",
	)
	if err != nil {
		return err
	}

	log.Printf("admin user created: %s", email)
	return nil
}

package db

import (
	"database/sql"
	"time"
)

type RulesContent struct {
	Content     string    `json:"content"`
	UpdatedBy   *int      `json:"updated_by"`
	UpdatedAt   time.Time `json:"updated_at"`
	EditorName  string    `json:"editor_name"`
}

func GetRules(db *sql.DB) (*RulesContent, error) {
	r := &RulesContent{}
	var editorName sql.NullString
	err := db.QueryRow(`
		SELECT r.content, r.updated_by, r.updated_at, u.name
		FROM rules r
		LEFT JOIN users u ON u.id = r.updated_by
		WHERE r.id = 1
	`).Scan(&r.Content, &r.UpdatedBy, &r.UpdatedAt, &editorName)
	if err != nil {
		return nil, err
	}
	r.EditorName = editorName.String
	return r, nil
}

func UpdateRules(db *sql.DB, content string, userID int) (*RulesContent, error) {
	r := &RulesContent{}
	err := db.QueryRow(`
		UPDATE rules SET content = $1, updated_by = $2, updated_at = NOW()
		WHERE id = 1
		RETURNING content, updated_by, updated_at
	`, content, userID).Scan(&r.Content, &r.UpdatedBy, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	// Fetch editor name
	if r.UpdatedBy != nil {
		db.QueryRow("SELECT name FROM users WHERE id = $1", *r.UpdatedBy).Scan(&r.EditorName)
	}
	return r, nil
}

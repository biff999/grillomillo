package db

import (
	"database/sql"
	"time"

	"github.com/biff999/grillomillo/backend/internal/models"
)

func CreateEvent(db *sql.DB, title string, date time.Time, description, location *string, createdBy int) (*models.Event, error) {
	e := &models.Event{}
	err := db.QueryRow(
		`INSERT INTO events (title, date, description, location, created_by)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, title, date, description, location, created_by, created_at, birthday_user_id`,
		title, date, description, location, createdBy,
	).Scan(&e.ID, &e.Title, &e.Date, &e.Description, &e.Location, &e.CreatedBy, &e.CreatedAt, &e.BirthdayUserID)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func UpdateEvent(db *sql.DB, id int, title string, date time.Time, description, location *string) (*models.Event, error) {
	e := &models.Event{}
	err := db.QueryRow(
		`UPDATE events SET title = $1, date = $2, description = $3, location = $4
		 WHERE id = $5
		 RETURNING id, title, date, description, location, created_by, created_at, birthday_user_id`,
		title, date, description, location, id,
	).Scan(&e.ID, &e.Title, &e.Date, &e.Description, &e.Location, &e.CreatedBy, &e.CreatedAt, &e.BirthdayUserID)
	if err != nil {
		return nil, err
	}
	return e, nil
}

func DeleteEvent(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM events WHERE id = $1", id)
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

func ListEvents(db *sql.DB) ([]models.EventDetail, error) {
	rows, err := db.Query(`
		SELECT e.id, e.title, e.date, e.description, e.location, e.created_by, e.created_at, e.birthday_user_id, u.name
		FROM events e
		JOIN users u ON u.id = e.created_by
		WHERE e.date >= NOW() - INTERVAL '365 days'
		ORDER BY e.date ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.EventDetail
	for rows.Next() {
		var ed models.EventDetail
		if err := rows.Scan(&ed.ID, &ed.Title, &ed.Date, &ed.Description, &ed.Location, &ed.CreatedBy, &ed.CreatedAt, &ed.BirthdayUserID, &ed.CreatorName); err != nil {
			return nil, err
		}
		events = append(events, ed)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Load responses for all events
	for i := range events {
		responses, err := getEventResponses(db, events[i].ID)
		if err != nil {
			return nil, err
		}
		events[i].Responses = responses
	}

	return events, nil
}

func GetEvent(db *sql.DB, id int) (*models.EventDetail, error) {
	ed := &models.EventDetail{}
	err := db.QueryRow(`
		SELECT e.id, e.title, e.date, e.description, e.location, e.created_by, e.created_at, e.birthday_user_id, u.name
		FROM events e
		JOIN users u ON u.id = e.created_by
		WHERE e.id = $1`, id,
	).Scan(&ed.ID, &ed.Title, &ed.Date, &ed.Description, &ed.Location, &ed.CreatedBy, &ed.CreatedAt, &ed.BirthdayUserID, &ed.CreatorName)
	if err != nil {
		return nil, err
	}
	responses, err := getEventResponses(db, id)
	if err != nil {
		return nil, err
	}
	ed.Responses = responses
	return ed, nil
}

func getEventResponses(db *sql.DB, eventID int) ([]models.EventResponse, error) {
	rows, err := db.Query(`
		SELECT er.event_id, er.user_id, u.name, u.avatar, er.status
		FROM event_responses er
		JOIN users u ON u.id = er.user_id
		WHERE er.event_id = $1
		ORDER BY u.name`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var responses []models.EventResponse
	for rows.Next() {
		var r models.EventResponse
		if err := rows.Scan(&r.EventID, &r.UserID, &r.UserName, &r.UserAvatar, &r.Status); err != nil {
			return nil, err
		}
		responses = append(responses, r)
	}
	return responses, rows.Err()
}

func UpsertEventResponse(db *sql.DB, eventID, userID int, status models.RSVPStatus) error {
	_, err := db.Exec(
		`INSERT INTO event_responses (event_id, user_id, status) VALUES ($1, $2, $3)
		 ON CONFLICT (event_id, user_id) DO UPDATE SET status = $3`,
		eventID, userID, status)
	return err
}

func GetEventCreator(db *sql.DB, eventID int) (int, error) {
	var creatorID int
	err := db.QueryRow(`SELECT created_by FROM events WHERE id = $1`, eventID).Scan(&creatorID)
	return creatorID, err
}

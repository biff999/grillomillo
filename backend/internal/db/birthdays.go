package db

import (
	"database/sql"
	"time"
)

type BirthdayUser struct {
	ID       int
	Name     string
	Birthday time.Time
}

// GetUsersWithBirthdays returns all users that have a birthday set.
func GetUsersWithBirthdays(db *sql.DB) ([]BirthdayUser, error) {
	rows, err := db.Query("SELECT id, name, birthday FROM users WHERE birthday IS NOT NULL")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []BirthdayUser
	for rows.Next() {
		var u BirthdayUser
		if err := rows.Scan(&u.ID, &u.Name, &u.Birthday); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// BirthdayEventExists checks if a birthday event already exists for a user in a given year.
func BirthdayEventExists(db *sql.DB, userID, year int) (bool, error) {
	var exists bool
	err := db.QueryRow(
		`SELECT EXISTS(
			SELECT 1 FROM events
			WHERE birthday_user_id = $1
			  AND EXTRACT(YEAR FROM date) = $2
		)`, userID, year,
	).Scan(&exists)
	return exists, err
}

// CreateBirthdayEvent creates a system-generated birthday event.
// created_by is set to the birthday user's own ID (they "own" it but it's auto-generated).
func CreateBirthdayEvent(db *sql.DB, userID int, userName string, birthdayDate time.Time) error {
	title := userName + " hat Geburtstag!"
	_, err := db.Exec(
		`INSERT INTO events (title, date, description, location, created_by, birthday_user_id)
		 VALUES ($1, $2, NULL, NULL, $3, $4)`,
		title, birthdayDate, userID, userID,
	)
	return err
}

type BirthdayEvent struct {
	EventID        int
	BirthdayUserID int
	UserName       string
}

type NotificationRecipient struct {
	ID           int
	Email        string
	Name         string
	EmailEnabled bool
}

// GetTodayBirthdayEventsToNotify returns birthday events happening today that haven't been notified yet.
func GetTodayBirthdayEventsToNotify(db *sql.DB) ([]BirthdayEvent, error) {
	today := time.Now().Format("2006-01-02")
	rows, err := db.Query(`
		SELECT e.id, e.birthday_user_id, u.name
		FROM events e
		JOIN users u ON u.id = e.birthday_user_id
		WHERE e.birthday_user_id IS NOT NULL
		  AND e.birthday_notified_at IS NULL
		  AND e.date::date = $1`, today)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []BirthdayEvent
	for rows.Next() {
		var r BirthdayEvent
		if err := rows.Scan(&r.EventID, &r.BirthdayUserID, &r.UserName); err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return results, rows.Err()
}

// GetBirthdayNotificationRecipients returns users who opted in to birthday notifications
// (everyone by default), excluding the birthday person themselves.
func GetBirthdayNotificationRecipients(db *sql.DB, excludeUserID int) ([]NotificationRecipient, error) {
	rows, err := db.Query(`
		SELECT u.id, u.email, u.name, COALESCE(np.email_enabled, TRUE)
		FROM users u
		LEFT JOIN notification_preferences np ON np.user_id = u.id
		WHERE u.id != $1
		  AND COALESCE(np.birthday_reminders, TRUE) = TRUE`, excludeUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var recipients []NotificationRecipient
	for rows.Next() {
		var r NotificationRecipient
		if err := rows.Scan(&r.ID, &r.Email, &r.Name, &r.EmailEnabled); err != nil {
			return nil, err
		}
		recipients = append(recipients, r)
	}
	return recipients, rows.Err()
}

func MarkBirthdayNotified(db *sql.DB, eventID int) error {
	_, err := db.Exec("UPDATE events SET birthday_notified_at = NOW() WHERE id = $1", eventID)
	return err
}

// DeleteBirthdayEventsForYear deletes all auto-generated birthday events for a given year.
func DeleteBirthdayEventsForYear(db *sql.DB, year int) (int64, error) {
	result, err := db.Exec(
		`DELETE FROM events
		 WHERE birthday_user_id IS NOT NULL
		   AND EXTRACT(YEAR FROM date) = $1`, year,
	)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

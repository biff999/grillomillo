package db

import (
	"database/sql"

	"github.com/biff999/grillomillo/backend/internal/models"
)

func GetNotificationPreferences(db *sql.DB, userID int) (*models.NotificationPreferences, error) {
	p := &models.NotificationPreferences{UserID: userID}
	err := db.QueryRow(
		"SELECT event_reminders, birthday_reminders, email_enabled FROM notification_preferences WHERE user_id = $1",
		userID,
	).Scan(&p.EventReminders, &p.BirthdayReminders, &p.EmailEnabled)
	if err == sql.ErrNoRows {
		// Return defaults
		p.EventReminders = true
		p.BirthdayReminders = true
		p.EmailEnabled = true
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func UpsertNotificationPreferences(db *sql.DB, userID int, eventReminders, birthdayReminders, emailEnabled bool) (*models.NotificationPreferences, error) {
	p := &models.NotificationPreferences{}
	err := db.QueryRow(
		`INSERT INTO notification_preferences (user_id, event_reminders, birthday_reminders, email_enabled)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) DO UPDATE SET event_reminders = $2, birthday_reminders = $3, email_enabled = $4
		 RETURNING user_id, event_reminders, birthday_reminders, email_enabled`,
		userID, eventReminders, birthdayReminders, emailEnabled,
	).Scan(&p.UserID, &p.EventReminders, &p.BirthdayReminders, &p.EmailEnabled)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// UsersWithBirthdayRemindersEnabled returns user IDs that have birthday reminders enabled (or no row = default true).
func UsersWithBirthdayRemindersEnabled(db *sql.DB) (map[int]bool, error) {
	rows, err := db.Query(`
		SELECT u.id
		FROM users u
		LEFT JOIN notification_preferences np ON np.user_id = u.id
		WHERE COALESCE(np.birthday_reminders, TRUE) = TRUE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[int]bool)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result[id] = true
	}
	return result, rows.Err()
}

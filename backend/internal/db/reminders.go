package db

import (
	"database/sql"
	"time"
)

type PendingReminder struct {
	EventID    int
	EventTitle string
	EventDate  time.Time
	Location   *string
	UserID     int
	UserEmail  string
	UserName   string
	// EmailEnabled is false when the member only wants push notifications.
	EmailEnabled bool
}

// GetPendingReminders finds accepted event responses where:
// - the event is exactly 7 days away (between 6 and 7 days from now)
// - no reminder has been sent yet
func GetPendingReminders(db *sql.DB) ([]PendingReminder, error) {
	now := time.Now()
	from := now.Add(6 * 24 * time.Hour)
	to := now.Add(7 * 24 * time.Hour)

	rows, err := db.Query(`
		SELECT e.id, e.title, e.date, e.location, u.id, u.email, u.name,
		       COALESCE(np.email_enabled, TRUE)
		FROM event_responses er
		JOIN events e ON e.id = er.event_id
		JOIN users u ON u.id = er.user_id
		LEFT JOIN notification_preferences np ON np.user_id = u.id
		WHERE er.status = 'accepted'
		  AND er.reminder_sent_at IS NULL
		  AND e.date >= $1
		  AND e.date < $2
		  AND COALESCE(np.event_reminders, TRUE) = TRUE`,
		from, to,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reminders []PendingReminder
	for rows.Next() {
		var r PendingReminder
		if err := rows.Scan(&r.EventID, &r.EventTitle, &r.EventDate, &r.Location, &r.UserID, &r.UserEmail, &r.UserName, &r.EmailEnabled); err != nil {
			return nil, err
		}
		reminders = append(reminders, r)
	}
	return reminders, rows.Err()
}

func MarkReminderSent(db *sql.DB, eventID, userID int) error {
	_, err := db.Exec(
		"UPDATE event_responses SET reminder_sent_at = NOW() WHERE event_id = $1 AND user_id = $2",
		eventID, userID,
	)
	return err
}

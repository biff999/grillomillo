package db

import "database/sql"

type PushSubscription struct {
	ID       int
	UserID   int
	Endpoint string
	P256dh   string
	Auth     string
}

// UpsertPushSubscription stores a device subscription. The endpoint is unique per
// browser, so if another member logs in on the same device it moves to them.
func UpsertPushSubscription(db *sql.DB, userID int, endpoint, p256dh, auth, userAgent string) error {
	_, err := db.Exec(
		`INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, user_agent)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (endpoint) DO UPDATE
		 SET user_id = $1, p256dh = $3, auth = $4, user_agent = $5`,
		userID, endpoint, p256dh, auth, userAgent,
	)
	return err
}

// DeletePushSubscription removes one of the user's own subscriptions.
func DeletePushSubscription(db *sql.DB, userID int, endpoint string) error {
	_, err := db.Exec("DELETE FROM push_subscriptions WHERE user_id = $1 AND endpoint = $2", userID, endpoint)
	return err
}

// DeletePushSubscriptionByID removes a subscription the push service reported as gone.
func DeletePushSubscriptionByID(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM push_subscriptions WHERE id = $1", id)
	return err
}

func GetPushSubscriptionsForUser(db *sql.DB, userID int) ([]PushSubscription, error) {
	rows, err := db.Query(
		"SELECT id, user_id, endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = $1",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subs []PushSubscription
	for rows.Next() {
		var s PushSubscription
		if err := rows.Scan(&s.ID, &s.UserID, &s.Endpoint, &s.P256dh, &s.Auth); err != nil {
			return nil, err
		}
		subs = append(subs, s)
	}
	return subs, rows.Err()
}

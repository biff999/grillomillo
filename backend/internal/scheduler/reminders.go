package scheduler

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/email"
	"github.com/biff999/grillomillo/backend/internal/push"
)

func StartEventReminders(database *sql.DB, sender *email.Sender, pushSender *push.Sender) {
	go func() {
		// Run once on startup, then every hour
		run(database, sender, pushSender)
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			run(database, sender, pushSender)
		}
	}()
	log.Println("event reminder scheduler started (hourly)")
}

func run(database *sql.DB, sender *email.Sender, pushSender *push.Sender) {
	reminders, err := db.GetPendingReminders(database)
	if err != nil {
		log.Printf("ERROR fetching pending reminders: %v", err)
		return
	}

	for _, r := range reminders {
		eventDate := r.EventDate.Format("02.01.2006 15:04 Uhr")
		if r.EventDate.Hour() == 0 && r.EventDate.Minute() == 0 {
			eventDate = r.EventDate.Format("02.01.2006")
		}

		location := ""
		if r.Location != nil {
			location = *r.Location
		}

		if r.EmailEnabled {
			// A failed email is retried next hour, so push waits until email worked
			// to avoid sending the same push again.
			if err := sender.SendEventReminder(r.UserEmail, r.UserName, r.EventTitle, eventDate, location); err != nil {
				log.Printf("ERROR sending event reminder to %s for event %d: %v", r.UserEmail, r.EventID, err)
				continue
			}
			log.Printf("event reminder email sent to %s for '%s'", r.UserEmail, r.EventTitle)
		}

		body := "In einer Woche: " + eventDate
		if location != "" {
			body += " · " + location
		}
		sendPush(pushSender, r.UserID, push.Notification{
			Title: "Erinnerung: " + r.EventTitle,
			Body:  body,
			URL:   "/calendar",
			Tag:   fmt.Sprintf("event-%d", r.EventID),
		})

		if err := db.MarkReminderSent(database, r.EventID, r.UserID); err != nil {
			log.Printf("ERROR marking reminder sent for event %d user %d: %v", r.EventID, r.UserID, err)
		}
	}
}

// sendPush delivers best effort: failures are logged but never block the email path.
func sendPush(pushSender *push.Sender, userID int, n push.Notification) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	delivered, err := pushSender.SendToUser(ctx, userID, n)
	if err != nil {
		log.Printf("ERROR sending push to user %d: %v", userID, err)
		return
	}
	if delivered > 0 {
		log.Printf("push '%s' delivered to %d device(s) of user %d", n.Title, delivered, userID)
	}
}

package scheduler

import (
	"database/sql"
	"log"
	"time"

	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/email"
)

func StartEventReminders(database *sql.DB, sender *email.Sender) {
	go func() {
		// Run once on startup, then every hour
		run(database, sender)
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			run(database, sender)
		}
	}()
	log.Println("event reminder scheduler started (hourly)")
}

func run(database *sql.DB, sender *email.Sender) {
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

		if err := sender.SendEventReminder(r.UserEmail, r.UserName, r.EventTitle, eventDate, location); err != nil {
			log.Printf("ERROR sending event reminder to %s for event %d: %v", r.UserEmail, r.EventID, err)
			continue
		}

		if err := db.MarkReminderSent(database, r.EventID, r.UserID); err != nil {
			log.Printf("ERROR marking reminder sent for event %d user %d: %v", r.EventID, r.UserID, err)
		} else {
			log.Printf("event reminder sent to %s for '%s'", r.UserEmail, r.EventTitle)
		}
	}
}

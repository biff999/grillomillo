package scheduler

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/biff999/grillomillo/backend/internal/db"
	"github.com/biff999/grillomillo/backend/internal/email"
	"github.com/biff999/grillomillo/backend/internal/push"
)

func StartBirthdaySync(database *sql.DB, sender *email.Sender, pushSender *push.Sender) {
	go func() {
		syncBirthdays(database)
		sendBirthdayNotifications(database, sender, pushSender)
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			syncBirthdays(database)
			sendBirthdayNotifications(database, sender, pushSender)
		}
	}()
	log.Println("birthday event sync started (hourly)")
}

func syncBirthdays(database *sql.DB) {
	now := time.Now()
	currentYear := now.Year()
	lastYear := currentYear - 1

	// Clean up last year's birthday events
	deleted, err := db.DeleteBirthdayEventsForYear(database, lastYear)
	if err != nil {
		log.Printf("ERROR cleaning up birthday events for %d: %v", lastYear, err)
	} else if deleted > 0 {
		log.Printf("cleaned up %d birthday events from %d", deleted, lastYear)
	}

	// Generate birthday events for current year
	users, err := db.GetUsersWithBirthdays(database)
	if err != nil {
		log.Printf("ERROR fetching users with birthdays: %v", err)
		return
	}

	for _, u := range users {
		exists, err := db.BirthdayEventExists(database, u.ID, currentYear)
		if err != nil {
			log.Printf("ERROR checking birthday event for user %d: %v", u.ID, err)
			continue
		}
		if exists {
			continue
		}

		birthdayThisYear := time.Date(currentYear, u.Birthday.Month(), u.Birthday.Day(), 0, 0, 0, 0, time.UTC)

		if err := db.CreateBirthdayEvent(database, u.ID, u.Name, birthdayThisYear); err != nil {
			log.Printf("ERROR creating birthday event for user %d: %v", u.ID, err)
		} else {
			log.Printf("created birthday event for %s on %s", u.Name, birthdayThisYear.Format("02.01.2006"))
		}
	}
}

func sendBirthdayNotifications(database *sql.DB, sender *email.Sender, pushSender *push.Sender) {
	events, err := db.GetTodayBirthdayEventsToNotify(database)
	if err != nil {
		log.Printf("ERROR fetching today's birthday events: %v", err)
		return
	}

	for _, evt := range events {
		recipients, err := db.GetBirthdayNotificationRecipients(database, evt.BirthdayUserID)
		if err != nil {
			log.Printf("ERROR fetching birthday notification recipients: %v", err)
			continue
		}

		for _, r := range recipients {
			if r.EmailEnabled {
				if err := sender.SendBirthdayNotification(r.Email, r.Name, evt.UserName); err != nil {
					log.Printf("ERROR sending birthday notification to %s: %v", r.Email, err)
				} else {
					log.Printf("birthday notification sent to %s for %s's birthday", r.Email, evt.UserName)
				}
			}

			sendPush(pushSender, r.ID, push.Notification{
				Title: "🎂 " + evt.UserName + " hat heute Geburtstag!",
				Body:  "Vergiss nicht zu gratulieren.",
				URL:   "/calendar",
				Tag:   fmt.Sprintf("birthday-%d", evt.EventID),
			})
		}

		if err := db.MarkBirthdayNotified(database, evt.EventID); err != nil {
			log.Printf("ERROR marking birthday event %d as notified: %v", evt.EventID, err)
		}
	}
}

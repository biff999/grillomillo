package models

import "time"

type RSVPStatus string

const (
	RSVPAccepted RSVPStatus = "accepted"
	RSVPDeclined RSVPStatus = "declined"
	RSVPMaybe    RSVPStatus = "maybe"
)

type Event struct {
	ID             int       `json:"id"`
	Title          string    `json:"title"`
	Date           time.Time `json:"date"`
	Description    *string   `json:"description,omitempty"`
	Location       *string   `json:"location,omitempty"`
	CreatedBy      int       `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
	BirthdayUserID *int      `json:"birthday_user_id,omitempty"`
}

type EventResponse struct {
	EventID    int        `json:"event_id"`
	UserID     int        `json:"user_id"`
	UserName   string     `json:"user_name"`
	UserAvatar *string    `json:"user_avatar"`
	Status     RSVPStatus `json:"status"`
}

type EventDetail struct {
	Event
	CreatorName string          `json:"creator_name"`
	Responses   []EventResponse `json:"responses"`
}

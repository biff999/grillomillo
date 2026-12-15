package models

import "time"

type Role string

const (
	RoleAdmin    Role = "admin"
	RoleMember   Role = "member"
	RoleScribbler Role = "scribbler"
)

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Name      string    `json:"name"`
	Role      Role      `json:"role"`
	Birthday  *string   `json:"birthday,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type NotificationPreferences struct {
	UserID            int  `json:"user_id"`
	EventReminders    bool `json:"event_reminders"`
	BirthdayReminders bool `json:"birthday_reminders"`
	EmailEnabled      bool `json:"email_enabled"`
}

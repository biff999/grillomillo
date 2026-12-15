package models

import "time"

type Invite struct {
	ID        int        `json:"id"`
	Email     string     `json:"email"`
	Token     string     `json:"-"`
	Role      string     `json:"role"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

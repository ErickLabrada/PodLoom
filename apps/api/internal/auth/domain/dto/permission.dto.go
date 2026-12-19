package auth

import "time"

// A zero ExpiresAt means the permission does not expire (granted by a role).
type Permission struct {
	ID        string
	Name      string
	ExpiresAt time.Time
}

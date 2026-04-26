package password

import "time"

type Password struct {
	ID        string
	UserID    string
	Hash      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

package system

import "time"

type System struct {
	ID        string
	Name      string
	Type      SystemType
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewSystem(name string, t SystemType) *System {
	return &System{
		ID:        "",
		Name:      name,
		Type:      t,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

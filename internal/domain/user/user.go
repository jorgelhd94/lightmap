package user

import (
	"errors"
	"strings"
	"time"
)

var ErrNotFound = errors.New("user not found")

// There is one identity in the product and no authentication anywhere, by the owner's decision:
// the server binds to 127.0.0.1 on their own machine. The id is fixed so it survives a restart
// and every plan, comment and decision keeps pointing at the same row.
const (
	GuestID   = "guest"
	GuestName = "Guest"
)

type User struct {
	ID        string
	Name      string
	CreatedAt time.Time
}

func Guest(now time.Time) *User {
	return &User{ID: GuestID, Name: GuestName, CreatedAt: now}
}

func New(id, name string, now time.Time) (*User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("name: must not be empty")
	}
	return &User{ID: id, Name: name, CreatedAt: now}, nil
}

func (u *User) Display() string { return u.Name }

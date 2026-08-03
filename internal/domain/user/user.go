package user

import (
	"errors"
	"strings"
	"time"
)

var ErrNotFound = errors.New("user not found")

type User struct {
	ID          string
	GitHubLogin string
	Name        string
	AvatarURL   string
	CreatedAt   time.Time
}

func New(id, login, name, avatarURL string, now time.Time) (*User, error) {
	login = strings.TrimSpace(login)
	if login == "" {
		return nil, errors.New("github_login: must not be empty")
	}
	if strings.TrimSpace(name) == "" {
		name = login
	}
	return &User{
		ID:          id,
		GitHubLogin: login,
		Name:        strings.TrimSpace(name),
		AvatarURL:   strings.TrimSpace(avatarURL),
		CreatedAt:   now,
	}, nil
}

func (u *User) Display() string {
	if u.Name != "" {
		return u.Name
	}
	return u.GitHubLogin
}

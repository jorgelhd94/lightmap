package project

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNotFound = errors.New("project not found")

const (
	MaxNameLen        = 80
	MaxDescriptionLen = 300
)

// Project is what plans belong to. It is not a code source: nothing here is indexed, cloned or
// watched. Repo is stored for one reason — it is how an agent recognises the project it is
// standing in — and an indexer, when there is one, will hang off the project rather than replace it.
type Project struct {
	ID          string
	Name        string
	Description string
	Repo        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type NewParams struct {
	ID          string
	Name        string
	Description string
	Repo        string
	Now         time.Time
}

func New(p NewParams) (*Project, error) {
	name, err := validName(p.Name)
	if err != nil {
		return nil, err
	}
	description, err := validDescription(p.Description)
	if err != nil {
		return nil, err
	}
	return &Project{
		ID:          p.ID,
		Name:        name,
		Description: description,
		Repo:        strings.TrimSpace(p.Repo),
		CreatedAt:   p.Now,
		UpdatedAt:   p.Now,
	}, nil
}

func (p *Project) Update(name, description, repo string, now time.Time) error {
	next, err := validName(name)
	if err != nil {
		return err
	}
	nextDescription, err := validDescription(description)
	if err != nil {
		return err
	}
	p.Name, p.Description, p.Repo, p.UpdatedAt = next, nextDescription, strings.TrimSpace(repo), now
	return nil
}

func validName(value string) (string, error) {
	name := strings.TrimSpace(value)
	switch {
	case name == "":
		return "", errors.New("name: must not be empty")
	case len(name) > MaxNameLen:
		return "", fmt.Errorf("name: must be at most %d characters", MaxNameLen)
	}
	return name, nil
}

func validDescription(value string) (string, error) {
	description := strings.TrimSpace(value)
	if len(description) > MaxDescriptionLen {
		return "", fmt.Errorf("description: must be at most %d characters", MaxDescriptionLen)
	}
	return description, nil
}

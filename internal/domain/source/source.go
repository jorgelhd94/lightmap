package source

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrNotFound = errors.New("source not found")

// Kind mirrors the three origins of code the system indexes. The plan viewer
// only needs a source to exist and be nameable; the indexer arrives with the
// code map.
type Kind string

const (
	KindGitHub      Kind = "github"
	KindLocalMount  Kind = "local_mount"
	KindLocalPush   Kind = "local_push"
	KindPlaceholder Kind = "placeholder"
)

func AllKinds() []Kind {
	return []Kind{KindGitHub, KindLocalMount, KindLocalPush, KindPlaceholder}
}

func (k Kind) Validate() error {
	switch k {
	case KindGitHub, KindLocalMount, KindLocalPush, KindPlaceholder:
		return nil
	default:
		return fmt.Errorf("unknown source kind %q", string(k))
	}
}

type Source struct {
	ID            string
	Kind          Kind
	Name          string
	Location      string
	DefaultBranch string
	CreatedAt     time.Time
	LastIndexedAt *time.Time
	IndexStatus   string
}

type NewParams struct {
	ID            string
	Kind          Kind
	Name          string
	Location      string
	DefaultBranch string
	Now           time.Time
}

func New(p NewParams) (*Source, error) {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return nil, errors.New("name: must not be empty")
	}
	if err := p.Kind.Validate(); err != nil {
		return nil, err
	}
	branch := strings.TrimSpace(p.DefaultBranch)
	if branch == "" {
		branch = "main"
	}
	return &Source{
		ID:            p.ID,
		Kind:          p.Kind,
		Name:          name,
		Location:      strings.TrimSpace(p.Location),
		DefaultBranch: branch,
		CreatedAt:     p.Now,
		IndexStatus:   "not_indexed",
	}, nil
}

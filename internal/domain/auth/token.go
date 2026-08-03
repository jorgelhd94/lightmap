package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrNotFound = errors.New("token not found")
	ErrExpired  = errors.New("token expired")
)

const Prefix = "lgt_"

type Scope string

const (
	ScopeMCP Scope = "mcp"
	ScopeCLI Scope = "cli"
	ScopeUI  Scope = "ui"
)

func (s Scope) Validate() error {
	switch s {
	case ScopeMCP, ScopeCLI, ScopeUI:
		return nil
	default:
		return fmt.Errorf("unknown token scope %q", string(s))
	}
}

type Token struct {
	ID         string
	UserID     string
	Hash       string
	Scope      Scope
	Label      string
	CreatedAt  time.Time
	ExpiresAt  *time.Time
	LastUsedAt *time.Time
}

// HashSecret is what reaches the database; the plaintext is shown once at issue
// time and never stored.
func HashSecret(secret string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(secret)))
	return hex.EncodeToString(sum[:])
}

func (t *Token) IsExpired(now time.Time) bool {
	return t.ExpiresAt != nil && now.After(*t.ExpiresAt)
}

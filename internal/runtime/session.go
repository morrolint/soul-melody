package runtime

import (
	"context"
	"errors"
	"time"

	"github.com/cloudwego/eino/schema"
)

var ErrSessionNotFound = errors.New("session not found")

// Session represents conversation history managed by an external session service.
type Session struct {
	ID        string            `json:"id"`
	History   []*schema.Message `json:"history"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// SessionStore abstracts session persistence behind an external service boundary.
type SessionStore interface {
	Load(ctx context.Context, sessionID string) (*Session, error)
	Save(ctx context.Context, session *Session) error
	Reset(ctx context.Context, sessionID string) error
}

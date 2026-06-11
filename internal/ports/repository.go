package ports

import (
	"context"
	"errors"
)

// ErrNotFound is returned by FindByID when no conversation has the given ID.
var ErrNotFound = errors.New("conversation not found")

// ConversationRepository persists and retrieves conversations.
type ConversationRepository interface {
	Save(ctx context.Context, convo Conversation) error
	// FindByID returns the conversation with the given ID, or an error
	// wrapping ErrNotFound if it does not exist.
	FindByID(ctx context.Context, id string) (Conversation, error)
	FindAll(ctx context.Context) ([]Conversation, error)
	Delete(ctx context.Context, id string) error
}

// Conversation represents a persisted conversation.
type Conversation struct {
	ID       string
	Messages []Message
}

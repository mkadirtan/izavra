package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/mkadirtan/izavra/internal/ports"
)

// ConversationRepository stores conversations in memory.
// Suitable for development and testing. Not persistent across restarts.
type ConversationRepository struct {
	mu   sync.RWMutex
	data map[string]ports.Conversation
}

func NewConversationRepository() *ConversationRepository {
	return &ConversationRepository{
		data: make(map[string]ports.Conversation),
	}
}

func (r *ConversationRepository) Save(ctx context.Context, convo ports.Conversation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[convo.ID] = convo
	return nil
}

func (r *ConversationRepository) FindByID(ctx context.Context, id string) (ports.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	convo, ok := r.data[id]
	if !ok {
		return ports.Conversation{}, fmt.Errorf("conversation %s: %w", id, ports.ErrNotFound)
	}
	return convo, nil
}

func (r *ConversationRepository) FindAll(ctx context.Context) ([]ports.Conversation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]ports.Conversation, 0, len(r.data))
	for _, convo := range r.data {
		result = append(result, convo)
	}
	return result, nil
}

func (r *ConversationRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.data, id)
	return nil
}

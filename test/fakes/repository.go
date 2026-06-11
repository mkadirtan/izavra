package fakes

import (
	"context"
	"fmt"
	"sync"

	"github.com/mkadirtan/izavra/internal/ports"
)

// FakeConversationRepository is an in-memory store for testing.
// Unlike the memory adapter, this one is designed for test assertions.
type FakeConversationRepository struct {
	mu   sync.RWMutex
	data map[string]ports.Conversation
	Err  error // Set this to simulate errors
}

func NewFakeConversationRepository() *FakeConversationRepository {
	return &FakeConversationRepository{
		data: make(map[string]ports.Conversation),
	}
}

func (f *FakeConversationRepository) Save(ctx context.Context, convo ports.Conversation) error {
	if f.Err != nil {
		return f.Err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.data[convo.ID] = convo
	return nil
}

func (f *FakeConversationRepository) FindByID(ctx context.Context, id string) (ports.Conversation, error) {
	if f.Err != nil {
		return ports.Conversation{}, f.Err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	convo, ok := f.data[id]
	if !ok {
		return ports.Conversation{}, fmt.Errorf("conversation %s: %w", id, ports.ErrNotFound)
	}
	return convo, nil
}

func (f *FakeConversationRepository) FindAll(ctx context.Context) ([]ports.Conversation, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	result := make([]ports.Conversation, 0, len(f.data))
	for _, convo := range f.data {
		result = append(result, convo)
	}
	return result, nil
}

func (f *FakeConversationRepository) Delete(ctx context.Context, id string) error {
	if f.Err != nil {
		return f.Err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.data, id)
	return nil
}

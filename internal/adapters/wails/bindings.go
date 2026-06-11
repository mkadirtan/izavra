package wails

import (
	"context"
	"log/slog"

	"github.com/mkadirtan/izavra/internal/app/agent"
	"github.com/mkadirtan/izavra/internal/ports"
)

// Bindings exposes agent functionality to the Wails frontend.
type Bindings struct {
	service *agent.Service
}

func NewBindings(service *agent.Service) *Bindings {
	return &Bindings{service: service}
}

// StartVoiceCapture begins audio recording via the transcriber.
func (b *Bindings) StartVoiceCapture() error {
	return b.service.StartVoiceCapture(context.Background())
}

// StopVoiceCapture stops recording and returns the transcribed text.
func (b *Bindings) StopVoiceCapture() (string, error) {
	return b.service.StopVoiceCapture(context.Background())
}

// SendVoiceInput processes a voice recording and returns the AI response.
// Called from the frontend when the user finishes a microphone recording.
func (b *Bindings) SendVoiceInput(convoID string, audioData []byte, format string, duration float64) (string, error) {
	return b.service.ProcessVoiceInput(context.Background(), convoID, ports.AudioInput{
		Data:     audioData,
		Format:   ports.AudioFormat(format),
		Duration: duration,
	})
}

// SendTextInput processes a text message and returns the AI response.
// Called from the frontend when the user sends a chat message.
func (b *Bindings) SendTextInput(convoID string, text string) (string, error) {
	return b.service.ProcessTextInput(context.Background(), convoID, text)
}

// DebugLog mirrors a frontend debug-panel line into the backend log.
func (b *Bindings) DebugLog(message string) {
	slog.Info(message, "source", "frontend")
}

// GetConversations returns all saved conversations for the UI.
func (b *Bindings) GetConversations() ([]ports.Conversation, error) {
	return b.service.GetConversations(context.Background())
}

// NewConversation creates a new conversation and returns its ID.
func (b *Bindings) NewConversation() (string, error) {
	return b.service.NewConversation(context.Background())
}

// DeleteConversation removes a conversation by ID.
func (b *Bindings) DeleteConversation(id string) error {
	return b.service.DeleteConversation(context.Background(), id)
}

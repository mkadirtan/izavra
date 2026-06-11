package agent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/mkadirtan/izavra/internal/domain/conversation"
	"github.com/mkadirtan/izavra/internal/ports"
)

const defaultMaxTokens = 512

// Service orchestrates the voice → AI → voice agent loop.
type Service struct {
	transcriber ports.Transcriber
	synthesizer ports.Synthesizer
	inferencer  ports.Inferencer
	repo        ports.ConversationRepository
}

func NewService(
	transcriber ports.Transcriber,
	synthesizer ports.Synthesizer,
	inferencer ports.Inferencer,
	repo ports.ConversationRepository,
) *Service {
	return &Service{
		transcriber: transcriber,
		synthesizer: synthesizer,
		inferencer:  inferencer,
		repo:        repo,
	}
}

// ProcessVoiceInput transcribes audio and runs the inference turn on the result.
func (s *Service) ProcessVoiceInput(ctx context.Context, convoID string, audio ports.AudioInput) (string, error) {
	transcript, err := s.transcriber.Transcribe(ctx, audio)
	if err != nil {
		return "", fmt.Errorf("transcribing audio: %w", err)
	}

	return s.processUserMessage(ctx, convoID, transcript.Text)
}

// ProcessTextInput runs one inference turn on a text message and returns the AI response.
func (s *Service) ProcessTextInput(ctx context.Context, convoID string, text string) (string, error) {
	return s.processUserMessage(ctx, convoID, text)
}

func (s *Service) processUserMessage(ctx context.Context, convoID, text string) (string, error) {
	convo, err := s.loadConversation(ctx, convoID)
	if err != nil {
		return "", err
	}
	convo.AddUserMessage(text)

	result, err := s.inferencer.Infer(ctx, buildPrompt(convo))
	if err != nil {
		return "", fmt.Errorf("running inference: %w", err)
	}
	convo.AddAssistantMessage(result.Text)

	if err := s.saveConversation(ctx, convo); err != nil {
		return "", fmt.Errorf("saving conversation: %w", err)
	}

	// TTS is a secondary output channel; a synthesis failure must not fail the turn.
	if _, err := s.synthesizer.Synthesize(ctx, result.Text, ports.SynthesisOptions{}); err != nil {
		slog.Warn("text-to-speech failed", "error", err)
	}

	return result.Text, nil
}

// loadConversation rebuilds the aggregate from storage, or starts a fresh one
// when the ID is unknown. Any other repository failure is propagated.
func (s *Service) loadConversation(ctx context.Context, id string) (*conversation.Conversation, error) {
	stored, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, ports.ErrNotFound) {
		return conversation.New(id), nil
	}
	if err != nil {
		return nil, fmt.Errorf("loading conversation: %w", err)
	}

	convo := conversation.New(stored.ID)
	for _, m := range stored.Messages {
		switch conversation.Role(m.Role) {
		case conversation.RoleUser:
			convo.AddUserMessage(m.Content)
		case conversation.RoleAssistant:
			convo.AddAssistantMessage(m.Content)
		}
	}
	return convo, nil
}

func (s *Service) saveConversation(ctx context.Context, convo *conversation.Conversation) error {
	return s.repo.Save(ctx, ports.Conversation{
		ID:       convo.ID(),
		Messages: toPortMessages(convo.Messages()),
	})
}

func buildPrompt(convo *conversation.Conversation) ports.InferencePrompt {
	return ports.InferencePrompt{
		Messages:  toPortMessages(convo.Messages()),
		MaxTokens: defaultMaxTokens,
	}
}

func toPortMessages(msgs []conversation.Message) []ports.Message {
	result := make([]ports.Message, len(msgs))
	for i, m := range msgs {
		result[i] = ports.Message{
			Role:    ports.MessageRole(m.Role()),
			Content: m.Content(),
		}
	}
	return result
}

// GetConversations returns all saved conversations.
func (s *Service) GetConversations(ctx context.Context) ([]ports.Conversation, error) {
	return s.repo.FindAll(ctx)
}

// NewConversation creates a new conversation and returns its ID.
func (s *Service) NewConversation(ctx context.Context) (string, error) {
	convo := conversation.New(generateConvoID())
	return convo.ID(), s.saveConversation(ctx, convo)
}

// DeleteConversation removes a conversation by ID.
func (s *Service) DeleteConversation(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

// StartVoiceCapture begins audio recording via the transcriber.
func (s *Service) StartVoiceCapture(ctx context.Context) error {
	return s.transcriber.StartRecording(ctx)
}

// StopVoiceCapture stops recording and returns the transcribed text.
func (s *Service) StopVoiceCapture(ctx context.Context) (string, error) {
	transcript, err := s.transcriber.StopRecording(ctx)
	if err != nil {
		return "", err
	}
	return transcript.Text, nil
}

func generateConvoID() string {
	return fmt.Sprintf("convo-%d", time.Now().UnixNano())
}

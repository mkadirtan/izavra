package ports

import "context"

// Inferencer runs on-device AI inference to generate responses.
type Inferencer interface {
	Infer(ctx context.Context, prompt InferencePrompt) (InferenceResult, error)
}

// InferencePrompt contains the input for AI inference.
type InferencePrompt struct {
	Messages  []Message
	MaxTokens int
}

// Message represents a single message in the conversation context.
type Message struct {
	Role    MessageRole
	Content string
}

type MessageRole string

const (
	RoleSystem    MessageRole = "system"
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
)

// InferenceResult contains the AI model's output.
type InferenceResult struct {
	Text         string
	TokensUsed   int
	FinishReason FinishReason
}

type FinishReason string

const (
	FinishReasonStop     FinishReason = "stop"
	FinishReasonLength   FinishReason = "length"
	FinishReasonToolCall FinishReason = "tool_call"
)

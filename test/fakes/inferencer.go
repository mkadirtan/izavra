package fakes

import (
	"context"
	"fmt"
	"strings"

	"github.com/mkadirtan/izavra/internal/ports"
)

// FakeInferencer returns a deterministic response based on the last user message.
type FakeInferencer struct {
	Response ports.InferenceResult
	Err      error
}

func NewFakeInferencer() *FakeInferencer {
	return &FakeInferencer{
		Response: ports.InferenceResult{
			Text:         "fake AI response",
			TokensUsed:   10,
			FinishReason: ports.FinishReasonStop,
		},
	}
}

func (f *FakeInferencer) Infer(ctx context.Context, prompt ports.InferencePrompt) (ports.InferenceResult, error) {
	if f.Err != nil {
		return ports.InferenceResult{}, f.Err
	}
	// Echo back a summary of the last user message for deterministic testing
	for i := len(prompt.Messages) - 1; i >= 0; i-- {
		if prompt.Messages[i].Role == ports.RoleUser {
			text := prompt.Messages[i].Content
			result := f.Response
			result.Text = fmt.Sprintf("Echo: %s", truncate(text, 50))
			return result, nil
		}
	}
	return f.Response, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return strings.TrimSpace(s[:maxLen]) + "..."
}

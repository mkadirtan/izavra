//go:build darwin

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/mkadirtan/izavra/internal/adapters/apple"
	"github.com/mkadirtan/izavra/internal/ports"
)

func TestFoundationModelsInference(t *testing.T) {
	inferencer := apple.NewInferencer()
	if !inferencer.IsAvailable() {
		t.Skip("foundation models unavailable on this machine (needs Apple Silicon, macOS 26+, Apple Intelligence enabled)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	result, err := inferencer.Infer(ctx, ports.InferencePrompt{
		Messages: []ports.Message{
			{Role: ports.RoleSystem, Content: "You are a terse assistant. Answer in one short sentence."},
			{Role: ports.RoleUser, Content: "Say hello."},
		},
		MaxTokens: 64,
	})
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	if result.Text == "" {
		t.Fatal("Infer returned empty text")
	}
	t.Logf("model response: %q", result.Text)
}

func TestFoundationModelsMultiTurn(t *testing.T) {
	inferencer := apple.NewInferencer()
	if !inferencer.IsAvailable() {
		t.Skip("foundation models unavailable on this machine")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	result, err := inferencer.Infer(ctx, ports.InferencePrompt{
		Messages: []ports.Message{
			{Role: ports.RoleUser, Content: "My name is Kadir."},
			{Role: ports.RoleAssistant, Content: "Nice to meet you, Kadir!"},
			{Role: ports.RoleUser, Content: "What is my name?"},
		},
		MaxTokens: 64,
	})
	if err != nil {
		t.Fatalf("Infer: %v", err)
	}
	t.Logf("model response: %q", result.Text)
}

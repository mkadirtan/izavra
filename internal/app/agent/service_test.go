package agent

import (
	"context"
	"errors"
	"testing"

	"github.com/mkadirtan/izavra/internal/ports"
	"github.com/mkadirtan/izavra/test/fakes"
)

func TestProcessTextInput(t *testing.T) {
	transcriber := fakes.NewFakeTranscriber()
	synthesizer := fakes.NewFakeSynthesizer()
	inferencer := fakes.NewFakeInferencer()
	repo := fakes.NewFakeConversationRepository()

	service := NewService(transcriber, synthesizer, inferencer, repo)

	response, err := service.ProcessTextInput(context.Background(), "test-convo", "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if response != "Echo: hello" {
		t.Fatalf("expected echo response, got %q", response)
	}
}

func TestProcessVoiceInput(t *testing.T) {
	transcriber := fakes.NewFakeTranscriber()
	transcriber.Transcript = ports.Transcript{
		Text:       "voice message",
		Confidence: 0.95,
		Language:   "en-US",
	}
	synthesizer := fakes.NewFakeSynthesizer()
	inferencer := fakes.NewFakeInferencer()
	repo := fakes.NewFakeConversationRepository()

	service := NewService(transcriber, synthesizer, inferencer, repo)

	response, err := service.ProcessVoiceInput(context.Background(), "test-convo", ports.AudioInput{
		Data:     []byte("fake-audio"),
		Format:   ports.AudioFormatPCM,
		Duration: 1.0,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if response != "Echo: voice message" {
		t.Fatalf("expected echo response, got %q", response)
	}
}

func TestProcessTextInput_PersistsConversation(t *testing.T) {
	transcriber := fakes.NewFakeTranscriber()
	synthesizer := fakes.NewFakeSynthesizer()
	inferencer := fakes.NewFakeInferencer()
	repo := fakes.NewFakeConversationRepository()

	service := NewService(transcriber, synthesizer, inferencer, repo)

	_, err := service.ProcessTextInput(context.Background(), "convo-1", "first message")
	if err != nil {
		t.Fatal(err)
	}

	// Verify conversation was saved
	convo, err := repo.FindByID(context.Background(), "convo-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(convo.Messages) != 2 {
		t.Fatalf("expected 2 messages (user + assistant), got %d", len(convo.Messages))
	}

	// Continue conversation
	_, err = service.ProcessTextInput(context.Background(), "convo-1", "second message")
	if err != nil {
		t.Fatal(err)
	}

	convo, err = repo.FindByID(context.Background(), "convo-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(convo.Messages) != 4 {
		t.Fatalf("expected 4 messages after second turn, got %d", len(convo.Messages))
	}
}

func TestVoiceCaptureFlow(t *testing.T) {
	transcriber := fakes.NewFakeTranscriber()
	transcriber.Transcript = ports.Transcript{
		Text:       "hello from the mic",
		Confidence: 0.9,
		Language:   "en-US",
	}
	service := NewService(transcriber, fakes.NewFakeSynthesizer(), fakes.NewFakeInferencer(), fakes.NewFakeConversationRepository())

	if err := service.StartVoiceCapture(context.Background()); err != nil {
		t.Fatalf("starting capture: %v", err)
	}
	if !transcriber.Recording {
		t.Fatal("expected transcriber to be recording after StartVoiceCapture")
	}

	text, err := service.StopVoiceCapture(context.Background())
	if err != nil {
		t.Fatalf("stopping capture: %v", err)
	}
	if text != "hello from the mic" {
		t.Fatalf("expected transcript text, got %q", text)
	}
	if transcriber.Recording {
		t.Fatal("expected transcriber to stop recording after StopVoiceCapture")
	}
}

func TestStartVoiceCapture_AlreadyRecording(t *testing.T) {
	transcriber := fakes.NewFakeTranscriber()
	service := NewService(transcriber, fakes.NewFakeSynthesizer(), fakes.NewFakeInferencer(), fakes.NewFakeConversationRepository())

	if err := service.StartVoiceCapture(context.Background()); err != nil {
		t.Fatalf("starting capture: %v", err)
	}
	if err := service.StartVoiceCapture(context.Background()); err == nil {
		t.Fatal("expected error when starting capture twice")
	}
}

func TestStopVoiceCapture_NotRecording(t *testing.T) {
	transcriber := fakes.NewFakeTranscriber()
	service := NewService(transcriber, fakes.NewFakeSynthesizer(), fakes.NewFakeInferencer(), fakes.NewFakeConversationRepository())

	if _, err := service.StopVoiceCapture(context.Background()); err == nil {
		t.Fatal("expected error when stopping without an active recording")
	}
}

func TestProcessVoiceInput_TranscriberError(t *testing.T) {
	transcriber := fakes.NewFakeTranscriber()
	transcriber.Err = errors.New("stt unavailable")
	service := NewService(transcriber, fakes.NewFakeSynthesizer(), fakes.NewFakeInferencer(), fakes.NewFakeConversationRepository())

	_, err := service.ProcessVoiceInput(context.Background(), "test-convo", ports.AudioInput{
		Data:   []byte("fake-audio"),
		Format: ports.AudioFormatPCM,
	})
	if err == nil {
		t.Fatal("expected error when transcription fails")
	}
}

func TestProcessTextInput_SynthesizerError(t *testing.T) {
	transcriber := fakes.NewFakeTranscriber()
	synthesizer := fakes.NewFakeSynthesizer()
	synthesizer.Err = errors.New("tts failed")
	inferencer := fakes.NewFakeInferencer()
	repo := fakes.NewFakeConversationRepository()

	service := NewService(transcriber, synthesizer, inferencer, repo)

	// TTS is a secondary output: the turn must still succeed and persist.
	response, err := service.ProcessTextInput(context.Background(), "test-convo", "hello")
	if err != nil {
		t.Fatalf("expected TTS failure to be non-fatal, got error: %v", err)
	}
	if response != "Echo: hello" {
		t.Fatalf("expected response despite TTS failure, got %q", response)
	}

	convo, err := repo.FindByID(context.Background(), "test-convo")
	if err != nil {
		t.Fatalf("expected conversation to be saved despite TTS failure: %v", err)
	}
	if len(convo.Messages) != 2 {
		t.Fatalf("expected 2 messages saved, got %d", len(convo.Messages))
	}
}

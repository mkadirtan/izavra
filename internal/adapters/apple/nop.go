//go:build !darwin

package apple

import (
	"context"
	"errors"
	"runtime"

	"github.com/mkadirtan/izavra/internal/ports"
)

// Transcriber is a stub for non-macOS platforms.
type Transcriber struct{}

func NewTranscriber() *Transcriber {
	return &Transcriber{}
}

func (t *Transcriber) StartRecording(ctx context.Context) error {
	return errors.New("audio recording requires macOS")
}

func (t *Transcriber) StopRecording(ctx context.Context) (ports.Transcript, error) {
	return ports.Transcript{}, errors.New("audio recording requires macOS")
}

func (t *Transcriber) Transcribe(ctx context.Context, audio ports.AudioInput) (ports.Transcript, error) {
	return ports.Transcript{}, errors.New("speech transcription requires macOS")
}

// Synthesizer is a stub for non-macOS platforms.
type Synthesizer struct{}

func NewSynthesizer() *Synthesizer {
	return &Synthesizer{}
}

func (s *Synthesizer) Synthesize(ctx context.Context, text string, opts ports.SynthesisOptions) (ports.AudioOutput, error) {
	return ports.AudioOutput{}, errors.New("text-to-speech requires macOS")
}

// Inferencer is a stub for non-macOS platforms.
type Inferencer struct{}

func NewInferencer() *Inferencer {
	return &Inferencer{}
}

func (i *Inferencer) Infer(ctx context.Context, prompt ports.InferencePrompt) (ports.InferenceResult, error) {
	return ports.InferenceResult{}, errors.New("on-device AI inference requires macOS")
}

func (i *Inferencer) IsAvailable() bool {
	return runtime.GOARCH == "arm64"
}

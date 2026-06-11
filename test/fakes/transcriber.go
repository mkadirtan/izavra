package fakes

import (
	"context"
	"errors"

	"github.com/mkadirtan/izavra/internal/ports"
)

// FakeTranscriber returns a fixed transcript for testing.
type FakeTranscriber struct {
	Transcript ports.Transcript
	Err        error
	Recording  bool
}

func NewFakeTranscriber() *FakeTranscriber {
	return &FakeTranscriber{
		Transcript: ports.Transcript{
			Text:       "fake transcription",
			Confidence: 1.0,
			Language:   "en-US",
		},
	}
}

func (f *FakeTranscriber) StartRecording(ctx context.Context) error {
	if f.Err != nil {
		return f.Err
	}
	if f.Recording {
		return errors.New("already recording")
	}
	f.Recording = true
	return nil
}

func (f *FakeTranscriber) StopRecording(ctx context.Context) (ports.Transcript, error) {
	if !f.Recording {
		return ports.Transcript{}, errors.New("not recording")
	}
	f.Recording = false
	if f.Err != nil {
		return ports.Transcript{}, f.Err
	}
	return f.Transcript, nil
}

func (f *FakeTranscriber) Transcribe(ctx context.Context, audio ports.AudioInput) (ports.Transcript, error) {
	if f.Err != nil {
		return ports.Transcript{}, f.Err
	}
	return f.Transcript, nil
}

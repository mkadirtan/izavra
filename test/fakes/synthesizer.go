package fakes

import (
	"context"

	"github.com/mkadirtan/izavra/internal/ports"
)

// FakeSynthesizer returns a fixed audio output for testing.
type FakeSynthesizer struct {
	Output ports.AudioOutput
	Err    error
}

func NewFakeSynthesizer() *FakeSynthesizer {
	return &FakeSynthesizer{
		Output: ports.AudioOutput{
			Data:     []byte("fake-audio"),
			Format:   ports.AudioFormatPCM,
			Duration: 1.0,
		},
	}
}

func (f *FakeSynthesizer) Synthesize(ctx context.Context, text string, opts ports.SynthesisOptions) (ports.AudioOutput, error) {
	if f.Err != nil {
		return ports.AudioOutput{}, f.Err
	}
	return f.Output, nil
}

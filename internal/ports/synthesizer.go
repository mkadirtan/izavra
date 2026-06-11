package ports

import "context"

// Synthesizer converts text to speech output.
type Synthesizer interface {
	Synthesize(ctx context.Context, text string, opts SynthesisOptions) (AudioOutput, error)
}

// SynthesisOptions configures text-to-speech behavior.
type SynthesisOptions struct {
	Voice Voice
	Rate  float64 // words per minute
	Pitch float64 // relative pitch adjustment
}

// AudioOutput represents synthesized speech audio.
type AudioOutput struct {
	Data     []byte
	Format   AudioFormat
	Duration float64 // seconds
}

// Voice represents a TTS voice identifier.
type Voice struct {
	ID       string
	Language string
	Name     string
}

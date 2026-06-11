package ports

import "context"

// Transcriber converts audio input to text using speech-to-text.
type Transcriber interface {
	// StartRecording begins capturing audio from the microphone.
	// It requests microphone permission if not already granted.
	StartRecording(ctx context.Context) error

	// StopRecording ends capture and returns the transcribed text.
	// It stops recording and performs speech-to-text in one operation.
	StopRecording(ctx context.Context) (Transcript, error)

	// Transcribe converts audio data to text.
	Transcribe(ctx context.Context, audio AudioInput) (Transcript, error)
}

// AudioInput represents audio data to be transcribed.
type AudioInput struct {
	Data     []byte
	Format   AudioFormat
	Duration float64 // seconds
}

// Transcript is the result of speech-to-text transcription.
type Transcript struct {
	Text       string
	Confidence float64
	Language   string
}

type AudioFormat string

const (
	AudioFormatPCM AudioFormat = "pcm"
	AudioFormatWAV AudioFormat = "wav"
	AudioFormatAAC AudioFormat = "aac"
)

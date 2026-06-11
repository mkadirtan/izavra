//go:build darwin

package apple

/*
#cgo LDFLAGS: -framework AVFAudio -framework AVFoundation -framework Speech -framework Foundation
#cgo LDFLAGS: ${SRCDIR}/libbridge.a -L/usr/lib/swift
#include "bridge.h"
#include <stdlib.h>
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/mkadirtan/izavra/internal/ports"
)

// transcriptionLocale is the locale passed to SFSpeechRecognizer.
const transcriptionLocale = "en-US"

type Transcriber struct {
	mu          sync.Mutex
	isRecording bool
	outputPath  string
}

func NewTranscriber() *Transcriber {
	return &Transcriber{}
}

func (t *Transcriber) StartRecording(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.isRecording {
		return errors.New("already recording")
	}

	if C.request_microphone_permission() != 1 {
		return errors.New("microphone permission denied - please grant access in System Settings")
	}
	if C.request_speech_permission() != 1 {
		return errors.New("speech recognition permission denied - please grant access in System Settings")
	}

	outputPath := filepath.Join(os.TempDir(), fmt.Sprintf("izavra-recording-%d.aac", time.Now().UnixNano()))

	cPath := C.CString(outputPath)
	defer C.free(unsafe.Pointer(cPath))

	if C.audio_start_recording(cPath) == 0 {
		return errors.New("failed to start audio recording")
	}

	t.isRecording = true
	t.outputPath = outputPath
	return nil
}

func (t *Transcriber) StopRecording(ctx context.Context) (ports.Transcript, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.isRecording {
		return ports.Transcript{}, errors.New("not recording")
	}

	outputPath := t.outputPath
	t.isRecording = false
	t.outputPath = ""
	defer os.Remove(outputPath)

	if C.audio_stop_recording() == 0 {
		return ports.Transcript{}, errors.New("failed to stop audio recording")
	}

	return transcribeFile(outputPath)
}

func (t *Transcriber) Transcribe(ctx context.Context, audio ports.AudioInput) (ports.Transcript, error) {
	if len(audio.Data) == 0 {
		return ports.Transcript{}, errors.New("empty audio data")
	}

	// SFSpeechRecognizer reads from a file, so stage the audio in a temp file.
	outputPath := filepath.Join(os.TempDir(), fmt.Sprintf("izavra-transcribe-%d.wav", time.Now().UnixNano()))
	if err := os.WriteFile(outputPath, audio.Data, 0o644); err != nil {
		return ports.Transcript{}, fmt.Errorf("writing temp audio file: %w", err)
	}
	defer os.Remove(outputPath)

	return transcribeFile(outputPath)
}

// transcribeFile runs Speech-framework recognition on an audio file.
func transcribeFile(path string) (ports.Transcript, error) {
	cPath := C.CString(path)
	cLang := C.CString(transcriptionLocale)
	defer C.free(unsafe.Pointer(cPath))
	defer C.free(unsafe.Pointer(cLang))

	var cText *C.char
	var cConfidence C.float
	if C.speech_transcribe(cPath, cLang, &cText, &cConfidence) == 0 || cText == nil {
		return ports.Transcript{}, errors.New("speech transcription failed")
	}
	defer C.free(unsafe.Pointer(cText))

	return ports.Transcript{
		Text:       C.GoString(cText),
		Confidence: float64(cConfidence),
		Language:   transcriptionLocale,
	}, nil
}

// Synthesizer uses macOS AVSpeechSynthesizer for text-to-speech.
type Synthesizer struct{}

func NewSynthesizer() *Synthesizer {
	return &Synthesizer{}
}

func (s *Synthesizer) Synthesize(ctx context.Context, text string, opts ports.SynthesisOptions) (ports.AudioOutput, error) {
	if text == "" {
		return ports.AudioOutput{}, errors.New("empty text")
	}

	cText := C.CString(text)
	defer C.free(unsafe.Pointer(cText))

	result := C.tts_speak(cText, nil)
	if result == 0 {
		return ports.AudioOutput{}, errors.New("TTS failed")
	}

	return ports.AudioOutput{Format: ports.AudioFormatPCM}, nil
}

// Inferencer uses Apple Foundation Models for on-device AI.
type Inferencer struct{}

func NewInferencer() *Inferencer {
	return &Inferencer{}
}

func (i *Inferencer) Infer(ctx context.Context, prompt ports.InferencePrompt) (ports.InferenceResult, error) {
	instructions, userPrompt := flattenPrompt(prompt.Messages)
	if userPrompt == "" {
		return ports.InferenceResult{}, errors.New("empty prompt")
	}

	cInstructions := C.CString(instructions)
	cPrompt := C.CString(userPrompt)
	defer C.free(unsafe.Pointer(cInstructions))
	defer C.free(unsafe.Pointer(cPrompt))

	var cText, cErr *C.char
	ret := C.foundation_infer(cInstructions, cPrompt, C.int(prompt.MaxTokens), &cText, &cErr)
	if cText != nil {
		defer C.free(unsafe.Pointer(cText))
	}
	if cErr != nil {
		defer C.free(unsafe.Pointer(cErr))
	}

	if ret == 0 {
		msg := "foundation models inference failed"
		if cErr != nil {
			msg = C.GoString(cErr)
		}
		return ports.InferenceResult{}, errors.New(msg)
	}

	return ports.InferenceResult{
		Text:         C.GoString(cText),
		FinishReason: ports.FinishReasonStop,
	}, nil
}

// flattenPrompt splits messages into session instructions (system messages)
// and a single prompt string. Each Infer call starts a fresh
// LanguageModelSession, so prior turns are inlined into the prompt as a
// transcript rather than replayed through session state.
func flattenPrompt(messages []ports.Message) (instructions, prompt string) {
	var ins strings.Builder
	var convo []ports.Message
	for _, m := range messages {
		if m.Role == ports.RoleSystem {
			if ins.Len() > 0 {
				ins.WriteString("\n")
			}
			ins.WriteString(m.Content)
			continue
		}
		convo = append(convo, m)
	}

	if len(convo) == 1 && convo[0].Role == ports.RoleUser {
		return ins.String(), convo[0].Content
	}

	var b strings.Builder
	for _, m := range convo {
		switch m.Role {
		case ports.RoleUser:
			b.WriteString("User: ")
		case ports.RoleAssistant:
			b.WriteString("Assistant: ")
		}
		b.WriteString(m.Content)
		b.WriteString("\n")
	}
	b.WriteString("Assistant:")
	return ins.String(), b.String()
}

func (i *Inferencer) IsAvailable() bool {
	return int(C.foundation_is_available()) == 1
}

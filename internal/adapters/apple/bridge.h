// bridge.h - C prototypes for the Swift bridge (bridge.swift, foundation.swift).
//
// All symbols are implemented in Swift and exported with C linkage via
// @_cdecl, compiled into libbridge.a by the Makefile. Strings returned
// through out-parameters are strdup'd and must be released with free().
#ifndef BRIDGE_H
#define BRIDGE_H

#ifdef __cplusplus
extern "C" {
#endif

// Audio recording using AVAudioRecorder
int audio_start_recording(const char* file_path);
int audio_stop_recording(void);

// Speech recognition. On success out_text is set (malloc'd, caller frees)
// and out_confidence carries a rough confidence estimate.
int speech_transcribe(const char* audio_path, const char* language, char** out_text, float* out_confidence);

// Request microphone permission
int request_microphone_permission(void);

// Request speech recognition permission
int request_speech_permission(void);

// Text-to-speech
int tts_speak(const char* text, const char* voiceName);

// Foundation Models inference — implemented in foundation.swift (the
// framework is Swift-only). On success out_text is set; on failure
// out_error carries a human-readable reason. Both are malloc'd and must
// be released with free().
int foundation_is_available(void);
int foundation_infer(const char* instructions, const char* prompt, int max_tokens, char** out_text, char** out_error);

#ifdef __cplusplus
}
#endif

#endif // BRIDGE_H

# Izavra

A voice-powered AI assistant for macOS that runs entirely on your device. Hold the mic button, speak, and get a spoken answer — no cloud services, no API keys, nothing leaves your Mac.

Izavra is a native desktop app built with Go and [Wails v3](https://v3.wails.io), using Apple's frameworks directly:

- **Speech-to-text** — Speech framework (`SFSpeechRecognizer`)
- **AI inference** — Apple Intelligence on-device Foundation Models
- **Text-to-speech** — `AVSpeechSynthesizer`
- **Audio capture** — AVFoundation

A collapsible debug panel shows the full pipeline (transcripts, prompts, errors) as it happens.

## Requirements

**To run:**

- macOS 15 or later
- For AI responses: Apple Silicon, macOS 26+, and Apple Intelligence enabled (the app runs without it, but inference requests will report that the model is unavailable)

**To build:**

- Go 1.26+
- Xcode 26+ or Command Line Tools 26+ (the SDK must ship the FoundationModels framework)

## Building

All builds go through the Makefile — it embeds the Info.plist that macOS requires before granting microphone and speech-recognition access. A binary built with plain `go build` or `go run` is killed by macOS (SIGABRT) on the first permission request.

```bash
make app    # assemble dist/Izavra.app (ad-hoc signed)
make run    # build the .app bundle and launch it
make build  # dev binary in bin/ with the plist embedded
make test   # domain + app tests (no macOS APIs needed)
make help   # all targets
```

The first launch prompts for microphone and speech-recognition permissions.

## Architecture

Clean architecture with dependencies pointing inward — see [CLAUDE.md](CLAUDE.md) for the full layer rules.

```
cmd/izavra/            entrypoint, wires everything together
internal/domain/       pure business logic (Conversation aggregate)
internal/ports/        interfaces the app layer depends on
internal/app/agent/    the voice → AI → voice orchestration loop
internal/adapters/     implementations: Apple SDKs, in-memory storage, Wails bindings
frontend/              thin HTML/JS UI rendered in the native webview
```

The Apple SDK integration is a set of Swift shims (`internal/adapters/apple/*.swift`) exporting plain C symbols via `@_cdecl`, statically linked into the Go binary through CGO. FoundationModels is Swift-only, so this avoids Objective-C entirely.

The only external Go dependency is Wails itself; everything else is the standard library.

## Testing

```bash
make test             # domain + app tests, using fakes (no mocks)
make test-domain      # domain tests with coverage
make test-integration # exercises real macOS APIs — needs hardware + permissions
```

## License

Copyright © 2026 Muhammed Kadir Tan. All rights reserved.

The source is available for reading and reference. No license is granted for reuse, modification, or redistribution.

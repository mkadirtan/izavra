# Izavra

macOS desktop agent application built with Go + Wails v3. Provides voice-to-text input, on-device AI inference, text-to-speech output, and a transparent debug view into AI reasoning.

## Tech Stack

- **Language:** Go 1.26+
- **UI Framework:** wailsapp/wails/v3 (the only external dependency)
- **Platform:** macOS (Apple SDKs via Swift `@_cdecl` shims + CGO)
- **Apple SDKs:** AVFoundation (audio capture), Speech framework (STT), AVSpeechSynthesizer (TTS), Apple Intelligence / on-device Foundation Models
- **Frontend:** HTML/CSS/JS rendered in native webview
- **Standard library preferred:** Use `log/slog`, `net/http`, `encoding/json`, `sync`, `context`, `fmt`, `errors`, etc. over third-party packages. Do not introduce new dependencies without strong justification.

## Architecture

This project follows **Clean Architecture** with **Domain-Driven Design** influences. Dependencies always point inward — from infrastructure toward domain.

```
izavra/
├── cmd/izavra/          # Application entrypoint (main.go)
├── internal/
│   ├── app/             # Application layer — use cases / orchestrators
│   │   └── agent/       # Agent orchestration logic
│   ├── domain/          # Domain layer — pure business logic, zero external deps
│   │   └── conversation/ # Conversation aggregate root
│   ├── ports/           # Ports — interfaces the domain exposes
│   │   ├── transcriber.go
│   │   ├── synthesizer.go
│   │   └── inferencer.go
│   └── adapters/        # Adapters — implementations of domain ports
│       ├── apple/       # Apple SDK adapters (AVFoundation, Speech, TTS, Foundation Models)
│       ├── memory/      # Conversation persistence adapter
│       └── wails/       # Wails bindings (UI adapter)
├── frontend/            # Wails frontend assets (HTML, CSS, JS)
│   ├── bindings/        # Generated JS bindings (make bindings — do not edit)
│   ├── src/             # main.js + styles/
│   └── index.html
├── test/                # Integration / acceptance tests
│   ├── fakes/           # Fake implementations of domain ports
│   └── integration/
└── .claude/
    └── skills/          # Agent skill definitions
```

### Layer rules

| Layer | May depend on | May NOT depend on |
|-------|--------------|-------------------|
| Domain | Nothing | app, adapters, wails, any SDK |
| Ports | Domain | Adapters, app |
| App | Domain, Ports | Adapters |
| Adapters | Ports, Domain (read-only) | Other adapters |
| Frontend | Wails bindings only | Domain, app, adapters directly |

### Key patterns

- **Ports & Adapters:** `internal/ports` defines the interfaces and the plain structs that cross them (`Transcript`, `AudioInput`, `InferenceResult`); adapters implement them for specific SDKs/frameworks.
- **Aggregate roots:** `Conversation` is the primary aggregate. All state mutations flow through it.
- **Value objects:** Inside the domain, prefer value objects (e.g., `conversation.Message`) over primitives.
- **Application services:** The `app/` layer orchestrates domain objects and ports (`agent.Service`). Keep orchestration there — adapters stay thin.

## Testing Philosophy

- **Test business logic only.** Domain layer tests are mandatory. App-layer orchestrator tests are recommended. Adapter tests are optional.
- **No mocks.** Use **fakes** from `test/fakes/` instead. Fakes are simple, working implementations that behave realistically without touching real infrastructure.
- **Integration tests** in `test/integration/` may use real macOS APIs when run on macOS hardware. Mark them with `//go:build darwin` build tags.
- **No test files for getters/setters, trivial wrappers, or framework glue.**
- Test files live alongside the code they test (Go convention: `_test.go` in same package).

## Code Style

- **Minimal dependencies.** The only allowed external dependency is `wailsapp/wails/v3`. Everything else must use Go's standard library (`log/slog`, `net/http`, `encoding/json`, `sync`, `context`, `fmt`, `errors`, `os`, `time`, etc.). Do not add a third-party package when the stdlib can do the job, even if it takes a few more lines. If a new dependency seems necessary, justify it first.
- Standard `gofmt` formatting. Run `goimports` before committing.
- Comments are welcome when they explain **why** (constraints, invariants, workarounds). Do not comment **what** — code should be self-documenting.
- No generated comments (IDE boilerplate, "Auto-generated" headers).
- Error handling: wrap errors with context using `fmt.Errorf("doing X: %w", err)`. Do not silently swallow errors.
- Naming: Go conventions — short variable names in narrow scopes, descriptive names in wide scopes. Acronyms are uppercase (`STT`, not `Stt`; `TTS`, not `Tts`).

## Apple SDK Integration Notes

- AVFoundation audio capture and Speech framework transcription require macOS permissions. The app must request microphone access via `Info.plist` `NSMicrophoneUsageDescription`.
- On-device AI (Apple Foundation Models) is available on Apple Silicon macOS 26+. Graceful fallback required for older hardware.
- All Apple SDK access goes through Swift shims (`internal/adapters/apple/*.swift`) that export plain C symbols via `@_cdecl`. The Makefile compiles them into a static library (`libbridge.a`) that `sdk.go` links via CGO. Do not write Objective-C; extend the Swift shims instead.

## Wails v3 Conventions

- Frontend communicates with Go backend via Wails bindings — Go structs annotated with wails binding tags are auto-exposed to JS.
- Keep the frontend thin: it renders state and forwards user actions. All logic stays in Go.
- Use the Wails v3 application lifecycle hooks (`OnStartup`, `OnShutdown`) for resource management.

## Commands

All builds go through the Makefile. Never launch the app via `go run`, plain `go build`, or `wails3 dev` — a bare binary without an embedded Info.plist is killed by macOS TCC (SIGABRT) on the first microphone/speech permission request.

```bash
# Build dev binary (embeds build/darwin/Info.dev.plist into __TEXT,__info_plist)
make build

# Build the .app bundle and launch it
make run

# Regenerate frontend JS bindings (after changing exported Go binding methods)
make bindings

# Assemble distributable .app bundle (dist/Izavra.app, ad-hoc signed)
make app

# Run tests (domain + app + fakes)
make test

# Domain tests with coverage
make test-domain

# Integration tests (macOS hardware + permissions required)
make test-integration

# Format
make fmt
```

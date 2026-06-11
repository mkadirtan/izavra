---
name: wails-build
description: Build the Izavra macOS application
---

Build the dev binary (Info.plist embedded, TCC-safe):

```bash
make build
```

Output: `bin/izavra`.

Build the distributable `.app` bundle (uses `build/darwin/Info.plist`, ad-hoc signed):

```bash
make app
```

Output: `dist/Izavra.app`.

**Never build the app with plain `go build` / `go run`** — without the Info.plist (embedded section for bare binaries, bundle plist for `.app`), macOS aborts the process on the first microphone/speech permission request.

If building fails:

1. Run `make vet` to catch Go-level issues first
2. Check that all Wails bindings are valid (Go structs with proper tags)
3. Verify `build/darwin/Info.plist` and `Info.dev.plist` still include `NSMicrophoneUsageDescription` and `NSSpeechRecognitionUsageDescription`
4. Ensure frontend assets in `frontend/` are present (they are embedded via `go:embed`)

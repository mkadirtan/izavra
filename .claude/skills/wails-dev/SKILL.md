---
name: wails-dev
description: Run the Izavra application in development mode
---

Build and run the app for development:

```bash
make run
```

This builds `bin/izavra` with the dev Info.plist (`build/darwin/Info.dev.plist`) embedded as a `__TEXT,__info_plist` section, then runs it.

**Do NOT use `wails3 dev`, `go run`, or plain `go build` to launch the app.** Those produce a bare binary without the embedded Info.plist, and macOS TCC kills the process with SIGABRT ("Abort trap: 6") the moment it requests microphone or speech-recognition access — i.e., as soon as the record button is pressed.

When running, check the console output for binding errors or missing permissions. The first run prompts for microphone and speech-recognition access; if a prompt was previously denied, reset with:

```bash
tccutil reset Microphone com.mkadirtan.Izavra
tccutil reset SpeechRecognition com.mkadirtan.Izavra
```

package main

import (
	"log/slog"
	"os"

	"github.com/mkadirtan/izavra/frontend"
	"github.com/mkadirtan/izavra/internal/adapters/apple"
	"github.com/mkadirtan/izavra/internal/adapters/memory"
	wailsadapter "github.com/mkadirtan/izavra/internal/adapters/wails"
	"github.com/mkadirtan/izavra/internal/app/agent"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func main() {
	// Adapters
	transcriber := apple.NewTranscriber()
	synthesizer := apple.NewSynthesizer()
	inferencer := apple.NewInferencer()
	repo := memory.NewConversationRepository()

	// Application layer
	agentService := agent.NewService(transcriber, synthesizer, inferencer, repo)

	// Wails bindings
	bindings := wailsadapter.NewBindings(agentService)

	app := application.New(application.Options{
		Name:        "Izavra",
		Description: "Voice-powered AI agent",
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(frontend.Assets),
		},
		Services: []application.Service{
			application.NewService(bindings),
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Izavra",
		Width:  480,
		Height: 720,
	})

	if err := app.Run(); err != nil {
		slog.Error("application exited", "error", err)
		os.Exit(1)
	}
}

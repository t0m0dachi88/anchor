package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"

	"changeme/internal/app"
	"changeme/internal/capture"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// Register strongly typed events so the frontend updates immediately when
	// capture eligibility, Num Lock state, or intercepted numpad keys change.
	application.RegisterEvent[app.AppState](app.EventStateChanged)
	application.RegisterEvent[capture.DetectedKeyEvent](app.EventKeyDetected)
}

func main() {
	anchorService, err := app.NewAnchorService(app.Options{})
	if err != nil {
		log.Fatalf("initialize Anchor service: %v", err)
	}

	wailsApp := application.New(application.Options{
		Name:        "Anchor",
		Description: "Your keyboard. Your control.",
		Services: []application.Service{
			application.NewService(anchorService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Anchor",
		Width:            1120,
		Height:           740,
		MinWidth:         880,
		MinHeight:        620,
		BackgroundColour: application.NewRGB(17, 19, 21),
		URL:              "/",
	})

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}

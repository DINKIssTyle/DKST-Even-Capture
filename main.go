package main

import (
	"embed"
	"log"

	"github.com/dinkisstyle/dkst-even-capture/internal/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := application.New(application.Options{
		Name:        "DKST Even Capture",
		Description: "EvenHub simulator and transparent video recorder",
		Services:    []application.Service{application.NewService(&desktop.Service{})},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "capture", Title: "DKST Even Capture", Width: 1100, Height: 740, MinWidth: 790, MinHeight: 590,
		BackgroundColour: application.NewRGB(20, 19, 17), URL: "/",
		Mac: application.MacWindow{Appearance: application.NSAppearanceNameDarkAqua},
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

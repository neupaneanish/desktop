package main

import (
	"embed"
	"log"
	"os"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	width  = 1000
	height = 618
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	appName := os.Getenv("APP_NAME")
	apiURL := os.Getenv("API_URL")
	if strings.TrimSpace(apiURL) == "" {
		log.Fatalf("API_URL is required")
	}
	app := application.New(application.Options{
		Name:        appName,
		Description: "A demo of using raw HTML & CSS",
		Services:    []application.Service{},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     appName,
		Width:     width,
		MinWidth:  width,
		Height:    height,
		MinHeight: height,
		Mac: application.MacWindow{
			Backdrop: application.MacBackdropTranslucent,
			TitleBar: application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})

	err := app.Run()

	if err != nil {
		log.Fatal(err)
	}
}

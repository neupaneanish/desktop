package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
	"neupaneanish.com.np/desktop/internal/token"
	"neupaneanish.com.np/desktop/internal/transport"
)

const (
	width  = 1280
	height = 720
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	appName := os.Getenv("APP_NAME")
	app := application.New(application.Options{
		Name:        appName,
		Description: "A Desktop App",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	ctx := app.Context()

	tokenManager := token.New(ctx, appName)

	client, clientErr := transport.NewTransport(ctx, tokenManager)
	if clientErr != nil {
		app.Logger.Error("failed to initialize transport:", "error", clientErr)
		os.Exit(1)
	}

	app.RegisterService(application.NewService(client.ExternalAuth))
	app.RegisterService(application.NewService(client.GatewayAuth))

	app.OnShutdown(func() {
		if client != nil {
			_ = client.Close()
		}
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

	go func() {
		app.Event.Emit("authenticated", tokenManager.IsAuthenticated)
		app.Event.Emit("session", tokenManager.SessionExpired)
	}()

	err := app.Run()
	if err != nil {
		app.Logger.Error("App run", "error", err)
		os.Exit(1)
	}
}

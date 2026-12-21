package main

import (
	"embed"
	"log"

	"github.com/Hocchi01/gitdiff/internal/fontcatalog"
	"github.com/Hocchi01/gitdiff/internal/gitreader"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

type Picker struct{}

func (*Picker) Choose() (string, error) {
	path, err := application.Get().Dialog.OpenFile().SetTitle("选择 Git 仓库").
		CanChooseFiles(false).CanChooseDirectories(true).PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	return gitreader.Root(path)
}

func (*Picker) Fonts() []string {
	return fontcatalog.Installed()
}

func main() {
	app := application.New(application.Options{
		Name:        "GitDiff",
		Description: "Git history and diff reader",
		Services: []application.Service{
			application.NewService(&Picker{}),
			application.NewService(&gitreader.Reader{}),
		},
		Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:    application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "GitDiff", Width: 1380, Height: 870, MinWidth: 920, MinHeight: 580,
		BackgroundColour: application.NewRGB(20, 23, 29), URL: "/",
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

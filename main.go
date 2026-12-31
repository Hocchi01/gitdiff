package main

import (
	"embed"
	"log"

	"github.com/Hocchi01/gitdiff/internal/appupdate"
	"github.com/Hocchi01/gitdiff/internal/fontcatalog"
	"github.com/Hocchi01/gitdiff/internal/gitreader"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

type Picker struct{}

func (*Picker) Choose() (string, error) {
	path, err := application.Get().Dialog.OpenFile().SetTitle("选择目录").
		CanChooseFiles(false).CanChooseDirectories(true).PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	return gitreader.Root(path)
}

func (*Picker) Fonts() []string {
	return fontcatalog.Installed()
}

func (*Picker) OpenFile(dir, rel string) error {
	path, err := gitreader.FileForOpen(dir, rel)
	if err != nil {
		return err
	}
	return application.Get().Browser.OpenFile(path)
}

func main() {
	updateService := &appupdate.Service{}
	app := application.New(application.Options{
		Name:        "GitDiff",
		Description: "Git history and diff reader",
		Services: []application.Service{
			application.NewService(&Picker{}),
			application.NewService(&gitreader.Reader{}),
			application.NewService(updateService),
		},
		Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:    application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	if err := updateService.Configure(app); err != nil {
		log.Fatal(err)
	}
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "GitDiff", Width: 1380, Height: 870, MinWidth: 920, MinHeight: 580,
		BackgroundColour: application.NewRGB(20, 23, 29), URL: "/",
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

//go:build windows

package main

import (
	"context"
	"embed"
	"io/fs"
	"log"

	"github.com/joseluisald/verman/internal/application"
	"github.com/joseluisald/verman/internal/desktop"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS
var Version = "dev"

type App struct {
	ctx     context.Context
	service *desktop.Service
}

func (a *App) startup(ctx context.Context)         { a.ctx = ctx; a.service = desktop.New(ctx) }
func (a *App) Snapshot() (desktop.Snapshot, error) { return a.service.Snapshot() }
func (a *App) Catalog(lang string, history, refresh, offline bool) (desktop.Catalog, error) {
	return a.service.Catalog(lang, history, refresh, offline)
}
func (a *App) Start(request desktop.Request) (string, error) { return a.service.Start(request) }
func (a *App) Operations() []desktop.Operation               { return a.service.Operations() }
func (a *App) Cancel(id string) error                        { return a.service.Cancel(id) }
func (a *App) Updates(offline bool) ([]application.UpdateStatus, error) {
	return a.service.Updates(offline)
}
func (a *App) Which(command string) (application.CommandResolution, error) {
	return a.service.Which(command)
}
func (a *App) ExportEnvironment() (bool, error) {
	manifest, err := application.Export()
	if err != nil {
		return false, err
	}
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title: "Exportar ambiente do Verman", DefaultFilename: "verman-environment.json",
		Filters: []wruntime.FileFilter{{DisplayName: "Ambiente Verman (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return false, err
	}
	return true, application.WriteManifest(a.ctx, path, manifest)
}
func (a *App) PreviewImport() (*application.ImportPlan, error) {
	path, err := wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   "Abrir ambiente do Verman",
		Filters: []wruntime.FileFilter{{DisplayName: "Ambiente Verman (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return nil, err
	}
	manifest, err := application.ReadManifest(path)
	if err != nil {
		return nil, err
	}
	plan, err := application.PreviewImport(manifest)
	return &plan, err
}
func main() {
	files, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}
	app := &App{}
	err = wails.Run(&options.App{Title: "Verman", Width: 1280, Height: 850, MinWidth: 940, MinHeight: 680,
		BackgroundColour: &options.RGBA{R: 248, G: 249, B: 251, A: 255},
		AssetServer:      &assetserver.Options{Assets: files}, OnStartup: app.startup,
		OnShutdown: func(context.Context) { app.service.Close() },
		OnBeforeClose: func(ctx context.Context) bool {
			if app.service.Busy() {
				wruntime.MessageDialog(ctx, wruntime.MessageDialogOptions{Type: wruntime.InfoDialog, Title: "Operação em andamento", Message: "Cancele ou aguarde a operação antes de fechar o Verman."})
				return true
			}
			return false
		},
		Windows: &windows.Options{WebviewIsTransparent: false, WindowIsTranslucent: false}, Bind: []interface{}{app}})
	if err != nil {
		log.Fatal(err)
	}
}

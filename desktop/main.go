//go:build windows

package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net"
	"sync"
	"time"

	"github.com/joseluisald/verman/internal/application"
	"github.com/joseluisald/verman/internal/certificates"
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
	ctx        context.Context
	service    *desktop.Service
	iisSitesMu sync.RWMutex
	iisSites   []certificates.Site
}

func (a *App) startup(ctx context.Context)         { a.ctx = ctx; a.service = desktop.New(ctx) }
func (a *App) Snapshot() (desktop.Snapshot, error) { return a.service.Snapshot() }
func (a *App) Catalog(lang string, history, refresh, offline bool) (desktop.Catalog, error) {
	return a.service.Catalog(lang, history, refresh, offline)
}
func (a *App) Start(request desktop.Request) (string, error) {
	if request.Action == "certificate" && request.Certificate != nil {
		action := request.Certificate
		if action.Action == "export" {
			filter := []wruntime.FileFilter{{DisplayName: "Certificado PKCS#12 (*.pfx, *.p12)", Pattern: "*.pfx;*.p12"}}
			path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{Title: "Exportar certificado local", DefaultFilename: "certificado-local.pfx", Filters: filter})
			if err != nil || path == "" {
				return "", err
			}
			action.File = path
		}
	}
	return a.service.Start(request)
}

func (a *App) CertificateInventory() (certificates.Inventory, error) {
	inventory, err := certificates.Read(a.ctx)
	if err == nil && inventory.IISStatus != "" {
		a.iisSitesMu.RLock()
		inventory.Sites = a.iisSites
		a.iisSitesMu.RUnlock()
	}
	return inventory, err
}
func (a *App) CertificateInventoryElevated() (certificates.Inventory, error) {
	inventory, err := certificates.ReadElevated(a.ctx)
	if err == nil && inventory.IISStatus == "" {
		a.iisSitesMu.Lock()
		a.iisSites = inventory.Sites
		a.iisSitesMu.Unlock()
	}
	return inventory, err
}
func (a *App) OpenLocalHTTPS(host string) error {
	request, err := certificates.Normalize(certificates.Request{Action: "local", Host: host})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(a.ctx, 3*time.Second)
	defer cancel()
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, request.Host)
	if err != nil || len(addresses) == 0 {
		return fmt.Errorf("não foi possível resolver %s no Windows", request.Host)
	}
	for _, address := range addresses {
		if !address.IP.IsLoopback() {
			return fmt.Errorf("%s não aponta exclusivamente para este computador", request.Host)
		}
	}
	wruntime.BrowserOpenURL(a.ctx, "https://"+request.Host+"/")
	return nil
}
func (a *App) Operations() []desktop.Operation { return a.service.Operations() }
func (a *App) Cancel(id string) error          { return a.service.Cancel(id) }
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

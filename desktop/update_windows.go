package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/joseluisald/verman/internal/appupdate"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows/registry"
)

func appInstallDir() (string, error) {
	const message = "o atualizador requer o Verman instalado para este usuário"
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Verman`, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return "", fmt.Errorf("%s", message)
	}
	defer key.Close()
	registered, _, dirErr := key.GetStringValue("InstallDir")
	version, _, versionErr := key.GetStringValue("Version")
	marker, markerErr := os.ReadFile(filepath.Join(dir, ".verman-app"))
	if dirErr != nil || versionErr != nil || markerErr != nil || strings.TrimSpace(string(marker)) != "Verman" ||
		!strings.EqualFold(dir, filepath.Clean(registered)) ||
		!strings.EqualFold(filepath.Base(exe), "verman-desktop.exe") || version != Version {
		return "", fmt.Errorf("%s", message)
	}
	return dir, nil
}

func (a *App) CheckAppUpdate() (*appupdate.Release, error) {
	if _, err := appInstallDir(); err != nil {
		return nil, err
	}
	return appupdate.New().Check(a.ctx, Version)
}

func (a *App) InstallAppUpdate(expected string) error {
	a.updateMu.Lock()
	if a.updating || a.updateLaunched || a.service.Busy() {
		a.updateMu.Unlock()
		return fmt.Errorf("aguarde ou cancele a operação atual")
	}
	a.updating = true
	a.updateMu.Unlock()
	defer func() {
		a.updateMu.Lock()
		a.updating = false
		a.updateMu.Unlock()
	}()

	dir, err := appInstallDir()
	if err != nil {
		return err
	}
	client := appupdate.New()
	release, err := client.Check(a.ctx, Version)
	if err != nil {
		return err
	}
	if release == nil || release.Version != expected {
		return fmt.Errorf("o site mudou a versão disponível; verifique novamente")
	}
	answer, err := wruntime.MessageDialog(a.ctx, wruntime.MessageDialogOptions{
		Type: wruntime.QuestionDialog, Title: "Atualizar Verman",
		Message: "Baixar e instalar o Verman " + release.Version + "? O aplicativo será fechado para instalar a atualização.",
		Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No",
	})
	if err != nil || answer != "Yes" {
		return err
	}
	appupdate.CleanOldDownloads()
	path, err := client.Download(a.ctx, *release, os.TempDir())
	if err != nil {
		return err
	}
	cmd := exec.Command(path, "/SILENT", "/SP-", "/NORESTART", "/NOCLOSEAPPLICATIONS",
		"/VERMANFROM="+Version, fmt.Sprintf("/VERMANPID=%d", os.Getpid()), "/DIR="+dir)
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		os.Remove(path)
		return fmt.Errorf("abrir instalador do Verman: %w", err)
	}
	_ = cmd.Process.Release()
	a.updateMu.Lock()
	a.updateLaunched = true
	a.updating = false
	a.updateMu.Unlock()
	wruntime.Quit(a.ctx)
	return nil
}

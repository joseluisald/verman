package windowssetup

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/installer"
	"github.com/joseluisald/verman/internal/winacme"
)

type sqlServerRelease struct {
	version string
	hash    string
}

var sqlServerReleases = map[string]sqlServerRelease{
	"5.13.3": {"5.13.3", "1538292e1463dc706e0c3038d685b9e55781e592b0dc8634ecf54f44eef4d4d8"},
	"5.14.0": {"5.14.0", "34183dc2d56a6d1d4059e2e150270801cab14fe51888bdce3162484ea56a0b9c"},
}

func (release sqlServerRelease) filename() string { return "Windows_" + release.version + "RTW.zip" }
func (release sqlServerRelease) url() string {
	return "https://github.com/microsoft/msphpsql/releases/download/v" + release.version + "/" + release.filename()
}

func sqlServerReleaseFor(php string) (sqlServerRelease, bool) {
	parts := strings.SplitN(php, ".", 3)
	if len(parts) != 3 {
		return sqlServerRelease{}, false
	}
	switch parts[0] + "." + parts[1] {
	case "8.3":
		return sqlServerReleases["5.13.3"], true
	case "8.4", "8.5", "8.6":
		return sqlServerReleases["5.14.0"], true
	}
	return sqlServerRelease{}, false
}

func currentSQLServerTarget() (string, Installation, string) {
	global, err := config.LoadGlobalConfig()
	if err != nil {
		return "", Installation{}, "Não foi possível carregar a versão global do PHP."
	}
	php := global.Tools["php"]
	if php == "" {
		return "", Installation{}, "Instale e selecione uma versão global do PHP em Ferramentas."
	}
	release, ok := sqlServerReleaseFor(php)
	if !ok {
		return php, Installation{}, "Selecione PHP 8.3, 8.4, 8.5 ou 8.6 para estas extensões."
	}
	if _, err := installer.ReadMetadata("php", php); err != nil {
		return php, Installation{}, "A versão global do PHP precisa estar instalada e válida."
	}
	if installer.PHPSQLServerInstalled(php, release.version) {
		return php, Installation{Installed: true, Version: release.version}, ""
	}
	if installed, configured := installer.PHPExternalSQLServerStatus(php); installed {
		return php, Installation{Installed: true}, ""
	} else if configured {
		return php, Installation{}, "Confira as diretivas SQLSRV personalizadas no php.ini e na pasta conf.d."
	}
	return php, Installation{}, ""
}

func applyPackage(ctx context.Context, pkg packageSpec, dir, profile, php string) (bool, error) {
	archive := filepath.Join(dir, pkg.filename)
	switch pkg.ID {
	case winACMEID:
		return false, installWinACME(ctx, profile, archive)
	case sqlsrvID:
		current, _, unavailable := currentSQLServerTarget()
		if current != php || unavailable != "" {
			return false, fmt.Errorf("o destino das extensões mudou. Atualize a detecção")
		}
		release, ok := sqlServerReleaseFor(php)
		if !ok {
			return false, fmt.Errorf("versão do PHP incompatível com o pacote SQLSRV")
		}
		stage, err := os.MkdirTemp(dir, "sqlsrv-")
		if err != nil {
			return false, err
		}
		if err := installer.ExtractWindowsPackageZIP(ctx, archive, stage, "Windows"); err != nil {
			return false, err
		}
		return false, installer.InstallPHPSQLServer(ctx, php, release.version, stage)
	}
	return apply(ctx, pkg, dir)
}

func winACMERelative() string {
	return filepath.Join("windows-tools", "win-acme", winacme.Version)
}

func detectWinACME(profile string) Installation {
	path := filepath.Join(profile, winACMERelative(), "wacs.exe")
	if profile != "" {
		if info, err := os.Lstat(path); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
			return Installation{Installed: true, Version: winacme.Version, Path: path}
		}
	}
	if path, err := exec.LookPath("wacs.exe"); err == nil && filepath.IsAbs(path) {
		return Installation{Installed: true, Path: path}
	}
	return Installation{}
}

func installWinACME(ctx context.Context, profile, archive string) error {
	root, err := os.OpenRoot(profile)
	if err != nil {
		return err
	}
	defer root.Close()
	relative := winACMERelative()
	parent := filepath.Dir(relative)
	if err := root.MkdirAll(parent, 0700); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Join(profile, parent), ".stage-")
	if err != nil {
		return err
	}
	staged := filepath.Join(parent, filepath.Base(stage))
	defer root.RemoveAll(staged)
	if err := installer.ExtractWindowsPackageZIP(ctx, archive, stage, ""); err != nil {
		return err
	}
	info, err := root.Lstat(filepath.Join(staged, "wacs.exe"))
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("wacs.exe ausente no pacote")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return root.Rename(staged, relative)
}

package windowssetup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/joseluisald/verman/internal/winprocess"
	"golang.org/x/sys/windows"
)

func verifyMicrosoft(ctx context.Context, path string) error {
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	powershellDir := filepath.Join(dir, "WindowsPowerShell", "v1.0")
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	// O caminho é um valor de ambiente e nunca é interpolado na expressão.
	const verify = `
$signature = Microsoft.PowerShell.Security\Get-AuthenticodeSignature -LiteralPath $env:VERMAN_SETUP_PACKAGE
if ($signature.Status -ne 'Valid' -or $signature.SignerCertificate.Subject -notmatch '^CN=Microsoft Corporation,.*\bO=Microsoft Corporation,') { exit 1 }
exit 0
`
	cmd := exec.CommandContext(ctx, filepath.Join(powershellDir, "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", verify)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "VERMAN_SETUP_PACKAGE="+path, "PSModulePath="+filepath.Join(powershellDir, "Modules"))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("o Windows não confirmou a assinatura do instalador da Microsoft: %w", err)
	}
	return nil
}

func apply(ctx context.Context, pkg packageSpec, dir string) (bool, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return false, err
	}
	var executable, parameters string
	if pkg.ID == iisID {
		executable = filepath.Join(system, "dism.exe")
		parameters = "/Online /Enable-Feature /All /NoRestart " +
			"/FeatureName:IIS-WebServerRole /FeatureName:IIS-WebServer /FeatureName:IIS-ManagementConsole " +
			"/FeatureName:IIS-StaticContent /FeatureName:IIS-DefaultDocument /FeatureName:IIS-HttpErrors /FeatureName:IIS-CGI"
	} else {
		path := filepath.Join(dir, pkg.filename)
		switch {
		case filepath.Ext(path) == ".msi":
			executable = filepath.Join(system, "msiexec.exe")
			args := []string{"/i", path, "/norestart"}
			if pkg.ID != odbcID && pkg.ID != webDeployID {
				args = append(args, "/passive")
			}
			parameters = windows.ComposeCommandLine(args)
		case strings.HasPrefix(pkg.ID, "vc-2005-"):
			executable = path
			// IExpress usa sintaxe própria para a linha de comando interna.
			parameters = `/Q /C:"msiexec /i ""vcredist.msi"" /passive /norestart"`
		default:
			executable = path
			parameters = windows.ComposeCommandLine(pkg.args)
		}
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	code, err := winprocess.Elevated(executable, parameters, system)
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return false, fmt.Errorf("autorização da instalação cancelada: %w", context.Canceled)
	}
	if err != nil {
		return false, fmt.Errorf("executar instalador do Windows: %w", err)
	}
	switch code {
	case 0:
		return false, nil
	case 1641, 3010:
		return true, nil
	case 1602, 0x80070642, 0x800704C7:
		return false, fmt.Errorf("instalação cancelada: %w", context.Canceled)
	case 1618, 0x80070652:
		return false, fmt.Errorf("o Windows Installer já está ocupado. Aguarde e tente novamente")
	case 1638, 0x80070666:
		return false, fmt.Errorf("o instalador encontrou outra versão do componente (código %d)", code)
	default:
		return false, fmt.Errorf("o instalador retornou o código %d (0x%08X)", code, code)
	}
}

func protectPackage(path string) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	var info windows.ByHandleFileInformation
	err = windows.GetFileInformationByHandle(handle, &info)
	if err == nil && info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) == 0 {
		return os.NewFile(uintptr(handle), path), nil
	}
	windows.CloseHandle(handle)
	if err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("o caminho do instalador não é um arquivo regular")
}

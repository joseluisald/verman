package windowssetup

import (
	"os"
	"path/filepath"

	"github.com/joseluisald/verman/internal/config"
	"golang.org/x/sys/windows/registry"
)

func detectInstalled() map[string]Installation {
	items := detectRegistrations(readRegisteredInstallers(), readV14Runtimes(), hasIISFeatures())
	profile, _ := config.BaseDir()
	items[winACMEID] = detectWinACME(profile)
	if registered := items[hostingID]; registered.Installed {
		path := os.Getenv("ProgramFiles")
		if info, err := os.Stat(filepath.Join(path, "IIS", "Asp.Net Core Module", "V2", "aspnetcorev2.dll")); path == "" || err != nil || !info.Mode().IsRegular() {
			registered.Installed = false
			items[hostingID] = registered
		}
	}
	return items
}

func readRegisteredInstallers() []registeredInstaller {
	const uninstall = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`
	var entries []registeredInstaller
	for _, view := range []struct {
		arch string
		flag uint32
	}{{"x86", registry.WOW64_32KEY}, {"x64", registry.WOW64_64KEY}} {
		root, err := registry.OpenKey(registry.LOCAL_MACHINE, uninstall, registry.READ|view.flag)
		if err != nil {
			continue
		}
		keys, _ := root.ReadSubKeyNames(-1)
		for _, name := range keys {
			key, err := registry.OpenKey(root, name, registry.QUERY_VALUE|view.flag)
			if err != nil {
				continue
			}
			title, _, _ := key.GetStringValue("DisplayName")
			publisher, _, _ := key.GetStringValue("Publisher")
			version, _, _ := key.GetStringValue("DisplayVersion")
			key.Close()
			if title != "" {
				entries = append(entries, registeredInstaller{title, publisher, version, view.arch})
			}
		}
		root.Close()
	}
	return entries
}

func readV14Runtimes() map[string]string {
	const runtimes = `SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\`
	result := make(map[string]string)
	for _, arch := range []string{"x86", "x64"} {
		for _, view := range []uint32{registry.WOW64_32KEY, registry.WOW64_64KEY} {
			key, err := registry.OpenKey(registry.LOCAL_MACHINE, runtimes+arch, registry.QUERY_VALUE|view)
			if err != nil {
				continue
			}
			installed, _, _ := key.GetIntegerValue("Installed")
			version, _, _ := key.GetStringValue("Version")
			key.Close()
			if installed == 1 && version != "" {
				result[arch] = version
				break
			}
		}
	}
	return result
}

func hasIISFeatures() bool {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\InetStp\Components`, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return false
	}
	defer key.Close()
	for _, component := range []string{"W3SVC", "CGI", "FastCgi", "ManagementConsole", "StaticContent", "DefaultDocument", "HttpErrors"} {
		value, _, err := key.GetIntegerValue(component)
		if err != nil || value != 1 {
			return false
		}
	}
	return true
}

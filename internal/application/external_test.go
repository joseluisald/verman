package application

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/shimmeta"
)

func externalFixture(t *testing.T, dir, command string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		command += ".exe"
	}
	path := filepath.Join(dir, command)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("fixture externa, nunca executar"), 0700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDiscoveryFindsExternalExecutablesBehindShim(t *testing.T) {
	service, dir := isolatedService(t)
	const version = "22.11.0"
	managed := fixture(t, "node", version)
	if err := config.SaveGlobalTool("node", version); err != nil {
		t.Fatal(err)
	}
	shimDir, first, second := t.TempDir(), t.TempDir(), t.TempDir()
	shim := externalFixture(t, shimDir, "node")
	binary, err := os.ReadFile(shim)
	if err != nil {
		t.Fatal(err)
	}
	manifest := fmt.Sprintf(`{"schema":1,"sha256":"%x"}`, sha256.Sum256(binary))
	if err := os.WriteFile(filepath.Join(shimDir, shimmeta.FileName), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	firstPath := externalFixture(t, first, "node")
	secondPath := externalFixture(t, second, "node")
	environ := []string{
		"PATH=" + strings.Join([]string{shimDir, first, filepath.Dir(managed), first, second}, string(os.PathListSeparator)),
		"PATHEXT=.exe;.com",
	}
	want := []ExternalExecutable{{firstPath, "path"}, {secondPath, "path"}}

	report, err := service.Diagnose(dir, []string{"node"}, environ)
	if err != nil || report.Issues || report.Tools[0].PATHExecutable != shim || !reflect.DeepEqual(report.Tools[0].ExternalExecutables, want) {
		t.Fatalf("diagnóstico perdeu o shim ou classificou incorretamente as instalações: %+v, %v", report, err)
	}
	result, err := service.Which(dir, "node", environ)
	if err != nil || result.Status != "shim_ready" || result.PATHExecutable != shim || !reflect.DeepEqual(result.ExternalExecutables, want) {
		t.Fatalf("which perdeu a resolução ou as alternativas: %+v, %v", result, err)
	}
}

func TestDiscoveryFindsWindowsInstallationsOutsidePATH(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("locais conhecidos do Windows")
	}
	service, dir := isolatedService(t)
	programFiles := t.TempDir()
	paths := map[string]string{
		"node":   externalFixture(t, filepath.Join(programFiles, "nodejs"), "node"),
		"php":    externalFixture(t, filepath.Join(programFiles, "PHP"), "php"),
		"dotnet": externalFixture(t, filepath.Join(programFiles, "dotnet"), "dotnet"),
	}
	languages := []string{"node", "php", "dotnet"}
	environ := []string{"ProgramFiles=" + programFiles}
	report, err := service.Diagnose(dir, languages, environ)
	if err != nil || report.Issues {
		t.Fatalf("diagnóstico sem seleção gerenciada: %+v, %v", report, err)
	}
	for _, item := range report.Tools {
		want := []ExternalExecutable{{paths[item.Language], "known_location"}}
		if item.PATHExecutable != "" || item.Installed || !reflect.DeepEqual(item.ExternalExecutables, want) {
			t.Fatalf("instalação fora do PATH incorretamente reportada: %+v", item)
		}
	}
	result, err := service.Which(dir, "dotnet", environ)
	if err == nil || result.Status != "not_found" || !reflect.DeepEqual(result.ExternalExecutables, []ExternalExecutable{{paths["dotnet"], "known_location"}}) {
		t.Fatalf("which deve preservar a ausência no PATH com o local conhecido: %+v, %v", result, err)
	}
}

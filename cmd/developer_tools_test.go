package cmd

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/joseluisald/verman/internal/application"
	"github.com/joseluisald/verman/internal/installer"
)

func TestDeveloperCommandsOffline(t *testing.T) {
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		t.Skip("catálogo Windows amd64")
	}
	binary, project, home := step9Setup(t)
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Dir = project
		out, err := cmd.Output()
		if err != nil {
			if failed, ok := err.(*exec.ExitError); ok {
				t.Fatalf("%v: %s %s", args, out, failed.Stderr)
			}
			t.Fatalf("%v: %v", args, err)
		}
		return string(out)
	}
	contains := func(output, want string) {
		t.Helper()
		if !strings.Contains(output, want) {
			t.Fatalf("%q ausente na saída %s", want, output)
		}
	}
	run("global", "node", "22.11.0", "--offline")
	platform := installer.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}
	catalog := installer.Catalog{Schema: 1, Source: "https://nodejs.org/dist/index.json", Platform: platform, FetchedAt: time.Now().Add(-time.Minute)}
	for _, version := range []string{"22.11.0", "22.12.0", "23.1.0"} {
		path := "node-v" + version + "-win-x64"
		base := "https://nodejs.org/dist/v" + version + "/"
		catalog.Artifacts = append(catalog.Artifacts, installer.Artifact{
			Language: "node", Version: version, Platform: platform, URL: base + path + ".zip",
			Format: "zip", ChecksumURL: base + "SHASUMS256.txt", ArchiveRoot: path,
			Executables: map[string]string{"node": "node.exe", "npm": "npm.cmd", "npx": "npx.cmd"},
			LTS:         version != "23.1.0",
		})
	}
	data, err := json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(home, ".verman", "cache")
	if err := os.MkdirAll(cache, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "node-windows-amd64.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	status := run("outdated", "node", "--offline", "--json")
	contains(status, `"latest":"23.1.0"`)
	contains(status, `"lts":"22.12.0"`)
	updated := run("update", "node", "--lts", "--offline", "--json")
	contains(updated, `"updated":true`)
	contains(updated, `"version":"22.12.0"`)
	which := run("which", "npm", "--json")
	contains(which, `"global_version":"22.12.0"`)
	contains(which, "npm-cli.js")
	manifestPath := filepath.Join(home, "export.json")
	run("export", "--output", manifestPath)
	manifest, err := application.ReadManifest(manifestPath)
	if err != nil || manifest.Tools["node"] != "22.12.0" {
		t.Fatalf("exportação: %+v %v", manifest, err)
	}
	run("rollback", "node", "--offline")
	contains(run("global", "--json"), `"node":"22.11.0"`)
	contains(run("import", manifestPath, "--dry-run", "--offline"), "22.11.0 → 22.12.0")
	contains(run("global", "--json"), `"node":"22.11.0"`)
	run("import", manifestPath, "--offline")
	contains(run("global", "--json"), `"node":"22.12.0"`)
	run("rollback", "node", "--offline")
	contains(run("global", "--json"), `"node":"22.11.0"`)
}

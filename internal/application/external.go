package application

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/shimmeta"
	"github.com/joseluisald/verman/internal/tool"
)

type ExternalExecutable struct {
	Path   string `json:"path"`
	Source string `json:"source"`
}

// ExternalInstallations inventaria executáveis sem inspecionar versões ou executá-los.
func ExternalInstallations(languages, environ []string) (map[string][]ExternalExecutable, error) {
	roots, err := config.InstallRoots()
	if err != nil {
		return nil, err
	}
	discovered := make(map[string][]ExternalExecutable)
	for _, language := range languages {
		if err := tool.ValidateLanguage(language); err != nil {
			return nil, err
		}
		discovered[language] = externalExecutables(language, language, environ, commandExtensions(language, environ), roots)
	}
	return discovered, nil
}

func externalExecutables(name, language string, environ, extensions, roots []string) []ExternalExecutable {
	managed := make([]string, 0, len(roots))
	for _, root := range roots {
		managed = append(managed, externalPathKey(resolvedPath(root)))
	}
	var results []ExternalExecutable
	seen := make(map[string]bool)
	record := func(path, source string) {
		resolved := resolvedPath(path)
		key := externalPathKey(resolved)
		if seen[key] {
			return
		}
		seen[key] = true
		for _, root := range managed {
			relative, err := filepath.Rel(root, key)
			if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
				return
			}
		}
		info, err := os.Stat(resolved)
		if err != nil || info.Size() == 0 || shimmeta.Matches(path) || (resolved != path && shimmeta.Matches(resolved)) {
			return
		}
		results = append(results, ExternalExecutable{Path: path, Source: source})
	}
	for path := range pathExecutables(name, environ, extensions) {
		record(path, "path")
	}

	if runtime.GOOS == "windows" && (strings.EqualFold(name, language) || strings.EqualFold(name, language+".exe")) {
		for _, path := range knownWindowsExecutables(language, environ) {
			if isExecutableFile(path) {
				record(path, "known_location")
			}
		}
	}
	return results
}

func resolvedPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return filepath.Clean(path)
}

func externalPathKey(path string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(path)
	}
	return path
}

func knownWindowsExecutables(language string, environ []string) []string {
	var paths []string
	add := func(variable string, parts ...string) {
		root := strings.Trim(environmentValue(environ, variable), `"`)
		if filepath.IsAbs(root) {
			paths = append(paths, filepath.Join(append([]string{root}, parts...)...))
		}
	}
	switch language {
	case "node":
		for _, variable := range []string{"ProgramW6432", "ProgramFiles", "ProgramFiles(x86)"} {
			add(variable, "nodejs", "node.exe")
		}
		add("LOCALAPPDATA", "Programs", "nodejs", "node.exe")
		add("NVM_SYMLINK", "node.exe")
	case "php":
		for _, variable := range []string{"ProgramW6432", "ProgramFiles", "ProgramFiles(x86)"} {
			add(variable, "PHP", "php.exe")
		}
		add("LOCALAPPDATA", "Programs", "PHP", "php.exe")
		add("PHPRC", "php.exe")
		if drive := environmentValue(environ, "SystemDrive"); len(drive) == 2 && filepath.VolumeName(drive) == drive {
			root := drive + string(filepath.Separator)
			paths = append(paths, filepath.Join(root, "php", "php.exe"), filepath.Join(root, "xampp", "php", "php.exe"))
		}
	case "dotnet":
		for _, variable := range []string{"DOTNET_ROOT_X64", "DOTNET_ROOT", "DOTNET_ROOT(x86)", "DOTNET_ROOT_X86"} {
			add(variable, "dotnet.exe")
		}
		for _, variable := range []string{"ProgramW6432", "ProgramFiles", "ProgramFiles(x86)"} {
			add(variable, "dotnet", "dotnet.exe")
			add(variable, "dotnet", "x64", "dotnet.exe")
		}
		add("USERPROFILE", ".dotnet", "dotnet.exe")
	}
	return paths
}

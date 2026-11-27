package application

import (
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/fault"
	"github.com/joseluisald/verman/internal/installer"
	"github.com/joseluisald/verman/internal/shimmeta"
	"github.com/joseluisald/verman/internal/tool"
)

type CommandResolution struct {
	Command             string               `json:"command"`
	Owner               string               `json:"owner,omitempty"`
	GlobalVersion       string               `json:"global_version,omitempty"`
	PATHExecutable      string               `json:"path_executable,omitempty"`
	UsesShim            bool                 `json:"uses_shim"`
	Executable          string               `json:"executable,omitempty"`
	Arguments           []string             `json:"arguments,omitempty"`
	ExternalExecutables []ExternalExecutable `json:"external_executables,omitempty"`
	Status              string               `json:"status"`
	Detail              string               `json:"detail,omitempty"`
}

var commandName = regexp.MustCompile("^[A-Za-z0-9_][A-Za-z0-9_.+-]{0,127}$")
var pathExtension = regexp.MustCompile(`^\.[A-Za-z0-9]{1,12}$`)

func commandExtensions(name string, environ []string) []string {
	if runtime.GOOS != "windows" || filepath.Ext(name) != "" {
		return []string{""}
	}
	pathext := environmentValue(environ, "PATHEXT")
	if pathext == "" {
		pathext = ".COM;.EXE;.BAT;.CMD"
	}
	var extensions []string
	for _, ext := range strings.Split(pathext, ";") {
		if pathExtension.MatchString(ext) {
			extensions = append(extensions, ext)
		}
	}
	return extensions
}

// Which explica a busca no PATH e o plano do Verman sem executar a ferramenta.
func (s *Service) Which(dir, name string, environ []string) (CommandResolution, error) {
	if !commandName.MatchString(name) {
		return CommandResolution{}, fault.Usage("informe o nome de um comando, como npm ou php")
	}
	lookup := name
	extensions := commandExtensions(name, environ)
	if runtime.GOOS == "windows" {
		lookup = strings.ToLower(lookup)
		lookup = strings.TrimSuffix(lookup, filepath.Ext(lookup))
	}
	result := CommandResolution{Command: name, Status: "not_found"}
	result.PATHExecutable, _ = findOnPATH(name, environ, extensions)
	definition, managed := tool.Owner(lookup)
	if !managed {
		if result.PATHExecutable == "" {
			return result, fmt.Errorf("comando %q não encontrado no PATH", name)
		}
		result.Status = "external"
		return result, nil
	}
	result.Owner = definition.ID
	roots, err := config.InstallRoots()
	if err != nil {
		return result, err
	}
	result.ExternalExecutables = externalExecutables(name, definition.ID, environ, extensions, roots)
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return result, err
	}
	result.GlobalVersion = cfg.Tools[definition.ID]
	result.UsesShim = result.PATHExecutable != "" && shimmeta.Matches(result.PATHExecutable)
	if result.GlobalVersion == "" && !result.UsesShim {
		if result.PATHExecutable == "" {
			return result, fmt.Errorf("comando %q não encontrado no PATH", name)
		}
		result.Status = "external"
		return result, nil
	}
	plan, err := s.PlanExecution(dir, []string{lookup}, shimmeta.WithoutShims(environ))
	if err != nil {
		result.Status = "resolution_error"
		result.Detail = err.Error()
		return result, err
	}
	result.Executable, result.Arguments = plan.Executable, plan.Arguments
	managedPath := plan.Executable
	if result.GlobalVersion != "" {
		if metadata, err := installer.ReadMetadata(definition.ID, result.GlobalVersion); err == nil && metadata.Executables[lookup] != "" {
			if root, err := config.InstallDir(definition.ID, result.GlobalVersion); err == nil {
				managedPath = filepath.Join(root, filepath.FromSlash(metadata.Executables[lookup]))
			}
		}
	}
	switch {
	case result.UsesShim:
		result.Status = "shim_ready"
	case sameExecutable(result.PATHExecutable, managedPath):
		result.Status = "path_matches"
	default:
		result.Status = "activation_required"
		result.Detail = fmt.Sprintf("Use verman exec -- %s ou coloque a pasta bin do Verman antes das instalações externas no PATH e reabra o terminal.", lookup)
	}
	return result, nil
}

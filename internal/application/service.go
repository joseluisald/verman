// Package application contém casos de uso compartilhados pela CLI e pelo futuro desktop.
package application

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/installer"
	"github.com/joseluisald/verman/internal/tool"
)

type SelectionRequest struct {
	Language, Version string
}
type SelectionResult struct {
	Language       string `json:"language"`
	Version        string `json:"version"`
	Scope          string `json:"scope"`
	ConfigPath     string `json:"config_path"`
	Executable     string `json:"executable"`
	SessionChanged bool   `json:"session_changed"`
}

type runtimeBackend interface {
	Resolve(context.Context, string, string, installer.EventSink) (string, error)
	Install(context.Context, string, string, installer.EventSink) error
}
type backend struct{}

func (backend) Resolve(ctx context.Context, lang, version string, sink installer.EventSink) (string, error) {
	return installer.ResolveVersionEvents(ctx, lang, version, sink)
}
func (backend) Install(ctx context.Context, lang, version string, sink installer.EventSink) error {
	return installer.InstallWithEvents(ctx, lang, version, sink)
}

type Service struct{ runtime runtimeBackend }

func New() *Service { return &Service{runtime: backend{}} }

// Select prepara a seleção sem mudar o ambiente do chamador. Eventos opcionais
// permitem progresso/diagnóstico sem vincular o caso de uso a stdout ou a um shell.
func (s *Service) Select(ctx context.Context, request SelectionRequest, sink installer.EventSink) (SelectionResult, error) {
	return s.selectVersion(ctx, request, nil, sink)
}

func (s *Service) selectVersion(ctx context.Context, request SelectionRequest, expected map[string]string, sink installer.EventSink) (SelectionResult, error) {
	if err := ctx.Err(); err != nil {
		return SelectionResult{}, err
	}
	if err := tool.ValidateLanguage(request.Language); err != nil {
		return SelectionResult{}, err
	}
	if _, err := config.LoadGlobalConfig(); err != nil {
		return SelectionResult{}, err
	}
	version, err := s.runtime.Resolve(ctx, request.Language, request.Version, sink)
	if err != nil {
		return SelectionResult{}, err
	}
	if err := tool.Validate(request.Language, version); err != nil {
		return SelectionResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return SelectionResult{}, err
	}
	if !installer.IsInstalled(request.Language, version) {
		if err := s.runtime.Install(ctx, request.Language, version, sink); err != nil {
			return SelectionResult{}, err
		}
		_, err = installer.ReadMetadata(request.Language, version)
		if err != nil {
			return SelectionResult{}, fmt.Errorf("instalador não produziu uma instalação válida: %w", err)
		}
	}
	return publishSelection(ctx, request.Language, version, expected, nil)
}

func publishSelection(ctx context.Context, language, version string, expected, previous map[string]string) (SelectionResult, error) {
	if err := ctx.Err(); err != nil {
		return SelectionResult{}, err
	}
	lease, err := installer.Lease(ctx, language, version)
	if err != nil {
		return SelectionResult{}, err
	}
	defer lease()
	meta, err := installer.ReadMetadata(language, version)
	if err != nil {
		return SelectionResult{}, err
	}
	base, err := config.BaseDir()
	if err != nil {
		return SelectionResult{}, err
	}
	root, err := config.InstallDir(language, version)
	if err != nil {
		return SelectionResult{}, err
	}
	if err := config.ChangeGlobals(ctx, map[string]string{language: version}, expected, previous); err != nil {
		return SelectionResult{}, err
	}
	return SelectionResult{Language: language, Version: version, Scope: "global", ConfigPath: filepath.Join(base, config.GlobalFileName), Executable: filepath.Join(root, filepath.FromSlash(meta.Executables[language]))}, nil
}

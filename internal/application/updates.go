package application

import (
	"context"
	"fmt"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/fault"
	"github.com/joseluisald/verman/internal/installer"
	"github.com/joseluisald/verman/internal/tool"
)

type UpdateStatus struct {
	Language     string   `json:"language"`
	Current      string   `json:"current"`
	Installed    []string `json:"installed"`
	Latest       string   `json:"latest,omitempty"`
	LTS          string   `json:"lts,omitempty"`
	LatestUpdate bool     `json:"latest_update"`
	LTSUpdate    bool     `json:"lts_update"`
	Previous     string   `json:"previous,omitempty"`
	Warning      string   `json:"warning,omitempty"`
	Error        string   `json:"error,omitempty"`
}

// Updates consulta somente as seleções globais quando nenhuma ferramenta é informada.
func (s *Service) Updates(ctx context.Context, language string, refresh bool) ([]UpdateStatus, error) {
	if language != "" {
		if err := tool.ValidateLanguage(language); err != nil {
			return nil, err
		}
	}
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return nil, err
	}
	rows := []UpdateStatus{}
	for _, id := range tool.Languages() {
		if (language != "" && id != language) || (language == "" && cfg.Tools[id] == "") {
			continue
		}
		versions, err := installer.ListInstalled(id)
		if err != nil {
			return nil, err
		}
		row := UpdateStatus{Language: id, Current: cfg.Tools[id], Installed: versions}
		if installer.IsInstalled(id, cfg.Previous[id]) {
			row.Previous = cfg.Previous[id]
		}
		catalog, err := installer.Available(ctx, id, refresh)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			if language != "" {
				return nil, err
			}
			row.Error = err.Error()
		} else {
			row.Warning = catalog.Warning
			row.Latest = installer.CatalogCandidate(id, false, catalog.Catalog.Artifacts)
			if id == "node" {
				row.LTS = installer.CatalogCandidate(id, true, catalog.Catalog.Artifacts)
			}
			row.LatestUpdate = installer.IsNewer(id, row.Latest, row.Current)
			row.LTSUpdate = installer.IsNewer(id, row.LTS, row.Current)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func (s *Service) Update(ctx context.Context, language, current, target string, sink installer.EventSink) (SelectionResult, error) {
	if current == "" {
		return SelectionResult{}, fault.Usage("defina uma versão global de %s antes de atualizar", language)
	}
	if !installer.IsNewer(language, target, current) {
		return SelectionResult{}, fault.Usage("a versão %s de %s deve ser superior à versão global %s", target, language, current)
	}
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return SelectionResult{}, err
	}
	if cfg.Tools[language] != current {
		return SelectionResult{}, fault.New("selection_changed", 5, "Consulte as atualizações novamente.", fmt.Errorf("a versão global de %s mudou", language))
	}
	return s.selectVersion(ctx, SelectionRequest{Language: language, Version: target}, map[string]string{language: current}, sink)
}

func (s *Service) Rollback(ctx context.Context, language, preview string) (SelectionResult, error) {
	if err := tool.ValidateLanguage(language); err != nil {
		return SelectionResult{}, err
	}
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return SelectionResult{}, err
	}
	current, previous := cfg.Tools[language], cfg.Previous[language]
	if preview != "" && preview != previous {
		return SelectionResult{}, fault.New("selection_changed", 5, "Consulte as versões novamente.", fmt.Errorf("a versão anterior de %s mudou", language))
	}
	if current == "" || previous == "" || previous == current {
		return SelectionResult{}, fmt.Errorf("%s não tem uma seleção anterior para restaurar", language)
	}
	if _, err := installer.ReadMetadata(language, previous); err != nil {
		return SelectionResult{}, fmt.Errorf("a versão anterior %s %s precisa estar instalada: %w", language, previous, err)
	}
	return publishSelection(ctx, language, previous, map[string]string{language: current}, map[string]string{language: previous})
}

package application

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/durable"
	"github.com/joseluisald/verman/internal/fault"
	"github.com/joseluisald/verman/internal/installer"
	"github.com/joseluisald/verman/internal/tool"
)

const manifestSchema = 1
const manifestLimit = 64 << 10

type Manifest struct {
	Schema int               `json:"schema"`
	Tools  map[string]string `json:"tools"`
}

type ImportEntry struct {
	Language  string `json:"language"`
	Current   string `json:"current"`
	Version   string `json:"version"`
	Installed bool   `json:"installed"`
	Problem   string `json:"problem,omitempty"`
}

type ImportPlan struct {
	Manifest Manifest          `json:"manifest"`
	Entries  []ImportEntry     `json:"entries"`
	Expected map[string]string `json:"expected"`
}

func Export() (Manifest, error) {
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return Manifest{}, err
	}
	return Manifest{Schema: manifestSchema, Tools: cfg.Tools}, nil
}

func WriteManifest(ctx context.Context, path string, manifest Manifest) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return durable.WriteExport(ctx, path, append(data, '\n'), 0600)
}

func ReadManifest(path string) (Manifest, error) {
	file, err := os.Open(path)
	if err != nil {
		return Manifest{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return Manifest{}, err
	}
	if !info.Mode().IsRegular() {
		return Manifest{}, fault.Usage("informe um arquivo de ambiente regular")
	}
	data, err := io.ReadAll(io.LimitReader(file, manifestLimit+1))
	if err != nil {
		return Manifest{}, err
	}
	if len(data) > manifestLimit {
		return Manifest{}, fault.Usage("arquivo de ambiente maior que 64 KiB")
	}
	decoder := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	decoder.DisallowUnknownFields()
	var manifest Manifest
	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, fault.Usage("ler arquivo de ambiente: %v", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return Manifest{}, fault.Usage("o arquivo deve conter um único documento JSON")
	}
	return manifest, validateManifest(manifest)
}

func validateManifest(manifest Manifest) error {
	if manifest.Schema != manifestSchema || manifest.Tools == nil {
		return fault.Usage("arquivo de ambiente precisa de schema %d e um objeto tools", manifestSchema)
	}
	for language, version := range manifest.Tools {
		if err := tool.Validate(language, version); err != nil {
			return err
		}
	}
	return nil
}

// PreviewImport consulta o disco local. Disponibilidade na origem é verificada ao instalar.
func PreviewImport(manifest Manifest) (ImportPlan, error) {
	if err := validateManifest(manifest); err != nil {
		return ImportPlan{}, err
	}
	cfg, err := config.LoadGlobalConfig()
	if err != nil {
		return ImportPlan{}, err
	}
	plan := ImportPlan{Manifest: manifest, Entries: []ImportEntry{}, Expected: map[string]string{}}
	// O registro mantém as dependências Node e PHP antes dos seus consumidores.
	for _, definition := range tool.Definitions() {
		id := definition.ID
		version := manifest.Tools[id]
		if version == "" {
			continue
		}
		entry := ImportEntry{Language: id, Version: version, Current: cfg.Tools[id], Installed: installer.IsInstalled(id, version)}
		plan.Expected[id] = entry.Current
		if dep := definition.Dependency; dep != "" && manifest.Tools[dep] == "" {
			existing := cfg.Tools[dep]
			plan.Expected[dep] = existing
			if existing == "" || !installer.IsInstalled(dep, existing) {
				entry.Problem = fmt.Sprintf("inclua %s no arquivo ou defina uma versão global instalada", dep)
			}
		}
		plan.Entries = append(plan.Entries, entry)
	}
	return plan, nil
}

func (s *Service) Import(ctx context.Context, manifest Manifest, expected map[string]string, sink installer.EventSink) (ImportPlan, error) {
	plan, err := PreviewImport(manifest)
	if err != nil {
		return ImportPlan{}, err
	}
	if expected != nil && !maps.Equal(expected, plan.Expected) {
		return plan, fault.New("selection_changed", 5, "Abra novamente a prévia do arquivo.", fmt.Errorf("a seleção global mudou desde a prévia"))
	}
	for _, entry := range plan.Entries {
		if entry.Problem != "" {
			return plan, fault.Usage("%s: %s", entry.Language, entry.Problem)
		}
	}
	versions := maps.Clone(plan.Expected)
	maps.Copy(versions, manifest.Tools)
	ctx = installer.WithDependencyVersions(ctx, versions)
	for _, entry := range plan.Entries {
		if err := ctx.Err(); err != nil {
			return plan, err
		}
		if !entry.Installed {
			if err := s.runtime.Install(ctx, entry.Language, entry.Version, sink); err != nil {
				return plan, fmt.Errorf("importar %s %s: %w", entry.Language, entry.Version, err)
			}
		}
	}
	if len(manifest.Tools) == 0 {
		return plan, nil
	}
	for _, id := range tool.Languages() {
		version := versions[id]
		if version == "" {
			continue
		}
		release, err := installer.Lease(ctx, id, version)
		if err != nil {
			return plan, err
		}
		defer release()
		if _, err := installer.ReadMetadata(id, version); err != nil {
			return plan, err
		}
	}
	return plan, config.ChangeGlobals(ctx, manifest.Tools, plan.Expected, nil)
}

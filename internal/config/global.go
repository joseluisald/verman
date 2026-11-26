package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"github.com/joseluisald/verman/internal/fault"
	"github.com/joseluisald/verman/internal/tool"
)

const GlobalFileName = "config.toml"

func LoadGlobalConfig() (*ProjectConfig, error) {
	base, err := BaseDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(base, GlobalFileName)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &ProjectConfig{Tools: map[string]string{}}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler seleção global: %w", err)
	}
	cfg := &ProjectConfig{Tools: map[string]string{}}
	if _, err := toml.Decode(string(data), cfg); err != nil {
		return nil, configurationError(path, err)
	}
	if err := validate(cfg); err != nil {
		return nil, configurationError(path, err)
	}
	if err := validate(&ProjectConfig{Tools: cfg.Previous}); err != nil {
		return nil, configurationError(path, err)
	}
	return cfg, nil
}

// LoadEffectiveConfig aplica a mesma seleção global em qualquer diretório.
func LoadEffectiveConfig(_ string) (*ProjectConfig, error) {
	return LoadGlobalConfig()
}

func SaveGlobalTool(language, version string) error {
	return SaveGlobalToolContext(context.Background(), language, version)
}
func SaveGlobalToolContext(ctx context.Context, language, version string) error {
	return ChangeGlobals(ctx, map[string]string{language: version}, nil, nil)
}

func RemoveGlobalTool(language string) error {
	return ChangeGlobals(context.Background(), map[string]string{language: ""}, nil, nil)
}

// ChangeGlobals publica seleção e histórico no mesmo commit. Os valores
// esperados protegem operações que prepararam ou exibiram uma seleção antes de gravar.
func ChangeGlobals(ctx context.Context, changes, expected, previousExpected map[string]string) error {
	for language, version := range changes {
		if version == "" {
			if err := tool.ValidateLanguage(language); err != nil {
				return err
			}
		} else if err := tool.Validate(language, version); err != nil {
			return err
		}
	}
	base, err := BaseDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(base, 0700); err != nil {
		return err
	}
	return editConfig(ctx, base, GlobalFileName, func(document map[string]any) error {
		current := configTable(document, "tools")
		previous := configTable(document, "previous")
		for lang, value := range previous {
			if version, ok := value.(string); !ok || tool.Validate(lang, version) != nil {
				return configurationError(filepath.Join(base, GlobalFileName), fmt.Errorf("histórico inválido para %s", lang))
			}
		}
		check := func(table map[string]any, values map[string]string) error {
			for lang, want := range values {
				got, _ := table[lang].(string)
				if got != want {
					return fault.New("selection_changed", 5, "Consulte as versões novamente e refaça a operação.", fmt.Errorf("a seleção de %s mudou durante a operação", lang))
				}
			}
			return nil
		}
		if err := check(current, expected); err != nil {
			return err
		}
		if err := check(previous, previousExpected); err != nil {
			return err
		}
		for lang, version := range changes {
			old, _ := current[lang].(string)
			switch {
			case version == "":
				delete(current, lang)
				delete(previous, lang)
			case old != version:
				current[lang] = version
				if old != "" {
					previous[lang] = old
				}
			}
		}
		return nil
	})
}

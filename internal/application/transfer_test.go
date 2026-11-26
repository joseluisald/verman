package application

import (
	"context"
	"errors"
	"testing"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/fault"
	"github.com/joseluisald/verman/internal/installer"
)

func TestImportKeepsGlobalSelectionOnPartialFailure(t *testing.T) {
	service, _ := isolatedService(t)
	if err := config.SaveGlobalTool("node", "22.11.0"); err != nil {
		t.Fatal(err)
	}
	failed := errors.New("download indisponível")
	service.runtime = &fakeRuntime{install: func(ctx context.Context, language, version string, _ installer.EventSink) error {
		if language == "node" {
			fixture(t, language, version)
			return nil
		}
		return failed
	}}
	manifest := Manifest{Schema: 1, Tools: map[string]string{"node": "22.12.0", "yarn": "4.18.1"}}
	if _, err := service.Import(context.Background(), manifest, nil, nil); !errors.Is(err, failed) {
		t.Fatalf("erro de importação perdido: %v", err)
	}
	cfg, err := config.LoadGlobalConfig()
	if err != nil || cfg.Tools["node"] != "22.11.0" || cfg.Previous["node"] != "" || cfg.Tools["yarn"] != "" {
		t.Fatalf("a importação incompleta trocou padrões: %+v %v", cfg, err)
	}
	if !installer.IsInstalled("node", "22.12.0") {
		t.Fatal("download já concluído perdido")
	}
}

func TestImportRefusesStalePreviewAndMissingDependency(t *testing.T) {
	service, _ := isolatedService(t)
	manifest := Manifest{Schema: 1, Tools: map[string]string{"yarn": "4.18.1"}}
	plan, err := PreviewImport(manifest)
	if err != nil || len(plan.Entries) != 1 || plan.Entries[0].Problem == "" {
		t.Fatalf("dependência ausente: %+v %v", plan, err)
	}
	if _, err := service.Import(context.Background(), manifest, plan.Expected, nil); fault.Classify(err).Code != "invalid_argument" {
		t.Fatalf("importação aceitou dependência ausente: %v", err)
	}
	fixture(t, "node", "22.12.0")
	if err := config.SaveGlobalTool("node", "22.12.0"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Import(context.Background(), manifest, plan.Expected, nil); fault.Classify(err).Code != "selection_changed" {
		t.Fatalf("prévia desatualizada aceita: %v", err)
	}
}

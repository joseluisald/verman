// Package desktop adapta os mesmos casos de uso da CLI, sem interpretar stdout.
package desktop

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/joseluisald/verman/internal/application"
	"github.com/joseluisald/verman/internal/certificates"
	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/fault"
	"github.com/joseluisald/verman/internal/installer"
	"github.com/joseluisald/verman/internal/tool"
	"github.com/joseluisald/verman/internal/windowssetup"
)

type Runtime struct {
	Language      string   `json:"language"`
	Installed     []string `json:"installed"`
	GlobalVersion string   `json:"global_version"`
	Previous      string   `json:"previous,omitempty"`
}
type Snapshot struct {
	Tools     []Runtime                    `json:"tools"`
	Diagnosis application.DiagnosticReport `json:"diagnosis"`
}
type Release struct {
	Version   string                     `json:"version"`
	Build     string                     `json:"build"`
	Variant   string                     `json:"variant"`
	Installed bool                       `json:"installed"`
	Policy    installer.DistributionInfo `json:"policy"`
}
type Catalog struct {
	Language  string    `json:"language"`
	Versions  []Release `json:"versions"`
	FetchedAt time.Time `json:"fetched_at"`
	Warning   string    `json:"warning"`
	FromCache bool      `json:"from_cache"`
	Stale     bool      `json:"stale"`
}
type Request struct {
	Action        string                  `json:"action"`
	Language      string                  `json:"language"`
	Version       string                  `json:"version"`
	Global        bool                    `json:"global"`
	AllowSelected bool                    `json:"allow_selected"`
	Expected      string                  `json:"expected,omitempty"`
	Offline       bool                    `json:"offline,omitempty"`
	Plan          *application.ImportPlan `json:"plan,omitempty"`
	Components    []string                `json:"components,omitempty"`
	Certificate   *certificates.Request   `json:"certificate,omitempty"`
}
type Operation struct {
	ID        string     `json:"id"`
	Request   Request    `json:"request"`
	Status    string     `json:"status"`
	Phase     string     `json:"phase"`
	Bytes     int64      `json:"bytes"`
	Total     int64      `json:"total"`
	Message   string     `json:"message"`
	ErrorCode string     `json:"error_code,omitempty"`
	Hint      string     `json:"hint,omitempty"`
	Started   time.Time  `json:"started"`
	Finished  *time.Time `json:"finished,omitempty"`
}
type Service struct {
	ctx        context.Context
	mu         sync.Mutex
	operations map[string]*Operation
	cancels    map[string]context.CancelFunc
	run        func(context.Context, Request, installer.EventSink) error
}

func New(ctx context.Context) *Service {
	s := &Service{ctx: ctx, operations: map[string]*Operation{}, cancels: map[string]context.CancelFunc{}}
	s.run = execute
	return s
}
func (s *Service) Snapshot() (Snapshot, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return Snapshot{}, err
	}
	global, err := config.LoadGlobalConfig()
	if err != nil {
		return Snapshot{}, err
	}
	report, err := application.New().Diagnose(dir, nil, os.Environ())
	if err != nil {
		return Snapshot{}, err
	}
	result := Snapshot{Tools: []Runtime{}, Diagnosis: report}
	for _, lang := range tool.Languages() {
		versions, err := installer.ListInstalled(lang)
		if err != nil {
			return Snapshot{}, err
		}
		if versions == nil {
			versions = []string{}
		}
		previous := global.Previous[lang]
		if previous != "" && !installer.IsInstalled(lang, previous) {
			previous = ""
		}
		result.Tools = append(result.Tools, Runtime{lang, versions, global.Tools[lang], previous})
	}
	return result, nil
}

func (s *Service) Updates(offline bool) ([]application.UpdateStatus, error) {
	ctx := s.ctx
	if offline {
		ctx = installer.WithOffline(ctx)
	}
	return application.New().Updates(ctx, "", false)
}

func (s *Service) Which(command string) (application.CommandResolution, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return application.CommandResolution{}, err
	}
	result, err := application.New().Which(dir, command, os.Environ())
	if err != nil && result.Command != "" {
		result.Detail = err.Error()
		return result, nil
	}
	return result, err
}

func (s *Service) Catalog(language string, history, refresh, offline bool) (Catalog, error) {
	ctx := s.ctx
	if offline {
		ctx = installer.WithOffline(ctx)
	}
	result, err := installer.AvailableHistory(ctx, language, refresh, history)
	if err != nil {
		return Catalog{}, err
	}
	catalog := Catalog{Language: language, Versions: []Release{}, FetchedAt: result.Catalog.FetchedAt, Warning: result.Warning, FromCache: result.FromCache, Stale: result.Stale}
	for _, a := range result.Catalog.Artifacts {
		catalog.Versions = append(catalog.Versions, Release{a.Version, a.Build, a.Variant, installer.IsInstalled(language, a.Version), installer.Describe(a)})
	}
	return catalog, nil
}
func validateRequest(r Request) error {
	if r.Action == "certificate" {
		if r.Certificate == nil {
			return fault.Usage("informe a operação de certificado")
		}
		_, err := certificates.Normalize(*r.Certificate)
		return err
	}
	if r.Action == "windows_setup" {
		if r.Offline {
			return fault.Usage("a configuração do Windows pode precisar baixar componentes")
		}
		if err := windowssetup.Validate(r.Components); err != nil {
			return fault.Usage("%s", err)
		}
		return nil
	}
	if r.Action == "import" {
		if r.Plan == nil || r.Plan.Expected == nil {
			return fault.Usage("abra a prévia do arquivo antes de importar")
		}
		return nil
	}
	if err := tool.Validate(r.Language, r.Version); err != nil {
		return err
	}
	switch r.Action {
	case "update":
		return tool.Validate(r.Language, r.Expected)
	case "install", "repair", "verify", "recover", "select", "uninstall", "rollback":
	default:
		return fault.Usage("operação desconhecida: %s", r.Action)
	}
	return nil
}
func (s *Service) Start(request Request) (string, error) {
	if err := s.ctx.Err(); err != nil {
		return "", err
	}
	if err := validateRequest(request); err != nil {
		return "", err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(nonce[:])
	s.mu.Lock()
	// Uma operação por janela; os locks nativos também coordenam outras CLIs/janelas.
	if len(s.cancels) > 0 {
		s.mu.Unlock()
		return "", fault.New("operation_busy", 5, "Aguarde ou cancele a operação atual.", fmt.Errorf("já existe uma operação nesta janela"))
	}
	if len(s.operations) >= 50 {
		var oldest *Operation
		for _, op := range s.operations {
			if oldest == nil || op.Started.Before(oldest.Started) {
				oldest = op
			}
		}
		if oldest != nil {
			delete(s.operations, oldest.ID)
		}
	}
	ctx, cancel := context.WithCancel(s.ctx)
	s.operations[id] = &Operation{ID: id, Request: request, Status: "running", Phase: "preparing", Started: time.Now().UTC()}
	s.cancels[id] = cancel
	s.mu.Unlock()
	go func() {
		defer cancel()
		err := s.run(ctx, request, func(event installer.Event) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			op := s.operations[id]
			op.Phase = string(event.Kind)
			if event.Kind == installer.EventProgress {
				op.Bytes = event.Bytes
				op.Total = event.Total
			}
			if event.Message != "" {
				op.Message = event.Message
			}
			return nil
		})
		s.mu.Lock()
		defer s.mu.Unlock()
		op := s.operations[id]
		now := time.Now().UTC()
		op.Finished = &now
		op.Status = "succeeded"
		if err != nil {
			failure := fault.Classify(err)
			op.Status = "failed"
			op.ErrorCode = failure.Code
			op.Message = err.Error()
			op.Hint = failure.Hint
			if failure.Code == "canceled" {
				op.Status = "canceled"
			}
		}
		delete(s.cancels, id)
	}()
	return id, nil
}
func (s *Service) Operations() []Operation {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]Operation, 0, len(s.operations))
	for _, op := range s.operations {
		result = append(result, *op)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Started.After(result[j].Started) })
	return result
}
func (s *Service) Cancel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cancel, ok := s.cancels[id]
	if !ok {
		return fmt.Errorf("operação não está em andamento")
	}
	if s.operations[id].Phase == string(windowssetup.EventApplying) {
		return fmt.Errorf("aguarde o instalador do Windows encerrar")
	}
	cancel()
	return nil
}
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, cancel := range s.cancels {
		cancel()
	}
}
func (s *Service) Busy() bool { s.mu.Lock(); defer s.mu.Unlock(); return len(s.cancels) > 0 }
func execute(ctx context.Context, r Request, sink installer.EventSink) error {
	if r.Offline {
		ctx = installer.WithOffline(ctx)
	}
	switch r.Action {
	case "certificate":
		if sink != nil {
			if err := sink(installer.Event{Kind: windowssetup.EventApplying, Message: "Acompanhe a operação na janela elevada do Windows."}); err != nil {
				return err
			}
		}
		return certificates.Apply(ctx, *r.Certificate)
	case "windows_setup":
		return windowssetup.Install(ctx, r.Components, r.Version, sink)
	case "update":
		_, err := application.New().Update(ctx, r.Language, r.Expected, r.Version, sink)
		return err
	case "rollback":
		_, err := application.New().Rollback(ctx, r.Language, r.Version)
		return err
	case "import":
		_, err := application.New().Import(ctx, r.Plan.Manifest, r.Plan.Expected, sink)
		return err
	case "install":
		if r.Global {
			_, err := application.New().Select(ctx, application.SelectionRequest{Language: r.Language, Version: r.Version}, sink)
			return err
		}
		return installer.InstallWithEvents(ctx, r.Language, r.Version, sink)
	case "repair":
		return installer.RepairWithEvents(ctx, r.Language, r.Version, sink)
	case "verify":
		return installer.VerifyContext(ctx, r.Language, r.Version)
	case "recover":
		return installer.Recover(ctx, r.Language, r.Version)
	case "select":
		_, err := application.New().Select(ctx, application.SelectionRequest{Language: r.Language, Version: r.Version}, sink)
		return err
	case "uninstall":
		return installer.Uninstall(ctx, r.Language, r.Version, r.AllowSelected)
	}
	return fault.Usage("operação desconhecida")
}

package certificates

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/windows"
)

//go:embed generate.ps1
var generateScript string

func Generate(ctx context.Context, host, password string) ([]byte, error) {
	host, err := NormalizeHost(host)
	if err != nil {
		return nil, err
	}
	if size := utf8.RuneCountInString(password); size < 12 || size > 128 || strings.ContainsRune(password, 0) {
		return nil, fmt.Errorf("use uma senha de 12 a 128 caracteres para o PFX")
	}
	data, err := json.Marshal(struct {
		Host     string `json:"host"`
		Password string `json:"password"`
	}{host, password})
	if err != nil {
		return nil, err
	}
	defer clear(data)

	system, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	shellDir := filepath.Join(system, "WindowsPowerShell", "v1.0")
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(shellDir, "powershell.exe"), "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", generateScript)
	cmd.Dir = system
	cmd.Env = append(os.Environ(), "PSModulePath="+filepath.Join(shellDir, "Modules"))
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	// Envie o payload pelo stdin para manter a senha fora dos argumentos e do ambiente.
	payload := make([]byte, base64.StdEncoding.EncodedLen(len(data)))
	base64.StdEncoding.Encode(payload, data)
	defer clear(payload)
	cmd.Stdin = bytes.NewReader(payload)
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("gerar certificado local: %w", ctx.Err())
		}
		return nil, fmt.Errorf("gerar certificado local no Windows: %w", err)
	}
	defer clear(output)
	output = bytes.TrimSpace(output)
	pfx := make([]byte, base64.StdEncoding.DecodedLen(len(output)))
	n, err := base64.StdEncoding.Decode(pfx, output)
	if err != nil || n == 0 {
		clear(pfx)
		return nil, fmt.Errorf("o Windows retornou um PFX inválido")
	}
	return pfx[:n], nil
}

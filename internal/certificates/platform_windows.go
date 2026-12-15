package certificates

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unicode/utf16"

	"github.com/joseluisald/verman/internal/winprocess"
	"golang.org/x/sys/windows"
)

//go:embed inventory.ps1
var inventoryScript string

//go:embed actions.ps1
var actionsScript string

func packActions(payload []byte) (string, error) {
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write([]byte(actionsScript)); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	return "$payload='" + base64.StdEncoding.EncodeToString(payload) + "'\n" +
		"$data=[Convert]::FromBase64String('" + base64.StdEncoding.EncodeToString(compressed.Bytes()) + "')\n" +
		"$stream=[IO.MemoryStream]::new($data); $gzip=[IO.Compression.GZipStream]::new($stream,[IO.Compression.CompressionMode]::Decompress)\n" +
		"$reader=[IO.StreamReader]::new($gzip,[Text.Encoding]::UTF8); & ([ScriptBlock]::Create($reader.ReadToEnd()))", nil
}

func encodedCommand(script string) string {
	wide := utf16.Encode([]rune(script))
	data := make([]byte, 2*len(wide))
	for i, char := range wide {
		binary.LittleEndian.PutUint16(data[2*i:], char)
	}
	return base64.StdEncoding.EncodeToString(data)
}

func powerShell() (system, path string, err error) {
	system, err = windows.GetSystemDirectory()
	return system, filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), err
}

func Read(ctx context.Context) (Inventory, error) {
	system, shell, err := powerShell()
	if err != nil {
		return Inventory{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	process := exec.CommandContext(ctx, shell, "-NoProfile", "-NonInteractive", "-EncodedCommand", encodedCommand(inventoryScript))
	process.Dir = system
	process.Env = append(os.Environ(), "PSModulePath="+filepath.Join(filepath.Dir(shell), "Modules"))
	process.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	output, err := process.Output()
	if err != nil {
		return Inventory{}, fmt.Errorf("consultar certificados do Windows: %w", err)
	}
	var result Inventory
	if err := json.Unmarshal(output, &result); err != nil {
		return Inventory{}, fmt.Errorf("interpretar inventário de certificados: %w", err)
	}
	return result, nil
}

func Apply(ctx context.Context, r Request) error {
	r, err := Normalize(r)
	if err != nil {
		return err
	}
	system, shell, err := powerShell()
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	// O script fixo lê JSON. Senhas são solicitadas no console elevado.
	script, err := packActions(data)
	if err != nil {
		return err
	}
	args := windows.ComposeCommandLine([]string{"-NoLogo", "-NoProfile", "-EncodedCommand", encodedCommand(script)})
	if len(args) > 32000 {
		return fmt.Errorf("a operação excede o tamanho aceito pelo Windows")
	}
	code, err := winprocess.Elevated(shell, args, system)
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return context.Canceled
	}
	if err != nil {
		return fmt.Errorf("abrir operação elevada de certificados: %w", err)
	}
	if code != 0 {
		return fmt.Errorf("a operação de certificado terminou com código %d. Consulte a mensagem exibida na janela do Windows", code)
	}
	return nil
}

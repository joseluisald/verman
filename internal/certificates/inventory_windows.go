package certificates

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
	"unsafe"

	"github.com/joseluisald/verman/internal/winprocess"
	"golang.org/x/sys/windows"
)

// ReadElevated transports the JSON directly to the desktop over a local pipe.
// An elevated process never writes the inventory into a user-controlled file.
func ReadElevated(ctx context.Context) (Inventory, error) {
	system, shell, err := powerShell()
	if err != nil {
		return Inventory{}, err
	}
	if err := ctx.Err(); err != nil {
		return Inventory{}, err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return Inventory{}, err
	}
	name := "verman-certificates-" + hex.EncodeToString(nonce[:])
	path, _ := windows.UTF16PtrFromString(`\\.\pipe\` + name)
	pipe, err := inventoryPipe(path)
	if err != nil {
		return Inventory{}, err
	}
	defer windows.CloseHandle(pipe)

	type reply struct {
		inventory Inventory
		err       error
	}
	response := make(chan reply, 1)
	go func() {
		data, err := readInventoryPipe(pipe)
		var inv Inventory
		if err == nil {
			err = json.Unmarshal(data, &inv)
		}
		response <- reply{inv, err}
	}()

	script := inventoryCommand(name, inventoryScript)
	args := windows.ComposeCommandLine([]string{"-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", encodedCommand(script)})
	code, err := winprocess.Elevated(shell, args, system)
	// Unblock the reader if consent was declined or the child failed before connecting.
	if handle, connectErr := windows.CreateFile(path, windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0); connectErr == nil {
		windows.CloseHandle(handle)
	}
	var result reply
	select {
	case result = <-response:
	case <-time.After(12 * time.Second):
		return Inventory{}, fmt.Errorf("tempo limite para receber a leitura elevada do IIS")
	}
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return Inventory{}, context.Canceled
	}
	if err != nil {
		return Inventory{}, err
	}
	if code != 0 || result.err != nil {
		return Inventory{}, fmt.Errorf("a leitura elevada do IIS não retornou um inventário válido (código %d)", code)
	}
	return result.inventory, nil
}

func inventoryCommand(name, source string) string {
	return "$ErrorActionPreference='Stop'\n" +
		"$json = & {\n" + source + "\n}\n" +
		"$pipe=[IO.Pipes.NamedPipeClientStream]::new('.', '" + name + "', [IO.Pipes.PipeDirection]::Out, [IO.Pipes.PipeOptions]::None, [Security.Principal.TokenImpersonationLevel]::Identification)\n" +
		"$pipe.Connect(10000); $writer=[IO.StreamWriter]::new($pipe,[Text.UTF8Encoding]::new($false)); try { $writer.Write([string]$json) } finally { $writer.Dispose(); $pipe.Dispose() }"
}

func inventoryPipe(path *uint16) (windows.Handle, error) {
	token, err := windows.OpenCurrentProcessToken()
	if err != nil {
		return 0, err
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil {
		return 0, err
	}
	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return 0, err
	}
	attrs := windows.SecurityAttributes{SecurityDescriptor: descriptor}
	attrs.Length = uint32(unsafe.Sizeof(attrs))
	const firstInstance = 0x00080000
	return windows.CreateNamedPipe(path, windows.PIPE_ACCESS_INBOUND|firstInstance, windows.PIPE_REJECT_REMOTE_CLIENTS, 1, 0, 65536, 0, &attrs)
}

func readInventoryPipe(pipe windows.Handle) ([]byte, error) {
	if err := windows.ConnectNamedPipe(pipe, nil); err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		return nil, err
	}
	// A duplicação deixa o chamador responsável pelo handle original.
	var readHandle windows.Handle
	process := windows.CurrentProcess()
	if err := windows.DuplicateHandle(process, pipe, process, &readHandle, 0, false, windows.DUPLICATE_SAME_ACCESS); err != nil {
		return nil, err
	}
	reader := os.NewFile(uintptr(readHandle), "inventário de certificados do Windows")
	defer reader.Close()
	const maxSize = 4 << 20
	data, err := io.ReadAll(io.LimitReader(reader, maxSize+1))
	if len(data) > maxSize {
		return nil, fmt.Errorf("o inventário excede 4 MiB")
	}
	return data, err
}

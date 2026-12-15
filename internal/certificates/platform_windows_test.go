package certificates

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestPackedActionsParseWithoutExecution(t *testing.T) {
	input := Request{Action: "local", Host: "localhost"}
	payload, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	packed, err := packActions(payload)
	if err != nil {
		t.Fatal(err)
	}
	const invoke = "& ([ScriptBlock]::Create($reader.ReadToEnd()))"
	script := strings.Replace(packed, invoke, ""+
		"$parsed=[ScriptBlock]::Create($reader.ReadToEnd()); "+
		"if (!$parsed.ToString().Contains('Get-HostsUpdate')) { exit 2 }; "+
		"$request=[Text.Encoding]::UTF8.GetString([Convert]::FromBase64String($payload)) | ConvertFrom-Json; "+
		"if ($request.action -ne 'local' -or $request.host -ne 'localhost') { exit 3 }; "+
		"'ok'", 1)
	if script == packed {
		t.Fatal("o teste precisa substituir a execução real por análise sintática")
	}
	_, shell, err := powerShell()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-EncodedCommand", encodedCommand(script))
	cmd.Env = append(os.Environ(), "PSModuleAnalysisCachePath="+filepath.Join(t.TempDir(), "modules.cache"))
	output, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(output)) != "ok" {
		t.Fatalf("PowerShell não leu a operação: %s (%v)", output, err)
	}
}

func TestUpdateTemporaryHosts(t *testing.T) {
	begin := strings.Index(actionsScript, "function Read-HostsFile")
	end := strings.Index(actionsScript, "function Get-LocalBinding")
	if begin < 0 || end < begin {
		t.Fatal("funções do hosts ausentes")
	}
	const checks = `
$ErrorActionPreference = 'Stop'
$file = Join-Path $env:VERMAN_TEST_HOSTS_DIR 'hosts'
$hostName = 'wizardforschools-dev.com.br'
$original = [byte[]](239,187,191) + [Text.Encoding]::UTF8.GetBytes("# manutenção" + [char]10 + "192.0.2.1 outro.test")
$original = [byte[]]$original
[IO.File]::WriteAllBytes($file, $original)
$updated = Get-HostsUpdate (Read-HostsFile $file) $hostName
Replace-HostsFile $file $original $updated
$stored = Read-HostsFile $file
if ([Convert]::ToBase64String($stored[0..($original.Length-1)]) -ne [Convert]::ToBase64String($original)) { throw 'Os bytes anteriores mudaram.' }
if ([Text.Encoding]::UTF8.GetString($stored) -notmatch '127\.0\.0\.1\s+wizardforschools-dev\.com\.br') { throw 'Mapeamento ausente.' }
if (Get-HostsUpdate $stored $hostName) { throw 'Mapeamento duplicado.' }
if (Get-HostsUpdate ([Text.Encoding]::ASCII.GetBytes("127.0.0.1 outro.test WIZARDFORSCHOOLS-DEV.COM.BR. # comentário")) $hostName) { throw 'Alias existente ignorado.' }
try { $null = Get-HostsUpdate ([Text.Encoding]::ASCII.GetBytes("192.0.2.1 outro.test $hostName")) $hostName; throw 'Conflicts were accepted.' }
catch { if ($_.Exception.Message -notmatch 'já aponta') { throw } }
try { Replace-HostsFile $file $original $original; throw 'Concurrent updates were overwritten.' }
catch { if ($_.Exception.Message -notmatch 'mudou durante') { throw } }
Replace-HostsFile $file $updated $original
if ([Convert]::ToBase64String((Read-HostsFile $file)) -ne [Convert]::ToBase64String($original)) { throw 'Reversão não preservou os bytes.' }
'ok'
`
	_, shell, err := powerShell()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cmd := exec.Command(shell, "-NoProfile", "-NonInteractive", "-EncodedCommand", encodedCommand(actionsScript[begin:end]+checks))
	cmd.Env = append(os.Environ(), "VERMAN_TEST_HOSTS_DIR="+dir, "PSModuleAnalysisCachePath="+filepath.Join(dir, "modules.cache"))
	out, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(out)) != "ok" {
		var detail []byte
		if failure, ok := err.(*exec.ExitError); ok {
			detail = failure.Stderr
		}
		t.Fatalf("atualizar hosts temporário: %s (%v) %s", out, err, detail)
	}
}

func TestInventoryPipeWithoutElevation(t *testing.T) {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	name := "verman-certificates-test-" + hex.EncodeToString(nonce[:])
	path, _ := windows.UTF16PtrFromString(`\\.\pipe\` + name)
	pipe, err := inventoryPipe(path)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(pipe)
	_, shell, err := powerShell()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	const payload = `{"sites":[{"id":1,"name":"Teste"}]}`
	cmd := exec.CommandContext(ctx, shell, "-NoProfile", "-NonInteractive", "-EncodedCommand",
		encodedCommand(inventoryCommand(name, "'"+payload+"'")))
	cmd.Env = append(os.Environ(), "PSModuleAnalysisCachePath="+filepath.Join(t.TempDir(), "modules.cache"))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	type response struct {
		data []byte
		err  error
	}
	result := make(chan response, 1)
	go func() {
		data, err := readInventoryPipe(pipe)
		result <- response{data, err}
	}()
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	select {
	case reply := <-result:
		if reply.err != nil || string(reply.data) != payload {
			t.Fatalf("o inventário não chegou pelo canal local: %v, %q", reply.err, reply.data)
		}
	case <-ctx.Done():
		t.Fatal("tempo limite ao receber inventário")
	}
}

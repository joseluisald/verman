package certificates

import (
	"context"
	"crypto/x509"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestGeneratePFXWithPrivateKeyAndServerName(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PSModuleAnalysisCachePath", filepath.Join(dir, "modules.cache"))
	const host = "wizardforschools-dev.com.br"
	const password = "test sênha $ segura"
	data, err := Generate(context.Background(), host, password)
	if err != nil {
		t.Fatal(err)
	}
	filename := filepath.Join(dir, "local.pfx")
	if err := os.WriteFile(filename, data, 0600); err != nil {
		t.Fatal(err)
	}
	system, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	const inspect = `
$ErrorActionPreference = 'Stop'
$cert = [Security.Cryptography.X509Certificates.X509Certificate2]::new($env:VERMAN_TEST_PFX, $env:VERMAN_TEST_PASSWORD, 'EphemeralKeySet')
try {
    if (!$cert.HasPrivateKey) { throw 'Private key missing' }
    [Console]::Write([Convert]::ToBase64String($cert.RawData))
} finally { $cert.Dispose() }
`
	cmd := exec.Command(filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", inspect)
	cmd.Env = append(os.Environ(), "VERMAN_TEST_PFX="+filename, "VERMAN_TEST_PASSWORD="+password)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("abrir PFX: %v: %s", err, output)
	}
	der, err := base64.StdEncoding.DecodeString(string(output))
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	if err := cert.VerifyHostname(host); err != nil {
		t.Fatal(err)
	}
	if cert.IsCA || len(cert.ExtKeyUsage) != 1 || cert.ExtKeyUsage[0] != x509.ExtKeyUsageServerAuth {
		t.Fatalf("certificado não está restrito à autenticação de servidor: %v", cert.ExtKeyUsage)
	}
}

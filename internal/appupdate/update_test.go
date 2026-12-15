package appupdate

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCheckAndDownload(t *testing.T) {
	const packageData = "instalador de teste"
	release := Release{
		Version: "0.6.10", Platform: "Windows x64",
		Filename: "Verman-Setup-0.6.10-windows-amd64.exe",
		Bytes:    int64(len(packageData)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(packageData))),
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/downloads/release.json":
			json.NewEncoder(w).Encode(release)
		case "/downloads/" + release.Filename:
			fmt.Fprint(w, packageData)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := Client{site: server.URL, http: server.Client()}

	update, err := client.Check(t.Context(), "0.6.9")
	if err != nil || update == nil || *update != release {
		t.Fatalf("nova versão: %v, %v", update, err)
	}
	for _, current := range []string{"0.6.10", "0.7.0"} {
		if update, err := client.Check(t.Context(), current); err != nil || update != nil {
			t.Fatalf("versão igual ou anterior: %v, %v", update, err)
		}
	}
	dir := t.TempDir()
	path, err := client.Download(t.Context(), release, dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != packageData {
		t.Fatalf("download: %q, %v", got, err)
	}
	bad := release
	bad.SHA256 = strings.Repeat("a", 64)
	if _, err := client.Download(t.Context(), bad, dir); err == nil {
		t.Fatal("baixou instalador com SHA-256 incorreto")
	}
	bad.Filename = "../" + release.Filename
	if _, err := client.Download(t.Context(), bad, dir); err == nil {
		t.Fatal("aceitou caminho de instalador arbitrário")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("arquivos de download: %v, %v", entries, err)
	}
}

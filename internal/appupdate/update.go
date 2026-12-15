package appupdate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joseluisald/verman/internal/installer"
	"github.com/joseluisald/verman/internal/tool"
)

const Site = "https://verman.jlacode.com.br"
const maxInstallerSize = 256 << 20
const tempPattern = "verman-app-update-*.exe"

type Release struct {
	Version  string `json:"version"`
	Platform string `json:"platform"`
	Filename string `json:"filename"`
	Bytes    int64  `json:"bytes"`
	SHA256   string `json:"sha256"`
}

type Client struct {
	site string
	http *http.Client
}

func New() Client {
	return Client{site: Site, http: &http.Client{
		Timeout: 10 * time.Minute,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return fmt.Errorf("o site de atualização redirecionou o download")
		},
	}}
}

func (c Client) open(ctx context.Context, name string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.site+"/downloads/"+name, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Verman Desktop")
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("consultar site oficial: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("site oficial retornou HTTP %d", resp.StatusCode)
	}
	return resp, nil
}

func (r Release) validate() error {
	hash, err := hex.DecodeString(r.SHA256)
	if tool.Validate("node", r.Version) != nil || r.Platform != "Windows x64" ||
		r.Filename != "Verman-Setup-"+r.Version+"-windows-amd64.exe" ||
		r.Bytes <= 0 || r.Bytes > maxInstallerSize || err != nil || len(hash) != sha256.Size {
		return fmt.Errorf("manifesto de atualização inválido")
	}
	return nil
}

func (c Client) Check(ctx context.Context, current string) (*Release, error) {
	if err := tool.Validate("node", current); err != nil {
		return nil, fmt.Errorf("a atualização está disponível para versões empacotadas do Verman")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	resp, err := c.open(ctx, "release.json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	const maxManifest = 64 << 10
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxManifest+1))
	if err != nil {
		return nil, err
	}
	var release Release
	if len(data) > maxManifest || json.Unmarshal(data, &release) != nil {
		return nil, fmt.Errorf("manifesto de atualização inválido")
	}
	if err := release.validate(); err != nil {
		return nil, err
	}
	if !installer.IsNewer("node", release.Version, current) {
		return nil, nil
	}
	return &release, nil
}

func (c Client) Download(ctx context.Context, release Release, dir string) (string, error) {
	if err := release.validate(); err != nil {
		return "", err
	}
	resp, err := c.open(ctx, release.Filename)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.ContentLength >= 0 && resp.ContentLength != release.Bytes {
		return "", fmt.Errorf("tamanho do instalador diverge do manifesto")
	}
	file, err := os.CreateTemp(dir, tempPattern)
	if err != nil {
		return "", err
	}
	path := file.Name()
	keep := false
	defer func() {
		if !keep {
			os.Remove(path)
		}
	}()
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(file, hash), io.LimitReader(resp.Body, release.Bytes+1))
	closeErr := file.Close()
	if err != nil {
		return "", fmt.Errorf("baixar instalador: %w", err)
	}
	if closeErr != nil {
		return "", closeErr
	}
	if written != release.Bytes || !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), release.SHA256) {
		return "", fmt.Errorf("tamanho ou SHA-256 do instalador diverge do manifesto")
	}
	keep = true
	return path, nil
}

func CleanOldDownloads() {
	dir := os.TempDir()
	paths, _ := filepath.Glob(filepath.Join(dir, tempPattern))
	for _, path := range paths {
		info, err := os.Lstat(path)
		if err == nil && info.Mode().IsRegular() && time.Since(info.ModTime()) > 24*time.Hour {
			os.Remove(path)
		}
	}
}

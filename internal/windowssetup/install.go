package windowssetup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/fslock"
	"github.com/joseluisald/verman/internal/installer"
	"github.com/joseluisald/verman/internal/winacme"
	"github.com/joseluisald/verman/softwares"
)

const EventApplying installer.EventKind = "applying_windows"

// Hashes dos instaladores fixos. Os hashes do PHP Manager identificam os MSIs locais fornecidos.
var fixedHashes = map[string]string{
	rewriteID:       "37342FF2F585F263F34F48E9DE59EB1051D61015A8E967DBDE4075716230A32A",
	arrID:           "FB61FDB7101795A34D5129CB37EEE43AB675C7ED76BA3A3B23B039D8C90C2A4B",
	phpManagerID:    "3DCFCA7E208B7B48ED74C2C3194FF3EDB3D3485C41CDC4BF33E0B5DB44AFB557",
	phpManagerX86ID: "8A1301255365CFBDFBF4AE8E1F8BE5FE0069783EA03A7A19BC34A6E914034E55",
	webDeployID:     "7FAC10C9BEF1B9780BD8195CED7874A4F934A9D7C64D5636B861C93572616606",
	odbcID:          "21EF69E4B942F18ACED55FA7C3A8D7263004E113A96690BAC7509645E1B1A310",
	hostingID:       "8C58EE3191A2772E2BCD56784C02F95C1166E029D483A727A4CE8E76CDC4DBF4",
	winACMEID:       winacme.SHA256,
	"vc-2005-x86":   "8648C5FC29C44B9112FE52F9A33F80E7FC42D10F3B5B42B2121542A13E44ADFD",
	"vc-2005-x64":   "4487570BD86E2E1AAC29DB2A1D0A91EB63361FCAAC570808EB327CD4E0E2240D",
	"vc-2008-x86":   "8742BCBF24EF328A72D2A27B693CC7071E38D3BB4B9B44DEC42AA3D2C8D61D92",
	"vc-2008-x64":   "C5E273A4A16AB4D5471E91C7477719A2F45DDADB76C7F98A38FA5074A6838654",
	"vc-2010-x86":   "99DCE3C841CC6028560830F7866C9CE2928C98CF3256892EF8E6CF755147B0D8",
	"vc-2010-x64":   "F3B7A76D84D23F91957AA18456A14B4E90609E4CE8194C5653384ED38DADA6F3",
	"vc-2012-x86":   "B924AD8062EAF4E70437C8BE50FA612162795FF0839479546CE907FFA8D6E386",
	"vc-2012-x64":   "681BE3E5BA9FD3DA02C09D7E565ADFA078640ED66A0D58583EFAD2C1E3CC4064",
	"vc-2013-x86":   "53B605D1100AB0A88B867447BBF9274B5938125024BA01F5105A9E178A3DCDBD",
	"vc-2013-x64":   "A4BBA7701E355AE29C403431F871A537897C363E215CAFE706615E270984F17C",
	"vc-2015-x86":   "12A69AF8623D70026690BA14139BF3793CC76C865759CAD301B207C1793063ED",
	"vc-2015-x64":   "DA66717784C192F1004E856BBCF7B3E13B7BF3EA45932C48E4C9B9A50CA80965",
}

func Install(ctx context.Context, ids []string, phpVersion string, sink installer.EventSink) error {
	if !Supported() {
		return fmt.Errorf("a configuração está disponível para Windows x64")
	}
	requested, err := plan(ids)
	if err != nil {
		return err
	}
	profile, err := config.BaseDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(profile, 0700); err != nil {
		return err
	}
	release, err := fslock.Acquire(ctx, profile, ".windows-setup.lck", false, false)
	if err != nil {
		return fmt.Errorf("bloquear configuração do Windows: %w", err)
	}
	defer release()
	installed := detectInstalled()
	for _, pkg := range requested {
		if pkg.ID == sqlsrvID {
			current, state, unavailable := currentSQLServerTarget()
			if unavailable != "" {
				return errors.New(unavailable)
			}
			if current != phpVersion {
				return fmt.Errorf("a seleção global do PHP mudou. Atualize a detecção e confirme o destino")
			}
			installed[sqlsrvID] = state
		}
	}
	selected, err := installationPlan(ids, installed)
	if err != nil {
		return err
	}
	if len(selected) == 0 {
		return notify(ctx, sink, installer.EventInstalled, "Os componentes selecionados já estão instalados.")
	}
	dir, err := os.MkdirTemp("", "verman-windows-")
	if err != nil {
		return fmt.Errorf("preparar pasta temporária: %w", err)
	}
	defer os.RemoveAll(dir)

	for index, pkg := range selected {
		if pkg.ID == sqlsrvID {
			release, _ := sqlServerReleaseFor(phpVersion)
			pkg.url, pkg.filename = release.url(), release.filename()
			selected[index] = pkg
		}
		if pkg.filename == "" {
			continue
		}
		path := filepath.Join(dir, pkg.filename)
		if err := preparePackage(ctx, sink, pkg, path); err != nil {
			return fmt.Errorf("preparar %s: %w", pkg.Name, err)
		}
		file, err := protectPackage(path)
		if err != nil {
			return fmt.Errorf("proteger %s: %w", pkg.Name, err)
		}
		defer file.Close()
		if err := verifyPackage(ctx, pkg, file); err != nil {
			return fmt.Errorf("validar %s: %w", pkg.Name, err)
		}
	}

	var completed []string
	for _, pkg := range selected {
		if err := notify(ctx, sink, EventApplying, "Instalando "+pkg.Name+". Autorize o Windows se solicitado."); err != nil {
			return err
		}
		restart, err := applyPackage(ctx, pkg, dir, profile, phpVersion)
		if err != nil {
			if len(completed) > 0 {
				return fmt.Errorf("%s: %w. Etapas concluídas: %s", pkg.Name, err, strings.Join(completed, ", "))
			}
			return fmt.Errorf("%s: %w", pkg.Name, err)
		}
		completed = append(completed, pkg.Name)
		if restart {
			message := "Reinicie o Windows. Etapas concluídas: " + strings.Join(completed, ", ")
			if len(completed) < len(selected) {
				return fmt.Errorf("%s. Depois, instale os componentes restantes", message)
			}
			return notify(ctx, sink, installer.EventInstalled, message)
		}
	}
	return notify(ctx, sink, installer.EventInstalled, "Concluído: "+strings.Join(completed, ", "))
}

func notify(ctx context.Context, sink installer.EventSink, kind installer.EventKind, message string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if sink != nil {
		return sink(installer.Event{Kind: kind, Message: message})
	}
	return nil
}

func preparePackage(ctx context.Context, sink installer.EventSink, pkg packageSpec, path string) error {
	if pkg.url != "" {
		if err := notify(ctx, sink, installer.EventDownloading, "Baixando e validando "+pkg.Name); err != nil {
			return err
		}
		return download(ctx, pkg, path)
	}
	if err := notify(ctx, sink, installer.EventDownloading, "Preparando pacote local de "+pkg.Name); err != nil {
		return err
	}
	data, err := softwares.ReadInstaller(pkg.filename)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	return errors.Join(err, file.Close())
}

func download(ctx context.Context, pkg packageSpec, path string) error {
	const maxSize = 128 << 20
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pkg.url, nil)
	if err != nil {
		return err
	}
	if !allowedDownloadURL(pkg, req.URL) {
		return fmt.Errorf("origem de download fora do catálogo oficial")
	}
	client := http.Client{Timeout: 4 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 8 || !allowedDownloadURL(pkg, req.URL) {
			return fmt.Errorf("redirecionamento fora da origem permitida")
		}
		return nil
	}}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var requestError *url.Error
		if errors.As(err, &requestError) {
			return requestError.Err
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("o servidor de download retornou HTTP %d", resp.StatusCode)
	}
	if resp.ContentLength > maxSize {
		return fmt.Errorf("o instalador excede o limite de download")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	size, copyErr := io.Copy(file, io.LimitReader(resp.Body, maxSize+1))
	if err := errors.Join(copyErr, file.Close()); err != nil {
		return err
	}
	if size == 0 || size > maxSize {
		return fmt.Errorf("o instalador tem tamanho inválido")
	}
	return nil
}

func verifyPackage(ctx context.Context, pkg packageSpec, file *os.File) error {
	expected := fixedHashes[pkg.ID]
	if pkg.ID == sqlsrvID {
		for _, release := range sqlServerReleases {
			if pkg.filename == release.filename() {
				expected = release.hash
			}
		}
		if expected == "" {
			return fmt.Errorf("o pacote SQLSRV não tem um SHA-256 no catálogo")
		}
	}
	if expected != "" {
		hash := sha256.New()
		if _, err := io.Copy(hash, file); err != nil {
			return err
		}
		if !strings.EqualFold(expected, hex.EncodeToString(hash.Sum(nil))) {
			return fmt.Errorf("o SHA-256 do instalador difere do catálogo")
		}
		return nil
	}
	return verifyMicrosoft(ctx, file.Name())
}

func allowedDownloadURL(pkg packageSpec, target *url.URL) bool {
	if target.Scheme != "https" || target.User != nil || target.Port() != "" {
		return false
	}
	if pkg.ID == winACMEID || pkg.ID == sqlsrvID {
		return target.Hostname() == "github.com" || target.Hostname() == "release-assets.githubusercontent.com"
	}
	switch target.Hostname() {
	case "aka.ms", "go.microsoft.com", "download.microsoft.com", "download.visualstudio.microsoft.com":
		return true
	case "builds.dotnet.microsoft.com":
		return pkg.ID == hostingID
	}
	return false
}

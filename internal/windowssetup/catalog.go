// Package windowssetup prepara componentes do Windows fora do perfil do Verman.
package windowssetup

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/joseluisald/verman/internal/winacme"
)

const (
	iisID           = "iis"
	rewriteID       = "rewrite"
	arrID           = "arr"
	phpManagerID    = "php-manager"
	phpManagerX86ID = "php-manager-x86"
	webDeployID     = "web-deploy"
	winACMEID       = "win-acme"
	hostingID       = "aspnet-hosting"
	odbcID          = "odbc18"
	sqlsrvID        = "sqlsrv"
	msDownload      = "https://download.microsoft.com/download/"
)

type Component struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Group        string       `json:"group"`
	Detail       string       `json:"detail"`
	Legacy       bool         `json:"legacy"`
	Installation Installation `json:"installation"`
	Unavailable  string       `json:"unavailable,omitempty"`
	PHPVersion   string       `json:"php_version,omitempty"`
}

type Installation struct {
	Installed     bool   `json:"installed"`
	Version       string `json:"version,omitempty"`
	ProvidedByV14 bool   `json:"provided_by_v14,omitempty"`
	Path          string `json:"path,omitempty"`
}

type packageSpec struct {
	Component
	url      string
	filename string
	args     []string
}

func packages() []packageSpec {
	result := []packageSpec{
		{Component{ID: iisID, Name: "IIS com FastCGI", Group: "iis", Detail: "Servidor web e console de gerenciamento"}, "", "", nil},
		{Component{ID: rewriteID, Name: "URL Rewrite 2.1", Group: "iis", Detail: "Regras de URL e redirecionamentos"}, msDownload + "1/2/8/128E2E22-C1B9-44A4-BE2A-5859ED1D4592/rewrite_amd64_en-US.msi", "rewrite_amd64_en-US.msi", nil},
		{Component{ID: arrID, Name: "Application Request Routing 3.0", Group: "iis", Detail: "Proxy reverso · requer URL Rewrite"}, "https://go.microsoft.com/fwlink/?LinkID=615136", "requestRouter_amd64.msi", nil},
		{Component{ID: phpManagerID, Name: "PHP Manager for IIS 2.13 (x64)", Group: "iis", Detail: "Pacote local · recomendado para Windows x64"}, "", "PHPManagerForIIS_x64.msi", nil},
		{Component{ID: phpManagerX86ID, Name: "PHP Manager for IIS 2.13 (x86)", Group: "iis", Detail: "Pacote local · variante de 32 bits"}, "", "PHPManagerForIIS_x86.msi", nil},
		{Component{ID: odbcID, Name: "Microsoft ODBC Driver 18", Group: "extras", Detail: "Drivers x64 e x86 para SQL Server e Azure SQL"}, msDownload + "d624e1c6-293b-4d6f-91b8-6e515a5d6a77/amd64/1033/msodbcsql.msi", "msodbcsql18.msi", nil},
		{Component{ID: sqlsrvID, Name: "SQLSRV e PDO_SQLSRV", Group: "extras", Detail: "Extensões para o PHP NTS x64 selecionado no Verman"}, "", "", nil},
		{Component{ID: webDeployID, Name: "Web Deploy 4.0", Group: "extras", Detail: "Publicação e migração de sites IIS"}, msDownload + "webdeploy_amd64_pt-BR.msi", "webdeploy_amd64_pt-BR.msi", nil},
		{Component{ID: hostingID, Name: "ASP.NET Core Hosting Bundle", Group: "extras", Detail: ".NET 10 LTS e integração com o IIS"}, "https://builds.dotnet.microsoft.com/dotnet/aspnetcore/Runtime/10.0.16/dotnet-hosting-10.0.16-win.exe", "dotnet-hosting-10.0.16-win.exe", []string{"/norestart"}},
		{Component{ID: winACMEID, Name: "win-acme", Group: "extras", Detail: "Cliente ACME portátil para certificados HTTPS"}, winacme.URL, "win-acme.zip", nil},
	}
	for _, release := range []struct {
		id, name, version, url string
		args                   []string
	}{
		{"2005", "2005 SP1", "8.0.61000", msDownload + "8/B/4/8B42259F-5D70-43F4-AC2E-4B208FD8D66A/vcredist_@.EXE", nil},
		{"2008", "2008 SP1", "9.0.30729.5677", msDownload + "5/D/8/5D8C65CB-C849-4025-8E95-C3966CAFD8AE/vcredist_@.exe", []string{"/q", "/norestart"}},
		{"2010", "2010 SP1", "10.0.40219.325", msDownload + "1/6/5/165255E7-1014-4D0A-B094-B6A430A6BFFC/vcredist_@.exe", []string{"/q", "/norestart"}},
		{"2012", "2012 Update 4", "11.0.61030.0", msDownload + "1/6/B/16B06F60-3B20-4FF2-B699-5E9B7962F9AE/VSU_4/vcredist_@.exe", nil},
		{"2013", "2013", "12.0.40664.0", "https://aka.ms/highdpimfc2013@enu", nil},
		{"2015", "2015 Update 3", "14.0.24215.1", msDownload + "6/A/A/6AA4EDFF-645B-48C5-81CC-ED5963AEAD48/vc_redist.@.exe", nil},
		{"v14", "v14 atual", "Visual Studio 2017, 2019, 2022 e 2026", "https://aka.ms/vc14/vc_redist.@.exe", nil},
	} {
		args := release.args
		if args == nil {
			args = []string{"/install", "/passive", "/norestart"}
		}
		for _, arch := range []string{"x86", "x64"} {
			id := "vc-" + release.id + "-" + arch
			name := fmt.Sprintf("Visual C++ %s (%s)", release.name, arch)
			result = append(result, packageSpec{Component{ID: id, Name: name, Group: "vc", Detail: release.version, Legacy: release.id != "v14"}, strings.ReplaceAll(release.url, "@", arch), id + ".exe", args})
		}
	}
	return result
}

func Catalog() []Component {
	installed := detectInstalled()
	var result []Component
	for _, pkg := range packages() {
		item := pkg.Component
		item.Installation = installed[item.ID]
		if item.ID == sqlsrvID {
			item.PHPVersion, item.Installation, item.Unavailable = currentSQLServerTarget()
		}
		result = append(result, item)
	}
	return result
}

func Validate(ids []string) error {
	_, err := plan(ids)
	return err
}

func plan(ids []string) ([]packageSpec, error) {
	return installationPlan(ids, nil)
}

func installationPlan(ids []string, installed map[string]Installation) ([]packageSpec, error) {
	catalog := packages()
	if len(ids) == 0 || len(ids) > len(catalog) {
		return nil, fmt.Errorf("selecione os componentes que deseja instalar")
	}
	known := make(map[string]bool, len(catalog))
	for _, pkg := range catalog {
		known[pkg.ID] = true
	}
	wanted := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !known[id] || wanted[id] {
			return nil, fmt.Errorf("há um componente inválido ou repetido na seleção")
		}
		wanted[id] = true
	}
	for id := range wanted {
		if installed[id].Installed {
			delete(wanted, id)
		}
	}
	for _, arch := range []string{"x86", "x64"} {
		if wanted["vc-2015-"+arch] && wanted["vc-v14-"+arch] {
			return nil, fmt.Errorf("selecione Visual C++ 2015 ou v14 atual para %s", arch)
		}
	}
	if wanted[phpManagerID] && wanted[phpManagerX86ID] {
		return nil, fmt.Errorf("selecione uma arquitetura do PHP Manager for IIS")
	}
	if wanted[arrID] {
		wanted[rewriteID] = true
	}
	if wanted[rewriteID] || wanted[phpManagerID] || wanted[phpManagerX86ID] || wanted[webDeployID] || wanted[hostingID] {
		wanted[iisID] = true
	}
	if wanted[sqlsrvID] {
		wanted[odbcID] = true
	}
	var result []packageSpec
	// Instale as bibliotecas antes das extensões e preserve a ordem das dependências do IIS.
	for _, group := range []string{"vc", "iis", "extras"} {
		for _, pkg := range catalog {
			if pkg.Group == group && wanted[pkg.ID] && !installed[pkg.ID].Installed {
				result = append(result, pkg)
			}
		}
	}
	return result, nil
}

func Supported() bool { return runtime.GOOS == "windows" && runtime.GOARCH == "amd64" }

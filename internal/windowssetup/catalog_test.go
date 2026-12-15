package windowssetup

import (
	"context"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPlanIISDependencies(t *testing.T) {
	items, err := plan([]string{phpManagerID, arrID, "vc-v14-x64"})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	want := []string{"vc-v14-x64", iisID, rewriteID, arrID, phpManagerID}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("ordem de instalação: %v, esperada %v", ids, want)
	}
}

func TestPlanRejectsInvalidSelections(t *testing.T) {
	for _, ids := range [][]string{
		nil, {"https://example.com/setup.msi"}, {iisID, iisID}, {phpManagerID, phpManagerX86ID}, {"vc-2015-x86", "vc-v14-x86"},
	} {
		if _, err := plan(ids); err == nil {
			t.Errorf("seleção inválida aceita: %v", ids)
		}
	}
	items, err := plan([]string{"vc-2005-x86", "vc-v14-x64", "vc-2015-x86"})
	if err != nil || len(items) != 3 {
		t.Fatalf("seleção de redistribuíveis: %v, %v", items, err)
	}
}

func TestCatalogAuthenticatesEveryDownload(t *testing.T) {
	for _, pkg := range packages() {
		if pkg.url == "" {
			continue
		}
		source, err := url.Parse(pkg.url)
		if err != nil || !allowedDownloadURL(pkg, source) {
			t.Fatalf("origem inválida para %s: %s", pkg.ID, pkg.url)
		}
		if pkg.ID == "vc-v14-x86" || pkg.ID == "vc-v14-x64" {
			continue // A distribuição móvel usa assinatura Authenticode.
		}
		hash, err := hex.DecodeString(fixedHashes[pkg.ID])
		if err != nil || len(hash) != 32 {
			t.Errorf("SHA-256 inválido ou ausente para %s", pkg.ID)
		}
	}
	for _, address := range []string{
		"http://download.microsoft.com/setup.exe", "https://download.microsoft.com.example/setup.exe",
		"https://user@download.microsoft.com/setup.exe", "https://github.com/setup.exe",
	} {
		target, err := url.Parse(address)
		if err != nil || allowedDownloadURL(packageSpec{}, target) {
			t.Fatalf("origem não oficial aceita: %s", address)
		}
	}
}

func TestBundledPHPManagerPackages(t *testing.T) {
	for _, id := range []string{phpManagerID, phpManagerX86ID} {
		t.Run(id, func(t *testing.T) {
			items, err := plan([]string{id})
			if err != nil || len(items) != 2 || items[0].ID != iisID || items[1].ID != id || items[1].url != "" {
				t.Fatalf("plano do pacote local: %#v, %v", items, err)
			}
			pkg := items[1]
			path := filepath.Join(t.TempDir(), pkg.filename)
			ctx := context.Background()
			if err := preparePackage(ctx, nil, pkg, path); err != nil {
				t.Fatal(err)
			}
			file, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			if err := verifyPackage(ctx, pkg, file); err != nil {
				t.Fatal(err)
			}
		})
	}
	if got := installerID(registeredInstaller{"PHP Manager 2 for IIS 2.13.0.0", "LeXtudio", "2.13.0.0", "x86"}); got != phpManagerX86ID {
		t.Fatalf("MSI x86 detectado como %q", got)
	}
}

func TestExtrasDependenciesAndSQLServerPackages(t *testing.T) {
	items, err := plan([]string{sqlsrvID, hostingID, webDeployID, winACMEID})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	want := []string{iisID, odbcID, sqlsrvID, webDeployID, hostingID, winACMEID}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("ordem de instalação: %v, esperada %v", ids, want)
	}
	for php, version := range map[string]string{"8.3.40": "5.13.3", "8.4.1": "5.14.0", "8.5.12": "5.14.0", "8.6.1": "5.14.0"} {
		release, ok := sqlServerReleaseFor(php)
		if !ok || release.version != version {
			t.Fatalf("pacote para PHP %s: %#v", php, release)
		}
		sum, err := hex.DecodeString(release.hash)
		source, parseErr := url.Parse(release.url())
		if err != nil || len(sum) != 32 || parseErr != nil || !allowedDownloadURL(packageSpec{Component: Component{ID: sqlsrvID}}, source) {
			t.Errorf("origem ou integridade inválida para o PHP %s", php)
		}
	}
	if _, ok := sqlServerReleaseFor("7.4.33"); ok {
		t.Fatal("SQLSRV aceitou versão sem um pacote compatível")
	}
}

func TestDetectionSkipsInstalledDependenciesAndSeparatesArchitectures(t *testing.T) {
	installed := detectRegistrations([]registeredInstaller{
		{"IIS URL Rewrite Module 2", "Microsoft Corporation", "7.2.1993", "x64"},
		{"Microsoft Application Request Routing 3.0", "Microsoft Corporation", "3.0.05311", "x86"},
		{"PHP Manager 2 for IIS 2.12.0.0", "LeXtudio", "2.12.0.0", "x64"},
		{"Microsoft Visual C++ 2005 Redistributable", "Microsoft Corporation", "8.0.61001", "x86"},
		{"Microsoft Visual C++ 2012 Redistributable (x86) - 11.0.61030", "Microsoft Corporation", "11.0.61030.0", "x86"},
		{"Microsoft Visual C++ 2010  x64 Redistributable - 10.0.40219", "Microsoft Corporation", "10.0.40219", "x64"},
	}, map[string]string{"x64": "v14.52.37025.00", "x86": "v14.44.35211.00"}, true)

	for _, id := range []string{iisID, rewriteID, phpManagerID, "vc-2005-x86", "vc-2012-x86", "vc-2010-x64", "vc-v14-x64"} {
		if !installed[id].Installed {
			t.Errorf("instalação não reconhecida: %s", id)
		}
	}
	if installed["vc-2005-x64"].Installed || installed["vc-v14-x86"].Installed || installed[arrID].Installed {
		t.Fatalf("presença incorreta: %#v", installed)
	}
	if v := installed["vc-v14-x86"].Version; v != "14.44.35211.00" {
		t.Errorf("versão anterior detectada: %q", v)
	}
	if item := installed["vc-2015-x64"]; !item.Installed || !item.ProvidedByV14 {
		t.Errorf("compatibilidade de 2015: %#v", item)
	}
	items, err := installationPlan([]string{arrID, phpManagerID, "vc-v14-x64"}, installed)
	if err != nil || len(items) != 1 || items[0].ID != arrID {
		t.Fatalf("instalação de componentes pendentes: %#v, %v", items, err)
	}
	items, err = installationPlan([]string{rewriteID, "vc-v14-x64"}, installed)
	if err != nil || len(items) != 0 {
		t.Fatalf("componentes instalados deveriam ser ignorados: %#v, %v", items, err)
	}
}

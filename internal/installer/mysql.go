package installer

import (
	"context"
	"fmt"
	"maps"
)

type mysqlProvider struct{}

func (mysqlProvider) Source() string {
	return "https://dev.mysql.com/downloads/mysql/8.4.html?os=3"
}

func (mysqlProvider) List(ctx context.Context, platform Platform) ([]Artifact, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := windowsTarget("mysql", platform); err != nil {
		return nil, err
	}
	// ZIP autenticado com a assinatura Oracle (BCA43417C3B485DD128EC6D4B7B3B788A8D3785C).
	const version = "8.4.13.1"
	const root = "mysql-" + version + "-winx64"
	const url = "https://cdn.mysql.com/Downloads/MySQL-8.4/" + root + ".zip"
	return []Artifact{{
		Language: "mysql", Version: version, Platform: platform, Format: "zip",
		URL: url, ChecksumURL: url + ".asc", ArchiveRoot: root, Variant: "community-lts",
		SHA256: "b96b13299bd0e74deaf543ae77d7aea5dac57bfae24ae30902d8899912a43382",
		Executables: map[string]string{
			"mysql": "bin/mysql.exe", "mysqld": "bin/mysqld.exe",
			"mysqldump": "bin/mysqldump.exe", "mysqladmin": "bin/mysqladmin.exe",
		},
	}}, nil
}

func (p mysqlProvider) Resolve(ctx context.Context, a Artifact) (Artifact, error) {
	items, err := p.List(ctx, a.Platform)
	if err != nil {
		return Artifact{}, err
	}
	if a.Language != "mysql" || a.Version != items[0].Version {
		return Artifact{}, fmt.Errorf("versão MySQL fora do catálogo verificado")
	}
	return items[0], nil
}

func (p mysqlProvider) ValidateArtifact(a Artifact) error {
	want, err := p.Resolve(context.Background(), a)
	if err != nil {
		return err
	}
	if a.URL != want.URL || a.SHA256 != want.SHA256 || a.Format != want.Format ||
		a.ArchiveRoot != want.ArchiveRoot || a.ChecksumURL != want.ChecksumURL ||
		a.Variant != want.Variant || a.Build != "" || a.SHA512 != "" || a.LTS || a.Archived ||
		!maps.Equal(a.Executables, want.Executables) {
		return fmt.Errorf("pacote MySQL diverge do catálogo verificado")
	}
	return nil
}

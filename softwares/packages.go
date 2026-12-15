// Package softwares incorpora os instaladores locais fornecidos com o projeto.
package softwares

import "embed"

//go:embed PHPManagerForIIS_x64.msi PHPManagerForIIS_x86.msi
var packages embed.FS

func ReadInstaller(filename string) ([]byte, error) {
	return packages.ReadFile(filename)
}

package certificates

import (
	"fmt"
	"net/netip"
	"path/filepath"
	"regexp"
	"strings"
)

type Request struct {
	Action     string `json:"action"`
	Host       string `json:"host,omitempty"`
	SiteID     int    `json:"site_id,omitempty"`
	Thumbprint string `json:"thumbprint,omitempty"`
	File       string `json:"file,omitempty"`
}

type Certificate struct {
	Names      []string `json:"names"`
	Thumbprint string   `json:"thumbprint"`
	Expires    string   `json:"expires"`
}

type Site struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Inventory struct {
	Certificates   []Certificate `json:"certificates"`
	Sites          []Site        `json:"sites"`
	IISStatus      string        `json:"iis_status,omitempty"`
	TrustInstalled bool          `json:"trust_installed"`
}

var label = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
var fingerprint = regexp.MustCompile(`^[0-9A-Fa-f]{40}$`)

func Normalize(r Request) (Request, error) {
	switch r.Action {
	case "local":
		r.Host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(r.Host)), ".")
		_, ipErr := netip.ParseAddr(r.Host)
		if len(r.Host) == 0 || len(r.Host) > 253 || ipErr == nil || r.SiteID < 0 {
			return r, fmt.Errorf("informe um hostname DNS e escolha um site válido")
		}
		for _, part := range strings.Split(r.Host, ".") {
			if !label.MatchString(part) {
				return r, fmt.Errorf("hostname inválido: informe um nome como app.test, sem protocolo ou porta")
			}
		}
	case "export":
		ext := strings.ToLower(filepath.Ext(r.File))
		if !filepath.IsAbs(r.File) || (ext != ".pfx" && ext != ".p12") || !fingerprint.MatchString(r.Thumbprint) {
			return r, fmt.Errorf("escolha um certificado local e um arquivo PFX ou P12")
		}
	case "untrust":
	default:
		return r, fmt.Errorf("operação de certificado desconhecida")
	}
	return r, nil
}

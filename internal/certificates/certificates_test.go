package certificates

import "testing"

func TestNormalizeLocalCertificate(t *testing.T) {
	request, err := Normalize(Request{Action: "local", Host: " WizardForSchools-Dev.com.br. ", SiteID: 3})
	if err != nil || request.Host != "wizardforschools-dev.com.br" || request.SiteID != 3 {
		t.Fatalf("solicitação local inesperada: %#v, %v", request, err)
	}
	for _, host := range []string{"", "*.example.com", "127.0.0.1", "example.com & whoami", "example.com:443", "https://example.com", "two hosts.test"} {
		if _, err := Normalize(Request{Action: "local", Host: host}); err == nil {
			t.Errorf("hostname inválido aceito: %q", host)
		}
	}
	if _, err := Normalize(Request{Action: "local", Host: "localhost"}); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"public", "dns", "renew"} {
		if _, err := Normalize(Request{Action: action}); err == nil {
			t.Errorf("operação pública disponível: %s", action)
		}
	}
}

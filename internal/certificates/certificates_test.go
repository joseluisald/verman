package certificates

import "testing"

func TestNormalizeHost(t *testing.T) {
	host, err := NormalizeHost(" WizardForSchools-Dev.com.br. ")
	if err != nil || host != "wizardforschools-dev.com.br" {
		t.Fatalf("hostname inesperado: %q, %v", host, err)
	}
	for _, invalid := range []string{"", "*.example.com", "127.0.0.1", "example.com & whoami", "example.com:443", "https://example.com", "two hosts.test"} {
		if _, err := NormalizeHost(invalid); err == nil {
			t.Errorf("hostname inválido aceito: %q", invalid)
		}
	}
	if _, err := NormalizeHost("localhost"); err != nil {
		t.Fatal(err)
	}
}

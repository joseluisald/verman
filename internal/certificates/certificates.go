package certificates

import (
	"fmt"
	"net/netip"
	"regexp"
	"strings"
)

var label = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

func NormalizeHost(host string) (string, error) {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	_, ipErr := netip.ParseAddr(host)
	if len(host) > 253 || ipErr == nil {
		return "", fmt.Errorf("informe um nome DNS, como meuapp.test")
	}
	for _, part := range strings.Split(host, ".") {
		if !label.MatchString(part) {
			return "", fmt.Errorf("informe um nome DNS, como meuapp.test, sem protocolo ou porta")
		}
	}
	return host, nil
}

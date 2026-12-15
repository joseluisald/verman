//go:build !windows

package certificates

import (
	"context"
	"errors"
)

func Generate(context.Context, string, string) ([]byte, error) {
	return nil, errors.New("a geração de PFX está disponível no Windows")
}

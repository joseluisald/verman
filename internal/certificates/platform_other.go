//go:build !windows

package certificates

import (
	"context"
	"errors"
)

var errPlatform = errors.New("o gerenciamento de certificados e IIS está disponível no Windows")

func Read(context.Context) (Inventory, error)         { return Inventory{}, errPlatform }
func ReadElevated(context.Context) (Inventory, error) { return Inventory{}, errPlatform }
func Apply(context.Context, Request) error            { return errPlatform }

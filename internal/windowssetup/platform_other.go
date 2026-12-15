//go:build !windows

package windowssetup

import (
	"context"
	"errors"
	"os"
)

var errUnsupported = errors.New("a configuração está disponível para Windows x64")

func detectInstalled() map[string]Installation { return nil }

func apply(context.Context, packageSpec, string) (bool, error) { return false, errUnsupported }
func verifyMicrosoft(context.Context, string) error            { return errUnsupported }
func protectPackage(string) (*os.File, error)                  { return nil, errUnsupported }

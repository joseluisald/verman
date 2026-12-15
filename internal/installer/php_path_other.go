//go:build !windows

package installer

import "path/filepath"

func phpExtensionDir(final string) ([]byte, error) {
	return phpINIPath(final, "ext")
}

func phpINIPath(final, relative string) ([]byte, error) {
	return []byte(filepath.ToSlash(filepath.Join(final, relative))), nil
}

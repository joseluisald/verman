package installer

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsPackageZIPSeparators(t *testing.T) {
	t.Setenv("GODEBUG", "zipinsecurepath=0")
	for _, tc := range []struct {
		name  string
		valid bool
	}{{`Scripts\README.txt`, true}, {`Scripts\..\escape.txt`, false}, {`C:\escape.txt`, false}, {`\\host\share\escape.txt`, false}} {
		t.Run(tc.name, func(t *testing.T) {
			archive := filepath.Join(t.TempDir(), "package.zip")
			file, err := os.Create(archive)
			if err != nil {
				t.Fatal(err)
			}
			writer := zip.NewWriter(file)
			entry, err := writer.Create(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := entry.Write([]byte("example")); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			dest := t.TempDir()
			err = ExtractWindowsPackageZIP(context.Background(), archive, dest, "")
			if (err == nil) != tc.valid {
				t.Fatalf("extração de %q: %v", tc.name, err)
			}
			if tc.valid {
				data, err := os.ReadFile(filepath.Join(dest, "Scripts", "README.txt"))
				if err != nil || string(data) != "example" {
					t.Fatalf("entrada não foi extraída: %q, %v", data, err)
				}
			}
		})
	}
}

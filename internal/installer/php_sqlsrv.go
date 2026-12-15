package installer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/joseluisald/verman/internal/config"
	"github.com/joseluisald/verman/internal/durable"
	"github.com/joseluisald/verman/internal/tool"
)

const sqlsrvINI = "conf.d/40-verman-sqlsrv.ini"

func phpSQLServerFiles(root, php, driver string) ([2]string, []byte, error) {
	var files [2]string
	if err := tool.Validate("php", php); err != nil {
		return files, nil, err
	}
	if err := tool.Validate("php", driver); err != nil {
		return files, nil, err
	}
	parts := strings.Split(php, ".")
	suffix := parts[0] + parts[1] + "_nts_x64.dll"
	content := []byte("; SQLSRV " + driver + " · Verman\n")
	for i, name := range []string{"php_sqlsrv_", "php_pdo_sqlsrv_"} {
		relative := filepath.Join("conf.d", "verman-sqlsrv-"+driver, name+suffix)
		path, err := phpINIPath(root, relative)
		if err != nil {
			return files, nil, err
		}
		if bytes.Contains(path, []byte("${")) || bytes.ContainsAny(path, "\"\r\n") {
			return files, nil, fmt.Errorf("o caminho do PHP contém caracteres incompatíveis com o arquivo INI")
		}
		files[i] = relative
		content = append(content, "extension=\""...)
		content = append(content, path...)
		content = append(content, "\"\n"...)
	}
	return files, content, nil
}

func PHPSQLServerInstalled(php, driver string) bool {
	root, err := config.InstallDir("php", php)
	if err != nil {
		return false
	}
	files, content, err := phpSQLServerFiles(root, php, driver)
	if err != nil {
		return false
	}
	directory, err := os.OpenRoot(root)
	if err != nil {
		return false
	}
	defer directory.Close()
	info, err := directory.Lstat(sqlsrvINI)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(content)) {
		return false
	}
	current, err := directory.ReadFile(sqlsrvINI)
	if err != nil || !bytes.Equal(content, current) {
		return false
	}
	for _, file := range files {
		info, err := directory.Lstat(file)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return false
		}
	}
	return true
}

// PHPExternalSQLServerStatus reconhece as diretivas convencionais sem executar
// o PHP. Uma configuração personalizada permanece sob controle do usuário.
func PHPExternalSQLServerStatus(php string) (installed, configured bool) {
	path, err := config.InstallDir("php", php)
	if err != nil {
		return false, false
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return false, false
	}
	defer root.Close()
	files := []string{"php.ini"}
	if conf, err := root.Open("conf.d"); err == nil {
		entries, _ := conf.ReadDir(256)
		conf.Close()
		for _, entry := range entries {
			if name := entry.Name(); strings.HasSuffix(strings.ToLower(name), ".ini") && name != filepath.Base(sqlsrvINI) {
				files = append(files, filepath.Join("conf.d", name))
			}
		}
	}
	found := make(map[string]bool)
	for _, name := range files {
		info, err := root.Lstat(name)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
			continue
		}
		file, err := root.Open(name)
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(file, 1<<20))
		file.Close()
		if err != nil {
			continue
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
			if !strings.EqualFold(strings.TrimSpace(key), "extension") {
				continue
			}
			value, _, _ = strings.Cut(value, ";")
			value = strings.Trim(strings.TrimSpace(value), "\"'")
			base := strings.ToLower(filepath.Base(value))
			module := strings.TrimSuffix(strings.TrimPrefix(base, "php_"), ".dll")
			for _, kind := range []string{"sqlsrv", "pdo_sqlsrv"} {
				if module != kind && !strings.HasPrefix(module, kind+"_") {
					continue
				}
				configured = true
				candidate := value
				if filepath.Ext(candidate) == "" {
					candidate = "php_" + kind + ".dll"
				}
				if !filepath.IsAbs(candidate) {
					if !filepath.IsLocal(candidate) {
						continue
					}
					candidate = filepath.Join(path, "ext", candidate)
				}
				if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
					found[kind] = true
				}
			}
		}
	}
	return found["sqlsrv"] && found["pdo_sqlsrv"], configured
}

// InstallPHPSQLServer publica duas DLLs autenticadas e um INI na área mutável
// do PHP selecionado, usando o mesmo bloqueio de reparo, remoção e execução.
func InstallPHPSQLServer(ctx context.Context, php, driver, source string) error {
	root, err := config.InstallDir("php", php)
	if err != nil {
		return err
	}
	parent, err := os.OpenRoot(filepath.Dir(root))
	if err != nil {
		return err
	}
	defer parent.Close()
	unlock, err := lockVersion(parent, "php", php)
	if err != nil {
		return err
	}
	defer unlock()
	if _, err := ReadMetadata("php", php); err != nil {
		return err
	}
	directory, err := parent.OpenRoot(php)
	if err != nil {
		return err
	}
	defer directory.Close()
	if info, err := directory.Lstat("conf.d"); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("a pasta conf.d do PHP está ausente ou não é um diretório regular")
	}
	if PHPSQLServerInstalled(php, driver) {
		return nil
	}
	if installed, configured := PHPExternalSQLServerStatus(php); installed {
		return nil
	} else if configured {
		return fmt.Errorf("o PHP já tem diretivas SQLSRV personalizadas. Confira o php.ini e a pasta conf.d")
	}
	if _, err := directory.Lstat(sqlsrvINI); !os.IsNotExist(err) {
		return fmt.Errorf("há uma configuração SQLSRV no destino. Confira %s antes de instalar", sqlsrvINI)
	}
	files, content, err := phpSQLServerFiles(root, php, driver)
	if err != nil {
		return err
	}
	temp, err := os.MkdirTemp(filepath.Join(root, "conf.d"), ".sqlsrv-")
	if err != nil {
		return err
	}
	stage := filepath.Join("conf.d", filepath.Base(temp))
	defer directory.RemoveAll(stage)
	payload := filepath.Join(stage, "dll")
	if err := directory.Mkdir(payload, 0700); err != nil {
		return err
	}
	args := []string{"-n"}
	for _, dest := range files {
		name := filepath.Base(dest)
		data, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			return fmt.Errorf("DLL oficial %s ausente: %w", name, err)
		}
		if len(data) == 0 || len(data) > 8<<20 {
			return fmt.Errorf("DLL de tamanho inválido: %s", name)
		}
		staged := filepath.Join(payload, name)
		if err := directory.WriteFile(staged, data, 0600); err != nil {
			return err
		}
		args = append(args, "-d", "extension=\""+filepath.ToSlash(filepath.Join(root, staged))+"\"")
	}
	args = append(args, "-r", "exit(extension_loaded('sqlsrv') && extension_loaded('pdo_sqlsrv') ? 0 : 1);")
	if _, err := runRuntime(ctx, root, "php.exe", args...); err != nil {
		return fmt.Errorf("o PHP %s não carregou as extensões: %w", php, err)
	}
	if err := durable.WriteContext(ctx, filepath.Join(temp, "activate.ini"), content, 0600); err != nil {
		return err
	}
	destDir := filepath.Dir(files[0])
	published := false
	if _, err := directory.Lstat(destDir); os.IsNotExist(err) {
		if err := directory.Rename(payload, destDir); err != nil {
			return fmt.Errorf("publicar DLLs SQLSRV: %w", err)
		}
		published = true
	} else if err != nil {
		return err
	} else {
		// Retome após uma interrupção entre a publicação das DLLs e do INI.
		for _, dest := range files {
			expected, err := directory.ReadFile(filepath.Join(payload, filepath.Base(dest)))
			if err != nil {
				return err
			}
			info, err := directory.Lstat(dest)
			if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(expected)) {
				return fmt.Errorf("a pasta SQLSRV existente tem conteúdo diferente do pacote validado")
			}
			actual, err := directory.ReadFile(dest)
			if err != nil || !bytes.Equal(actual, expected) {
				return fmt.Errorf("a pasta SQLSRV existente tem conteúdo diferente do pacote validado")
			}
		}
	}
	if err := directory.Link(filepath.Join(stage, "activate.ini"), sqlsrvINI); err != nil {
		if published {
			return errors.Join(err, directory.RemoveAll(destDir))
		}
		return err
	}
	return nil
}

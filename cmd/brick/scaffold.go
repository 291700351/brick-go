package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

//go:generate go run ./internal/pack -out scaffold.tar.gz

// scaffoldGz 是"新项目骨架"：只有模板与构建脚本，不含基础库源码。
// 基础库是已发布的 module，新项目用 go.mod 依赖它们，所以这里不需要复制代码。
//
//go:embed scaffold.tar.gz
var scaffoldGz []byte

// extractScaffold 把内嵌骨架解到 dst。
func extractScaffold(dst string) error {
	return extractTarGz(scaffoldGz, dst)
}

func extractTarGz(data []byte, dst string) (retErr error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("读 gzip: %w", err)
	}
	defer func() {
		if err := gz.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("关闭 gzip: %w", err))
		}
	}()

	root, err := os.OpenRoot(dst)
	if err != nil {
		return fmt.Errorf("打开目标目录 %s: %w", dst, err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("关闭目标目录 %s: %w", dst, err))
		}
	}()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("读 tar: %w", err)
		}

		name := strings.TrimPrefix(hdr.Name, "./")
		name = strings.TrimSuffix(name, "/")
		if name == "" || name == "." {
			continue
		}
		// fs.ValidPath rejects absolute paths and parent-directory components.
		localName := filepath.FromSlash(name)
		if !fs.ValidPath(name) || !filepath.IsLocal(localName) || filepath.VolumeName(localName) != "" {
			return fmt.Errorf("骨架里有非法路径 %q", hdr.Name)
		}

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := root.MkdirAll(name, 0o755); err != nil {
				return fmt.Errorf("创建骨架目录 %q: %w", name, err)
			}
		case tar.TypeReg:
			if dir := path.Dir(name); dir != "." {
				if err := root.MkdirAll(dir, 0o755); err != nil {
					return fmt.Errorf("创建骨架目录 %q: %w", dir, err)
				}
			}
			perm := fs.FileMode(hdr.Mode) & 0o777
			if perm == 0 {
				perm = 0o644
			}
			f, err := root.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
			if err != nil {
				return fmt.Errorf("创建骨架文件 %q: %w", name, err)
			}
			_, copyErr := io.Copy(f, tr)
			closeErr := f.Close()
			if copyErr != nil {
				copyErr = fmt.Errorf("写入骨架文件 %q: %w", name, copyErr)
			}
			if closeErr != nil {
				closeErr = fmt.Errorf("关闭骨架文件 %q: %w", name, closeErr)
			}
			if err := errors.Join(copyErr, closeErr); err != nil {
				return err
			}
		default:
			// 符号链接、设备文件等一律忽略
		}
	}
}

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"io/fs"
	"os"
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

func extractTarGz(data []byte, dst string) error {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("读 gzip: %w", err)
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("读 tar: %w", err)
		}

		name := strings.TrimPrefix(filepath.ToSlash(hdr.Name), "./")
		if name == "" || name == "." {
			continue
		}
		// 防目录穿越：包内路径不能跳出目标目录
		if strings.Contains(name, "..") || filepath.IsAbs(name) {
			return fmt.Errorf("骨架里有非法路径 %q", hdr.Name)
		}
		path := filepath.Join(dst, filepath.FromSlash(name))

		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			perm := fs.FileMode(hdr.Mode) & 0o777
			if perm == 0 {
				perm = 0o644
			}
			f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		default:
			// 符号链接、设备文件等一律忽略
		}
	}
}

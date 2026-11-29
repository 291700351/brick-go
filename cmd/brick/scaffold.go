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

// scaffoldGz 是整份脚手架（去掉 .git 与 cmd/ 后的仓库快照）。
// 用 embed 而不是运行时去 GitHub 拉：装好二进制就能离线建项目。
//
//go:embed scaffold.tar.gz
var scaffoldGz []byte

// extractScaffold 把内嵌脚手架解到 dst。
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
			return fmt.Errorf("脚手架里有非法路径 %q", hdr.Name)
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

// oldModuleOf 从 pkg/xerr/go.mod 反推脚手架原来的 module 前缀。
// 这样即使本仓库改过名，派生出来的项目也能正确替换。
func oldModuleOf(dir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, "pkg", "xerr", "go.mod"))
	if err != nil {
		return "", fmt.Errorf("读 pkg/xerr/go.mod: %w", err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			mod := strings.TrimSpace(strings.TrimPrefix(line, "module "))
			if !strings.HasSuffix(mod, "/pkg/xerr") {
				return "", fmt.Errorf("pkg/xerr 的 module 是 %q，预期以 /pkg/xerr 结尾", mod)
			}
			return strings.TrimSuffix(mod, "/pkg/xerr"), nil
		}
	}
	return "", fmt.Errorf("pkg/xerr/go.mod 里没有 module 声明")
}

// replaceModule 把目录下所有文本文件里的 old 全换成 new，返回改动的文件数。
// 只动文本扩展名，二进制（图片、tar.gz）跳过，避免误改。
func replaceModule(dir, old, new string) (int, error) {
	changed := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !isTextFile(d.Name()) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Size() > 2<<20 { // 2MB 以上的文本不碰
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if !bytes.Contains(b, []byte(old)) {
			return nil
		}
		nb := bytes.ReplaceAll(b, []byte(old), []byte(new))
		perm := info.Mode().Perm()
		if perm == 0 {
			perm = 0o644
		}
		if err := os.WriteFile(p, nb, perm); err != nil {
			return err
		}
		changed++
		return nil
	})
	return changed, err
}

func isTextFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".go", ".mod", ".sum", ".tpl", ".api", ".md", ".sh", ".yaml", ".yml",
		".json", ".txt", ".work", ".gitignore", ".gitattributes", ".conf":
		return true
	}
	switch name {
	case "Makefile", "LICENSE":
		return true
	}
	return false
}

// dropExample 删掉 apps/ 示例，并从 go.work 摘掉对应 use 行（否则 go 工具链会报目录不存在）。
func dropExample(dir string) error {
	if err := os.RemoveAll(filepath.Join(dir, "apps")); err != nil {
		return err
	}
	p := filepath.Join(dir, "go.work")
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	out := lines[:0]
	for _, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "./apps/") {
			continue
		}
		out = append(out, line)
	}
	return os.WriteFile(p, []byte(strings.Join(out, "\n")), 0o644)
}

// copyTree 把本地仓库目录复制到 dst（--from 用），排除 .git / cmd / bin / _gentmp。
func copyTree(src, dst string) error {
	src, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "cmd", "bin", "_gentmp":
				return fs.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		perm := info.Mode().Perm()
		if perm == 0 {
			perm = 0o644
		}
		out, err := os.OpenFile(filepath.Join(dst, rel), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}

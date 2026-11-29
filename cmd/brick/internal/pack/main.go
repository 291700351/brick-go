// pack 把仓库里的脚手架内容打成一个 tar.gz，供 cmd/brick 嵌入二进制。
//
//	go generate ./...        # 在 cmd/brick 下，由 scaffold.go 里的 go:generate 触发
//	go run ./internal/pack   # 手动重打
//
// 排除：.git、cmd/（CLI 自己不进脚手架）、*/bin、_gentmp、*.log。
// go.work 会被重写（去掉 ./cmd/brick），否则派生出来的项目会引用一个不存在的目录。
package main

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func main() {
	out := flagValue("-out", "scaffold.tar.gz")
	root, err := findRoot()
	if err != nil {
		log.Fatalf("定位仓库根: %v", err)
	}

	tmp, err := os.CreateTemp("", "brick-scaffold-*.tar.gz")
	if err != nil {
		log.Fatalf("建临时文件: %v", err)
	}
	defer os.Remove(tmp.Name())

	if err := writeTarGz(tmp, root); err != nil {
		log.Fatalf("打包: %v", err)
	}
	if err := tmp.Close(); err != nil {
		log.Fatalf("关闭: %v", err)
	}

	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		log.Fatalf("建输出目录: %v", err)
	}
	if err := copyFile(tmp.Name(), out); err != nil {
		log.Fatalf("写出 %s: %v", out, err)
	}

	st, _ := os.Stat(out)
	fmt.Printf("packed %s (%d KB, root=%s)\n", out, st.Size()/1024, root)
}

func flagValue(name, def string) string {
	for i, a := range os.Args[1:] {
		if a == name && i+2 < len(os.Args) {
			return os.Args[i+2]
		}
		if strings.HasPrefix(a, name+"=") {
			return strings.TrimPrefix(a, name+"=")
		}
	}
	return def
}

// findRoot 从当前目录向上找含 pkg/xerr/go.mod 的仓库根。
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "pkg", "xerr", "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("从 %s 向上没找到仓库根（缺 pkg/xerr/go.mod）", dir)
		}
		dir = parent
	}
}

func skip(rel string) bool {
	base := filepath.Base(rel)
	switch {
	case rel == ".git" || strings.HasPrefix(rel, ".git/"), strings.HasPrefix(rel, ".git"+string(filepath.Separator)):
		return true
	case strings.HasPrefix(rel, "cmd"), rel == "cmd": // CLI 自身不进脚手架
		return true
	case base == "bin" || base == "_gentmp":
		return true
	case strings.HasPrefix(base, ".") && base != ".gitignore" && base != ".gitattributes":
		// .idea / .vscode / .DS_Store 这类编辑器与系统垃圾不进脚手架
		return true
	case strings.HasSuffix(base, ".log"):
		return true
	}
	return false
}

func writeTarGz(w io.Writer, root string) error {
	gz := gzip.NewWriter(w)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()

	type entry struct {
		rel  string
		info fs.FileInfo
	}
	var entries []entry
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil // 根目录本身要进去
		}
		if skip(rel) {
			if info.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		// 符号链接等一律跳过：脚手架里不该有，带上也会在 Windows 上炸
		if !info.Mode().IsRegular() && !info.IsDir() {
			return nil
		}
		entries = append(entries, entry{rel: rel, info: info})
		return nil
	})
	if err != nil {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].rel < entries[j].rel })

	epoch := time.Unix(0, 0)
	for _, e := range entries {
		var body []byte
		name := e.rel
		mode := int64(e.info.Mode().Perm())

		if e.info.IsDir() {
			name += "/"
		} else {
			if e.rel == "go.work" {
				b, err := rewriteGoWork(filepath.Join(root, e.rel))
				if err != nil {
					return err
				}
				body = b
			} else {
				b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(e.rel)))
				if err != nil {
					return err
				}
				body = b
			}
		}

		hdr := &tar.Header{
			Name:    name,
			Mode:    mode,
			ModTime: epoch, // 固定时间戳：同样内容打出同样的包
			Size:    int64(len(body)),
		}
		if e.info.IsDir() {
			hdr.Typeflag = tar.TypeDir
			hdr.Size = 0
		} else {
			hdr.Typeflag = tar.TypeReg
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if len(body) > 0 {
			if _, err := tw.Write(body); err != nil {
				return err
			}
		}
	}
	return nil
}

// rewriteGoWork 去掉 CLI 自己的 use 行，派生项目里不该有 cmd/brick。
func rewriteGoWork(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(b), "\n")
	out := lines[:0]
	for _, line := range lines {
		if strings.TrimSpace(line) == "./cmd/brick" {
			continue
		}
		out = append(out, line)
	}
	return []byte(strings.Join(out, "\n")), nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

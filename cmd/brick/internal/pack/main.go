// pack 把"新项目骨架"打成 tar.gz，供 cmd/brick 内嵌进二进制。
//
//	go generate ./...        # 在 cmd/brick 下，由 scaffold.go 的 go:generate 触发
//	go run ./internal/pack   # 手动重打
//
// 只打两类东西：
//
//	cmd/brick/skeleton/**  ->  项目骨架（Makefile、.gitignore、go.work、示例 API）
//	template/**            ->  goctl 模板（api / model / ...）
//
// 基础库 pkg/* 故意**不打进去**：它们是已发布的 Go module，新项目通过 go.mod 依赖，
// 不需要也不应该复制一份源码。业务代码（apps/）同理不带。
package main

import (
	"archive/tar"
	"compress/gzip"
	"errors"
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

// 固定时间戳：同一份内容每次打出来的字节一致，便于比对
var epoch = time.Unix(0, 0)

func main() {
	out := flagValue("-out", "scaffold.tar.gz")
	root, err := findRoot()
	if err != nil {
		log.Fatalf("定位仓库根: %v", err)
	}

	entries, err := collect(root)
	if err != nil {
		log.Fatalf("收集骨架: %v", err)
	}
	if err := validate(entries); err != nil {
		log.Fatalf("骨架不完整: %v", err)
	}

	tmp, err := os.CreateTemp("", "brick-scaffold-*.tar.gz")
	if err != nil {
		log.Fatalf("建临时文件: %v", err)
	}
	defer func(name string) {
		err := os.Remove(name)
		if err != nil {
			log.Printf("删除临时文件 %s: %v", name, err)
		}
	}(tmp.Name())

	if err := writeTarGz(tmp, entries); err != nil {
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
	_, _ = fmt.Printf("packed %s (%d KB, %d entries, root=%s)\n", out, st.Size()/1024, len(entries), root)
}

type entry struct {
	arc  string // 包内路径（slash 分隔）
	dir  bool
	mode fs.FileMode
	from string // 磁盘源路径；目录为空
}

func collect(root string) ([]entry, error) {
	var out []entry
	add := func(base, prefix string) error {
		return filepath.WalkDir(base, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(base, p)
			if err != nil {
				return err
			}
			if rel == "." {
				return nil
			}
			switch d.Name() {
			case ".git", "bin", "_gentmp":
				if d.IsDir() {
					return fs.SkipDir
				}
			}
			if !d.Type().IsRegular() && !d.IsDir() {
				return nil // 符号链接等一律不进包
			}
			arc := filepath.ToSlash(filepath.Join(prefix, rel))
			if d.IsDir() {
				out = append(out, entry{arc: arc + "/", dir: true})
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			out = append(out, entry{arc: arc, mode: info.Mode().Perm(), from: p})
			return nil
		})
	}
	if err := add(filepath.Join(root, "cmd", "brick", "skeleton"), ""); err != nil {
		return nil, err
	}
	if err := add(filepath.Join(root, "template"), "template"); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].arc < out[j].arc })
	return out, nil
}

// validate 挡住"骨架漏了关键文件"这种低级错误——那种错误往往发布后才被发现。
func validate(entries []entry) error {
	want := []string{
		"Makefile",
		".gitignore",
		"go.work",
		"README.md",
		"apis/README.md",
		"template/api/context.tpl",
		"template/api/handler.tpl",
		"template/api/integration_test.tpl",
		"template/api/main.tpl",
		"template/rpc/main.tpl",
		"template/model",
	}
	have := make(map[string]bool, len(entries))
	for _, e := range entries {
		have[e.arc] = true
	}
	var missing []string
	for _, w := range want {
		if !have[w] && !have[w+"/"] {
			missing = append(missing, w)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("缺少 %v", missing)
	}
	// 反向检查：基础库与业务代码不该进骨架
	for _, e := range entries {
		for _, bad := range []string{"pkg/", "apps/", "cmd/"} {
			if strings.HasPrefix(e.arc, bad) {
				return fmt.Errorf("骨架里不该有 %s（%s）", bad, e.arc)
			}
		}
	}
	return nil
}

func writeTarGz(dst io.Writer, entries []entry) error {
	gz := gzip.NewWriter(dst)
	tw := tar.NewWriter(gz)

	for _, e := range entries {
		if e.dir {
			if err := tw.WriteHeader(&tar.Header{
				Name:     e.arc,
				Typeflag: tar.TypeDir,
				Mode:     0o755,
				ModTime:  epoch,
			}); err != nil {
				return err
			}
			continue
		}
		b, err := os.ReadFile(e.from)
		if err != nil {
			return err
		}
		perm := int64(e.mode)
		if perm == 0 {
			perm = 0o644
		}
		if err := tw.WriteHeader(&tar.Header{
			Name:     e.arc,
			Typeflag: tar.TypeReg,
			Mode:     perm,
			Size:     int64(len(b)),
			ModTime:  epoch,
		}); err != nil {
			return err
		}
		if _, err := tw.Write(b); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

// findRoot 从当前目录往上找同时含 template/api 与 cmd/brick/skeleton 的仓库根。
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if isFile(filepath.Join(dir, "cmd", "brick", "skeleton", "Makefile")) &&
			isFile(filepath.Join(dir, "template", "api", "handler.tpl")) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("从 %s 向上没找到仓库根（需要 template/api 与 cmd/brick/skeleton）", dir)
		}
		dir = parent
	}
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func copyFile(src, dst string) (retErr error) {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("打开源文件 %s: %w", src, err)
	}
	defer func() {
		if err := in.Close(); err != nil {
			retErr = errors.Join(retErr, fmt.Errorf("关闭源文件 %s: %w", src, err))
		}
	}()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("打开目标文件 %s: %w", dst, err)
	}
	_, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		copyErr = fmt.Errorf("复制到 %s: %w", dst, copyErr)
	}
	if closeErr != nil {
		closeErr = fmt.Errorf("关闭目标文件 %s: %w", dst, closeErr)
	}
	return errors.Join(copyErr, closeErr)
}

func flagValue(name, def string) string {
	for i, a := range os.Args[1:] {
		if a == name && i+2 < len(os.Args) {
			return os.Args[i+2]
		}
		if after, ok := strings.CutPrefix(a, name+"="); ok {
			return after
		}
	}
	return def
}

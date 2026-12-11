package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tarGz 造一个测试用的包；name 以 / 结尾当目录。
func tarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		hdr := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(body))}
		if strings.HasSuffix(name, "/") {
			hdr.Typeflag = tar.TypeDir
			hdr.Size = 0
		} else {
			hdr.Typeflag = tar.TypeReg
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatalf("写 header: %v", err)
		}
		if hdr.Size > 0 {
			if _, err := tw.Write([]byte(body)); err != nil {
				t.Fatalf("写内容: %v", err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtractTarGz(t *testing.T) {
	data := tarGz(t, map[string]string{
		"Makefile/":           "",
		"Makefile/Makefile":   "all:\n",
		"files/apis/user.api": "syntax = \"v1\"\n",
		"..hidden.txt":        "valid filename\n",
	})
	dst := t.TempDir()
	if err := extractTarGz(data, dst); err != nil {
		t.Fatalf("解压: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dst, "files", "apis", "user.api"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "syntax = \"v1\"\n" {
		t.Fatalf("内容不对: %q", b)
	}
	b, err = os.ReadFile(filepath.Join(dst, "..hidden.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "valid filename\n" {
		t.Fatalf("合法的 .. 前缀文件名内容不对: %q", b)
	}
}

func TestExtractTarGz_RejectsEscape(t *testing.T) {
	data := tarGz(t, map[string]string{"../evil.txt": "boom"})
	if err := extractTarGz(data, t.TempDir()); err == nil {
		t.Fatal("路径穿越应该被拒绝")
	}
}

func TestExtractTarGz_RejectsSymlinkEscape(t *testing.T) {
	dst := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dst, "link")); err != nil {
		t.Skipf("创建符号链接失败: %v", err)
	}

	data := tarGz(t, map[string]string{"link/escaped.txt": "outside"})
	if err := extractTarGz(data, dst); err == nil {
		t.Fatal("不应跟随目标目录中的符号链接写出目标目录")
	}
	if _, err := os.Stat(filepath.Join(outside, "escaped.txt")); !os.IsNotExist(err) {
		t.Fatalf("目标目录外出现文件，stat error=%v", err)
	}
}

// 内嵌骨架必须包含新项目跑起来需要的东西，且不能把基础库/业务代码打进来。
func TestScaffold_HasSkeletonOnly(t *testing.T) {
	dst := t.TempDir()
	if err := extractScaffold(dst); err != nil {
		t.Fatalf("解压内嵌骨架: %v", err)
	}

	want := []string{
		"Makefile",
		".gitignore",
		"go.work",
		"README.md",
		"apis/README.md",
		"template/api/handler.tpl",
		"template/api/context.tpl",
		"template/api/integration_test.tpl",
		"template/api/main.tpl",
		"template/rpc/main.tpl",
		"template/model",
	}
	for _, p := range want {
		if _, err := os.Stat(filepath.Join(dst, filepath.FromSlash(p))); err != nil {
			t.Errorf("骨架缺 %s: %v", p, err)
		}
	}
	for path, marker := range map[string]string{
		"README.md":                         "{{MODULE}}/apps/user/api",
		"template/api/main.tpl":             "xhttp.RequestId()",
		"template/api/integration_test.tpl": "xresp.HeaderRequestId",
	} {
		b, err := os.ReadFile(filepath.Join(dst, filepath.FromSlash(path)))
		if err != nil {
			t.Errorf("读取骨架文件 %s: %v", path, err)
			continue
		}
		if !strings.Contains(string(b), marker) {
			t.Errorf("骨架文件 %s 缺少 %q（可能未重新打包）", path, marker)
		}
	}

	// 反向：这些不该在骨架里（基础库走 go.mod，业务代码不属于新项目）
	for _, bad := range []string{"pkg", "apps", "cmd", "tools", "bin"} {
		if _, err := os.Stat(filepath.Join(dst, bad)); err == nil {
			t.Errorf("骨架里不该有 %s/", bad)
		}
	}
}

func TestParseNewArgs(t *testing.T) {
	o, err := parseNewArgs([]string{"~/shop", "github.com/you/shop/"})
	if err != nil {
		t.Fatal(err)
	}
	if o.newModule != "github.com/you/shop" {
		t.Fatalf("module 没去尾斜杠: %q", o.newModule)
	}
	if o.initGit || o.force {
		t.Fatal("默认不该开 git / force")
	}

	o, err = parseNewArgs([]string{"a", "m", "-g", "-f", "-e"})
	if err != nil {
		t.Fatal(err)
	}
	if !o.initGit || !o.force {
		t.Fatal("-g / -f 没生效")
	}

	if _, err := parseNewArgs([]string{"only-one"}); err == nil {
		t.Fatal("少参数应该报错")
	}
	if _, err := parseNewArgs([]string{"a", "m", "-x"}); err == nil {
		t.Fatal("未知参数应该报错")
	}
}

func TestRenderReadme(t *testing.T) {
	dst := t.TempDir()
	if err := extractScaffold(dst); err != nil {
		t.Fatal(err)
	}
	if err := renderReadme(dst, "github.com/you/shop"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dst, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Contains(s, "{{MODULE}}") || strings.Contains(s, "{{NAME}}") {
		t.Fatal("占位符没替换完")
	}
	if !strings.Contains(s, "github.com/you/shop") || !strings.Contains(s, "# shop") {
		t.Fatalf("README 内容不对:\n%s", s[:200])
	}
}

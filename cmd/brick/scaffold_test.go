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
		"pkg/xerr/":          "",
		"pkg/xerr/go.mod":    "module github.com/icelee/brick_server/pkg/xerr\n",
		"script/run.sh":      "#!/bin/sh\n",
		"files/apis/app.api": "syntax = \"v1\"\n",
	})
	dst := t.TempDir()
	if err := extractTarGz(data, dst); err != nil {
		t.Fatalf("解压: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dst, "pkg", "xerr", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "brick_server/pkg/xerr") {
		t.Fatalf("内容不对: %q", b)
	}
}

func TestExtractTarGz_RejectsEscape(t *testing.T) {
	data := tarGz(t, map[string]string{"../evil.txt": "boom"})
	if err := extractTarGz(data, t.TempDir()); err == nil {
		t.Fatal("路径穿越应该被拒绝")
	}
}

func TestExtractScaffold_HasCore(t *testing.T) {
	dst := t.TempDir()
	if err := extractScaffold(dst); err != nil {
		t.Fatalf("解内嵌脚手架: %v", err)
	}
	for _, rel := range []string{
		"go.work", "Makefile", "template/api/handler.tpl",
		"tools/gen/main.go", "pkg/xdao/go.mod", "script/new-api.sh",
	} {
		if _, err := os.Stat(filepath.Join(dst, filepath.FromSlash(rel))); err != nil {
			t.Errorf("内嵌脚手架缺少 %s: %v", rel, err)
		}
	}
	// CLI 自己不该进脚手架
	if _, err := os.Stat(filepath.Join(dst, "cmd")); err == nil {
		t.Error("脚手架里不该有 cmd/")
	}
}

func TestOldModuleOf(t *testing.T) {
	dst := t.TempDir()
	writeFile(t, dst, "pkg/xerr/go.mod", "module github.com/icelee/brick_server/pkg/xerr\n\ngo 1.27.3\n")

	mod, err := oldModuleOf(dst)
	if err != nil {
		t.Fatalf("oldModuleOf: %v", err)
	}
	if mod != "github.com/icelee/brick_server" {
		t.Fatalf("module = %q", mod)
	}

	writeFile(t, dst, "pkg/xerr/go.mod", "// 没有 module 行\n")
	if _, err := oldModuleOf(dst); err == nil {
		t.Fatal("没有 module 行应当报错")
	}
}

func TestReplaceModule_OnlyText(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "pkg/xerr/go.mod", "module github.com/icelee/brick_server/pkg/xerr\n")
	writeFile(t, dir, "template/api/handler.tpl", "{{.projectPkg}} github.com/icelee/brick_server/pkg/xresp\n")
	writeFile(t, dir, "Makefile", "MODULES := github.com/icelee/brick_server\n")
	// 二进制文件里即便出现同样的字节也不该被改写
	writeFile(t, dir, "logo.png", "github.com/icelee/brick_server")
	writeFile(t, dir, "README.md", "no module path here\n")

	n, err := replaceModule(dir, "github.com/icelee/brick_server", "github.com/you/app")
	if err != nil {
		t.Fatalf("replaceModule: %v", err)
	}
	if n != 3 {
		t.Fatalf("改动文件数 = %d, want 3（go.mod/tpl/Makefile）", n)
	}

	b, _ := os.ReadFile(filepath.Join(dir, "template", "api", "handler.tpl"))
	if !strings.Contains(string(b), "github.com/you/app/pkg/xresp") {
		t.Fatalf("tpl 没替换: %s", b)
	}
	b, _ = os.ReadFile(filepath.Join(dir, "logo.png"))
	if !strings.Contains(string(b), "github.com/icelee/brick_server") {
		t.Fatal("二进制不该被改")
	}
	b, _ = os.ReadFile(filepath.Join(dir, "README.md"))
	if strings.Contains(string(b), "github.com/you/app") {
		t.Fatal("不含旧前缀的文件不该被改写")
	}
}

func TestDropExample(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "apps/user/api/go.mod", "module api\n")
	writeFile(t, dir, "go.work", "go 1.27.3\n\nuse (\n\t./apps/user/api\n\t./pkg/xctx\n)\n")

	if err := dropExample(dir); err != nil {
		t.Fatalf("dropExample: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "apps")); err == nil {
		t.Fatal("apps 应该被删掉")
	}
	b, _ := os.ReadFile(filepath.Join(dir, "go.work"))
	if strings.Contains(string(b), "./apps/") {
		t.Fatalf("go.work 还留着 apps: %s", b)
	}
	if !strings.Contains(string(b), "./pkg/xctx") {
		t.Fatalf("go.work 被改坏了: %s", b)
	}
}

func TestDropExample_NoApps(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "go.work", "go 1.27.3\n\nuse (\n\t./pkg/xctx\n)\n")
	if err := dropExample(dir); err != nil {
		t.Fatalf("没有 apps 也不该报错: %v", err)
	}
}

func TestParseNewArgs(t *testing.T) {
	cases := []struct {
		args    []string
		wantErr bool
		mod     string
		target  string
	}{
		{args: []string{"/tmp/app", "github.com/you/app"}, mod: "github.com/you/app", target: "/tmp/app"},
		{args: []string{"app", "github.com/you/app/"}, mod: "github.com/you/app", target: "app"},
		{args: []string{"/tmp/app", "github.com/you/app", "--drop-example", "--git"}, mod: "github.com/you/app", target: "/tmp/app"},
		{args: []string{"/tmp/app"}, wantErr: true},
		{args: []string{"/tmp/app", "x", "--nope"}, wantErr: true},
	}
	for _, c := range cases {
		opts, err := parseNewArgs(c.args)
		if c.wantErr {
			if err == nil {
				t.Errorf("%v 应该报错", c.args)
			}
			continue
		}
		if err != nil {
			t.Errorf("%v: %v", c.args, err)
			continue
		}
		if opts.newModule != c.mod || opts.target != c.target {
			t.Errorf("%v -> %s / %s", c.args, opts.target, opts.newModule)
		}
	}
}

func writeFile(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

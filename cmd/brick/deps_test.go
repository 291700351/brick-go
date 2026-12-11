package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaxVersion(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{[]string{"v0.1.1", "v0.1.2"}, "v0.1.2"},
		{[]string{"v0.1.9", "v0.1.10"}, "v0.1.10"},
		{[]string{"v0.1.2", "v0.2.0-rc1"}, "v0.1.2"}, // 预发布不算
		{[]string{"latest", "v1.0.0"}, "v1.0.0"},
		{[]string{}, ""},
	}
	for _, c := range cases {
		if got := maxVersion(c.in); got != c.want {
			t.Errorf("maxVersion(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestProxyLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/github.com/291700351/brick-go/pkg/xctx/@v/list" {
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		_, err := w.Write([]byte("v0.1.1\n" + pkgVersion + "\n"))
		if err != nil {
			return
		}
	}))
	defer srv.Close()
	t.Setenv("GOPROXY", srv.URL+",direct")

	if got := proxyLatest("github.com/291700351/brick-go/pkg/xctx"); got != pkgVersion {
		t.Fatalf("got %q, want %q", got, pkgVersion)
	}
}

func TestDepsGoProxy_AddsMirrorBeforeDirect(t *testing.T) {
	t.Setenv("GOPROXY", "https://goproxy.cn,direct")
	want := "https://goproxy.cn,https://mirrors.aliyun.com/goproxy,direct"
	if got := depsGoProxy(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	// 已经带了镜像就不重复加
	t.Setenv("GOPROXY", "https://goproxy.cn,https://mirrors.aliyun.com/goproxy,direct")
	if got := depsGoProxy(); got != "https://goproxy.cn,https://mirrors.aliyun.com/goproxy,direct" {
		t.Fatalf("重复添加了镜像: %q", got)
	}
	// 用户关网时不要偷偷加镜像
	t.Setenv("GOPROXY", "off")
	if got := depsGoProxy(); got != "off" {
		t.Fatalf("off 应原样返回，got %q", got)
	}
}

func TestEnsureRequires_AddsMissing(t *testing.T) {
	dir := t.TempDir()
	gm := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(gm, []byte("module userapi\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 代理不可达：走内置兜底
	t.Setenv("GOPROXY", "off")

	if err := ensureRequires(dir, []string{"xctx", "xdao"}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(gm)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{
		"github.com/291700351/brick-go/pkg/xctx " + pkgVersion,
		"github.com/291700351/brick-go/pkg/xdao " + pkgVersion,
		"require (",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("go.mod 缺 %q:\n%s", want, s)
		}
	}
}

func TestEnsureRequires_KeepsExisting(t *testing.T) {
	dir := t.TempDir()
	gm := filepath.Join(dir, "go.mod")
	src := "module userapi\n\ngo 1.27.3\n\nrequire github.com/291700351/brick-go/pkg/xctx v9.9.9\n"
	if err := os.WriteFile(gm, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOPROXY", "off")

	if err := ensureRequires(dir, []string{"xctx"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(gm)
	if string(b) != src {
		t.Fatalf("已有更高版本不该改，got:\n%s", b)
	}
}

func TestRequiredVersions(t *testing.T) {
	src := `module m

require (
	github.com/291700351/brick-go/pkg/xctx v0.1.2
	gorm.io/gorm v1.31.2 // indirect
)
require github.com/291700351/brick-go/pkg/xdao v0.1.3
`
	got := requiredVersions(src)
	if got["github.com/291700351/brick-go/pkg/xctx"] != "v0.1.2" {
		t.Errorf("xctx: %v", got)
	}
	if got["github.com/291700351/brick-go/pkg/xdao"] != "v0.1.3" {
		t.Errorf("xdao: %v", got)
	}
	if got["gorm.io/gorm"] != "v1.31.2" {
		t.Errorf("gorm: %v", got)
	}
}

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderAPI(t *testing.T) {
	s := renderAPI("order")
	for _, want := range []string{"syntax = \"v1\"", "service Order-api", "get /ping returns (PingResp)"} {
		if !strings.Contains(s, want) {
			t.Errorf("api 描述缺 %q:\n%s", want, s)
		}
	}
}

func TestResolveAPIFile_UsesGivenFile(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "apis", "user", "v1", "user.api")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("syntax = \"v1\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := resolveAPIFile(root, "user", p, false)
	if err != nil {
		t.Fatal(err)
	}
	if got != p {
		t.Fatalf("应该用指定的 %s，实际 %s", p, got)
	}
}

func TestResolveAPIFile_RequiresExplicit(t *testing.T) {
	if _, err := resolveAPIFile(t.TempDir(), "order", "", false); err == nil {
		t.Fatal("没给 --api 也没给 --init-api 应该报错")
	}
}

func TestResolveAPIFile_InitAPI(t *testing.T) {
	root := t.TempDir()
	got, err := resolveAPIFile(root, "order", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "files", "apis", "order.api"); got != want {
		t.Fatalf("骨架应该写到 %s，实际 %s", want, got)
	}
}

func TestResolveHome(t *testing.T) {
	root := t.TempDir()
	if _, err := resolveHome(root, "nope"); err == nil {
		t.Fatal("不存在的 --home 应该报错")
	}
	if got, err := resolveHome(root, ""); err != nil || got != "" {
		t.Fatalf("空 home 应返回空: %q %v", got, err)
	}
}

func TestDetectHome(t *testing.T) {
	root := t.TempDir()
	tpl := filepath.Join(root, "template")
	if err := os.MkdirAll(filepath.Join(tpl, "api"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tpl, "api", "handler.tpl"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := detectHome(root, "template", "api/handler.tpl"); got != tpl {
		t.Fatalf("应该探测到 %s，实际 %s", tpl, got)
	}
	if got := detectHome(root, "template", "rpc/template.tpl"); got != "" {
		t.Fatalf("缺 rpc/template.tpl 应返回空，实际 %s", got)
	}
}

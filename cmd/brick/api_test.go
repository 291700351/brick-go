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

func TestResolveAPIFile_PrefersProjectFile(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "files", "apis", "user.api")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("syntax = \"v1\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := resolveAPIFile(root, "user", "")
	if err != nil {
		t.Fatal(err)
	}
	if got != p {
		t.Fatalf("应该复用 %s，实际 %s", p, got)
	}
}

func TestResolveAPIFile_GeneratesWhenMissing(t *testing.T) {
	root := t.TempDir()
	got, err := resolveAPIFile(root, "order", "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "service Order-api") {
		t.Fatalf("示例描述不对:\n%s", b)
	}
}

func TestResolveAPIFile_ExplicitPathMustExist(t *testing.T) {
	if _, err := resolveAPIFile(t.TempDir(), "user", "nope.api"); err == nil {
		t.Fatal("不存在的 --api 应该报错")
	}
}

func TestRenameTestFuncs(t *testing.T) {
	in := "func TestpingHandler(t *testing.T) {}\nfunc TestOK(t *testing.T) {}\nfunc helper() {}\n"
	want := "func TestPingHandler(t *testing.T) {}\nfunc TestOK(t *testing.T) {}\nfunc helper() {}\n"
	if got := renameTestFuncs(in); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestReorderFlags(t *testing.T) {
	got := reorderFlags([]string{"user", "--proto", "x.proto", "--force"}, map[string]bool{"--proto": true})
	want := []string{"--proto", "x.proto", "--force", "user"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("got %v want %v", got, want)
	}
}

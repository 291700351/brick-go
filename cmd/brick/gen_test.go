package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestModulePath(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(p, []byte("module example.com/api\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mod, err := modulePath(p)
	if err != nil {
		t.Fatal(err)
	}
	if mod != "example.com/api" {
		t.Fatalf("got %q", mod)
	}

	if _, err := modulePath(filepath.Join(dir, "missing.mod")); err == nil {
		t.Fatal("缺文件应该报错")
	}
}

func TestModelTypes(t *testing.T) {
	dir := t.TempDir()
	src := `package model

type User struct {
	Id int64
}

type NotATable interface{}

type hidden struct{}

type Alias = User

type Order struct {
	Id int64
}
`
	if err := os.WriteFile(filepath.Join(dir, "m.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "m_test.go"), []byte("package model\n\ntype TestOnly struct{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := modelTypes(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := "Order,User"
	if len(got) != 2 || got[0] != "Order" || got[1] != "User" {
		t.Fatalf("got %v, want %s", got, want)
	}
}

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	modDir := filepath.Join(root, "user", "api")
	if err := os.MkdirAll(filepath.Join(modDir, "internal", "model"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modDir, "go.mod"), []byte("module api\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 没有 internal/model 的模块不算服务
	other := filepath.Join(root, "lib")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "go.mod"), []byte("module lib\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || filepath.Base(filepath.Dir(got[0])) != "user" {
		t.Fatalf("got %v", got)
	}

	// 目录不存在不算错误（新项目还没建服务）
	if got, err := discover(filepath.Join(root, "nope")); err != nil || got != nil {
		t.Fatalf("got %v, %v", got, err)
	}
}

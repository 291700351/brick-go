package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTitle(t *testing.T) {
	cases := map[string]string{"user": "User", "order": "Order", "x": "X", "": ""}
	for in, want := range cases {
		if got := title(in); got != want {
			t.Errorf("title(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRenderProto(t *testing.T) {
	s := renderProto("user", "usercontract", "userv1")
	for _, want := range []string{
		`syntax = "proto3";`,
		"package user.v1;",
		`option go_package = "usercontract/userv1";`,
		"service User {",
		"rpc Ping(PingReq) returns (PingResp);",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("proto 缺 %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "userrpc") {
		t.Errorf("proto 里不该出现 rpc 模块名:\n%s", s)
	}
}

func TestRewriteImports(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "main.go")
	content := `package main

import (
	_pb "userrpc/pb"
)

var _ = pb_pb.RegisterUserServer
var _ pb_pb.UserClient
`
	if err := os.WriteFile(f, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := rewriteImports(dir, "userrpc/pb", "usercontract/pb"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if strings.Contains(s, "userrpc/pb") || strings.Contains(s, "pb_pb") {
		t.Errorf("import 没归一:\n%s", s)
	}
	if !strings.Contains(s, "usercontract/pb") || !strings.Contains(s, "pb.RegisterUserServer") {
		t.Errorf("改写结果不对:\n%s", s)
	}
}

func TestWireGoMod(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "go.mod")
	if err := os.WriteFile(p, []byte("module userrpc\n\ngo 1.27.3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := wireGoMod(dir, "usercontract", "../contract"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	if !strings.Contains(s, "require usercontract v0.0.0") || !strings.Contains(s, "replace usercontract => ../contract") {
		t.Fatalf("go.mod 没接上契约模块:\n%s", s)
	}
	// 幂等：再跑一次不该重复追加
	if err := wireGoMod(dir, "usercontract", "../contract"); err != nil {
		t.Fatal(err)
	}
	b2, _ := os.ReadFile(p)
	if strings.Count(string(b2), "replace usercontract") != 1 {
		t.Fatalf("重复追加了 replace:\n%s", string(b2))
	}
}

func TestPruneGeneratedClient(t *testing.T) {
	dir := t.TempDir()
	for _, d := range []string{"etc", "internal", "userv1", "pb", "userclient", "client"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := pruneGeneratedClient(dir, "userv1"); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"etc", "internal", "userv1"} {
		if _, err := os.Stat(filepath.Join(dir, d)); err != nil {
			t.Errorf("%s 不该被删", d)
		}
	}
	for _, d := range []string{"pb", "userclient", "client"} {
		if _, err := os.Stat(filepath.Join(dir, d)); err == nil {
			t.Errorf("%s 该被删掉", d)
		}
	}
}

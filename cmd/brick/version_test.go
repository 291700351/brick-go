package main

import "testing"

func TestVersionString_FallsBackToBuildInfo(t *testing.T) {
	// go test 的测试二进制可能没有 vcs 信息，此时只要求"有输出"，
	// 真正的 tag/commit 显示由 TestVersion_BuiltBinary 校验。
	if got := versionString(); got == "" {
		t.Fatal("版本号为空")
	}
}

func TestShort(t *testing.T) {
	if got := short("0123456789abcdef"); got != "0123456" {
		t.Fatalf("short = %q", got)
	}
	if got := short("abc"); got != "abc" {
		t.Fatalf("short 不该截断短串: %q", got)
	}
}

func TestVersionString_LdflagsOverride(t *testing.T) {
	old := version
	defer func() { version = old }()
	version = "v9.9.9"
	if got := versionString(); got != "v9.9.9" {
		t.Fatalf("ldflags 覆盖失效: %s", got)
	}
}

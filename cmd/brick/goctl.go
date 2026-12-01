package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// goctlOpts 是 brick 透传给 goctl 的通用选项。
// 除了 brick 自己需要的参数（--api/--proto/--root 等），其余风格类开关都从这里走：
//
//	--home <dir>        模板目录（等价 goctl --home，优先于 --template 的自动探测）
//	--style <name>      goctl 命名风格（透传 --style，默认不传，用 goctl 的 gozero）
//	--goctl-arg <arg>   任意 goctl 参数，可重复，原样追加到命令末尾
type goctlOpts struct {
	home  string
	style string
	extra []string
}

// stringList 支持重复出现的字符串 flag（--goctl-arg a --goctl-arg b）。
type stringList []string

func (s *stringList) String() string { return strings.Join(*s, " ") }

func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

// resolveHome 处理 ~、相对路径，并校验目录存在。
func resolveHome(root, p string) (string, error) {
	if p == "" {
		return "", nil
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(h, strings.TrimPrefix(p, "~"))
		}
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	p = filepath.Clean(p)
	info, err := os.Stat(p)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("--home 目录不存在: %s", p)
	}
	return p, nil
}

// apply 把 home/style/extra 追加到 goctl 参数末尾。
func (g goctlOpts) apply(base []string) []string {
	if g.home != "" {
		base = append(base, "--home="+g.home)
	}
	if g.style != "" {
		base = append(base, "--style="+g.style)
	}
	return append(base, g.extra...)
}

// detectHome 是没显式给 --home 时的兜底：在 root 下找 brick 自带的模板目录。
// marker 是判断“这个目录确实是 brick 模板”的文件，如 api/handler.tpl。
func detectHome(root, template, marker string) string {
	if template == "" {
		return ""
	}
	dir := template
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(root, dir)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(marker))); err == nil {
		return filepath.Clean(dir)
	}
	return ""
}

// runGoctl 执行 goctl，并把完整命令打印出来，方便用户复制或调参。
func runGoctl(dir string, args []string) error {
	fmt.Fprintln(os.Stderr, "   goctl "+strings.Join(args, " "))
	cmd := exec.Command("goctl", args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("goctl 生成失败: %w", err)
	}
	return nil
}

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type newOptions struct {
	target    string
	newModule string
	initGit   bool
	force     bool
}

func runNew(args []string) error {
	opts, err := parseNewArgs(args)
	if err != nil {
		return err
	}

	// 目标目录必须不存在、为空，或显式 --force：别把别人的项目覆盖掉
	if st, err := os.Stat(opts.target); err == nil {
		if !st.IsDir() {
			return fmt.Errorf("%s 已存在且不是目录", opts.target)
		}
		entries, err := os.ReadDir(opts.target)
		if err != nil {
			return fmt.Errorf("读取目标目录 %s: %w", opts.target, err)
		}
		if len(entries) > 0 && !opts.force {
			return fmt.Errorf("%s 非空（确认要覆盖请加 --force）", opts.target)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("检查目标目录 %s: %w", opts.target, err)
	}
	abs, err := filepath.Abs(opts.target)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return err
	}

	// 1. 铺骨架：只有 Makefile / go.work / template / script / 示例 api，不含基础库源码
	infof("1/3 生成项目骨架 -> %s\n", abs)
	if err := extractScaffold(abs); err != nil {
		return fmt.Errorf("解压内嵌骨架: %w", err)
	}

	// 2. README 里写清楚本项目的 module 与依赖方式
	infoln("2/3 写 README.md")
	if err := renderReadme(abs, opts.newModule); err != nil {
		return err
	}

	// 3. 可选：git init
	if opts.initGit {
		infoln("3/3 git init + 首次提交")
		if err := initGit(abs); err != nil {
			infof("警告: git 初始化失败（可稍后手动做）: %v\n", err)
		}
	}

	printNextSteps(abs, opts)
	return nil
}

func parseNewArgs(args []string) (newOptions, error) {
	var opts newOptions
	var pos []string
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "-g", "--git":
			opts.initGit = true
		case "-f", "--force":
			opts.force = true
		case "-e", "--drop-example":
			// 历史参数：新骨架本来就不带 apps/ 示例，保留只为不打断已有脚本
		case "-h", "--help":
			usage()
			os.Exit(0)
		default:
			if strings.HasPrefix(a, "-") {
				return opts, fmt.Errorf("未知参数 %s（brick new --help 看用法）", a)
			}
			pos = append(pos, a)
		}
	}
	if len(pos) != 2 {
		return opts, errors.New("需要两个位置参数：<目标目录> <module 前缀>（brick new --help 看用法）")
	}
	opts.target = pos[0]
	opts.newModule = strings.TrimSuffix(strings.TrimSpace(pos[1]), "/")
	if opts.newModule == "" {
		return opts, errors.New("module 前缀不能为空")
	}
	return opts, nil
}

func renderReadme(dir, module string) error {
	p := filepath.Join(dir, "README.md")
	b, err := os.ReadFile(p)
	if err != nil {
		return fmt.Errorf("读骨架 README: %w", err)
	}
	name := filepath.Base(module)
	out := strings.ReplaceAll(string(b), "{{MODULE}}", module)
	out = strings.ReplaceAll(out, "{{NAME}}", name)
	return os.WriteFile(p, []byte(out), 0o644)
}

func printNextSteps(dir string, opts newOptions) {
	outf("\n完成: %s   module: %s\n\n下一步:\n", dir, opts.newModule)
	outln("  cd " + dir)
	outln("  mkdir -p apps/user/api && cd apps/user/api")
	outln("  go mod init " + opts.newModule + "/apps/user/api")
	outln("  cd ../../.. && go work use ./apps/user/api && cd apps/user/api")
	outln("  goctl api go --api ../../../apis/user/v1/user.api --dir . --home ../../../template --test")
	outln("  cd ../../.. && brick deps apps/user/api")
	outln("  vi apps/user/api/internal/model/user.go               # 定义表")
	outln("  vi apps/user/api/internal/repo/user.go                # 手写 repo（xdao.DB(ctx)）")
	outln("  make all                                              # 编译")
	outln()
	outln("提示: 基础库不在本项目里，依赖走 go.mod（brick deps 负责钉版本）。")
	outln("      brick 不做代码生成：api/rpc 用 goctl，repo 手写。")
}

// initGit 建一个新仓库并提交首版；本机没配身份时用占位身份兜底。
func initGit(dir string) error {
	if _, err := exec.LookPath("git"); err != nil {
		return errors.New("没找到 git")
	}
	run := func(args ...string) error {
		c := exec.Command("git", args...)
		c.Dir = dir
		c.Stdout, c.Stderr = os.Stderr, os.Stderr
		return c.Run()
	}
	if err := run("init", "-q"); err != nil {
		return err
	}
	if err := run("add", "-A"); err != nil {
		return err
	}
	args := []string{"commit", "-q", "-m", "init: from brick new"}
	if !hasGitIdentity(dir) {
		args = append([]string{"-c", "user.name=brick", "-c", "user.email=brick@localhost"}, args...)
	}
	return run(args...)
}

func hasGitIdentity(dir string) bool {
	for _, k := range []string{"user.name", "user.email"} {
		c := exec.Command("git", "config", k)
		c.Dir = dir
		if err := c.Run(); err != nil {
			return false
		}
	}
	return true
}

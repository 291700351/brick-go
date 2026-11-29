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
	target      string
	newModule   string
	dropExample bool
	initGit     bool
	force       bool
	from        string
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
		if entries, _ := os.ReadDir(opts.target); len(entries) > 0 && !opts.force {
			return fmt.Errorf("%s 非空（确认要覆盖请加 --force）", opts.target)
		}
	}
	abs, err := filepath.Abs(opts.target)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return err
	}

	// 1. 铺文件
	fmt.Fprintf(os.Stderr, "1/4 生成脚手架 -> %s\n", abs)
	if opts.from != "" {
		if err := copyTree(opts.from, abs); err != nil {
			return fmt.Errorf("从 %s 复制: %w", opts.from, err)
		}
	} else {
		if err := extractScaffold(abs); err != nil {
			return fmt.Errorf("解压内嵌脚手架: %w", err)
		}
	}

	// 2. 换 module 前缀
	oldModule, err := oldModuleOf(abs)
	if err != nil {
		return err
	}
	if oldModule == opts.newModule {
		return fmt.Errorf("新 module 前缀与脚手架相同（%s），无需替换", oldModule)
	}
	fmt.Fprintf(os.Stderr, "2/4 替换 module 前缀 %s -> %s\n", oldModule, opts.newModule)
	n, err := replaceModule(abs, oldModule, opts.newModule)
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("一个文件都没替换到，脚手架内容可能坏了")
	}

	// 3. 可选：去掉示例服务
	if opts.dropExample {
		fmt.Fprintln(os.Stderr, "3/4 删除示例服务 apps/")
		if err := dropExample(abs); err != nil {
			return err
		}
	}

	// 4. 可选：git init
	if opts.initGit {
		fmt.Fprintln(os.Stderr, "4/4 git init + 首次提交")
		if err := initGit(abs); err != nil {
			fmt.Fprintf(os.Stderr, "警告: git 初始化失败（可稍后手动做）: %v\n", err)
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
		case "-e", "--drop-example":
			opts.dropExample = true
		case "-g", "--git":
			opts.initGit = true
		case "-f", "--force":
			opts.force = true
		case "--from":
			i++
			if i >= len(args) {
				return opts, errors.New("--from 后面要跟目录")
			}
			opts.from = args[i]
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

func printNextSteps(dir string, opts newOptions) {
	fmt.Printf("\n完成: %s   module: %s\n\n下一步:\n", dir, opts.newModule)
	fmt.Println("  cd " + dir)
	fmt.Println("  make all                      # 全模块 build + vet")
	fmt.Println("  make gen                      # 按各服务 internal/model 生成 dao/repo/svc")
	if !opts.dropExample {
		fmt.Println("  make example                  # 跑示例服务（先改 etc/user-api.yaml 的 DSN）")
	}
	fmt.Println("  ./script/new-api.sh files/apis/xxx.api apps/xxx/api   # 新服务")
	fmt.Println()
	fmt.Println("提示: 建完服务要先写 internal/model，再 make gen，service 才能编译。")
	_ = opts // 保持签名；force/git 已在上面消费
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
	args := []string{"commit", "-q", "-m", "init: from brick-go scaffold"}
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

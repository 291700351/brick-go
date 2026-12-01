// brick api：建 api 服务（和 `brick rpc <域>` 对称），跑 goctl api go 生成骨架。
//
//	brick api user --api apis/user/v1/user.api   # apps/user/api，描述文件放你自己的位置
//	brick api user --init-api                    # 没有描述文件时在 files/apis/<域>.api 生成一份骨架
//
// module 名 = <域>api，目录 = <root>/<域>/api；goctl 用项目里的 template 生成。
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func runAPI(args []string) error {
	fs := flag.NewFlagSet("brick api", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	apiPath := fs.String("api", "", "你自己的 .api 描述文件路径（必填，除非用 --init-api 生成骨架）")
	initAPI := fs.Bool("init-api", false, "没有描述文件时在 files/apis/<域>.api 生成一份骨架")
	rootFlag := fs.String("root", "apps", "服务根目录")
	force := fs.Bool("force", false, "目标目录已存在时也继续")
	noTidy := fs.Bool("no-tidy", false, "不跑 go mod tidy")
	tpl := fs.String("template", "template", "模板目录（自动探测；显式 --home 优先）")
	home := fs.String("home", "", "goctl 模板目录，透传 --home（支持 ~ 与相对路径）")
	style := fs.String("style", "", "goctl 命名风格，透传 --style（默认 gozero）")
	var goctlExtra stringList
	fs.Var(&goctlExtra, "goctl-arg", "额外 goctl 参数，可重复，原样追加（如 --goctl-arg=--type-group）")
	testFiles := fs.Bool("test", false, "生成测试文件（透传 goctl --test）")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: brick api <领域> --api 文件 [--root 目录] [--home 模板目录] [--style gozero] [--goctl-arg 参数] [--test] [--force] [--no-tidy]")
	}
	if err := fs.Parse(reorderFlags(args, map[string]bool{"--api": true, "--root": true, "--template": true, "--home": true, "--style": true, "--goctl-arg": true})); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("需要且只要一个参数：领域名（如 user → <root>/user/api）")
	}
	domain := strings.ToLower(fs.Arg(0))

	root, err := os.Getwd()
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(root, "go.work")); err != nil {
		return errors.New("当前目录没有 go.work：请先在项目根执行（brick new 生成的项目自带）")
	}
	if _, err := exec.LookPath("goctl"); err != nil {
		return errors.New("没找到 goctl：go install github.com/zeromicro/go-zero/tools/goctl@v1.9.2")
	}

	serviceDir := filepath.Join(root, *rootFlag, domain, "api")
	if entries, _ := os.ReadDir(serviceDir); len(entries) > 0 && !*force {
		return fmt.Errorf("%s 已存在且非空（确认覆盖请加 --force）", serviceDir)
	}

	// .api 描述：--api 指定的；没有就报错（--init-api 才生成骨架，且只在 files/apis 下）
	desc, err := resolveAPIFile(root, domain, *apiPath, *initAPI)
	if err != nil {
		return err
	}

	mod := domain + "api"
	fmt.Fprintf(os.Stderr, "1/3 建模块 %s（module %s）\n", serviceDir, mod)
	if err := os.MkdirAll(serviceDir, 0o755); err != nil {
		return err
	}
	gm := filepath.Join(serviceDir, "go.mod")
	if _, err := os.Stat(gm); err != nil {
		if err := os.WriteFile(gm, []byte(fmt.Sprintf("module %s\n\ngo 1.27.3\n", mod)), 0o644); err != nil {
			return err
		}
	}
	if err := goWorkUse(root, serviceDir); err != nil {
		return err
	}

	fmt.Fprintln(os.Stderr, "2/3 goctl api go（描述文件", desc+")")
	cmdArgs := []string{"api", "go", "--api", desc, "--dir", "."}
	if *testFiles {
		cmdArgs = append(cmdArgs, "--test")
	}
	homeDir, err := resolveHome(root, *home)
	if err != nil {
		return err
	}
	if homeDir == "" {
		homeDir = detectHome(root, *tpl, "api/handler.tpl")
	}
	g := goctlOpts{home: homeDir, style: *style, extra: goctlExtra}
	if err := runGoctl(serviceDir, g.apply(cmdArgs)); err != nil {
		return err
	}
	if *testFiles {
		// goctl 生成的测试叫 TestpingHandler，go vet 会报 malformed name。
		if err := fixTestNames(serviceDir); err != nil {
			return err
		}
	}

	if !*noTidy {
		fmt.Fprintln(os.Stderr, "3/3 钉住 pkg 依赖版本 + go mod tidy（把 go-zero / gorm / brick pkg 拉下来）")
		if err := ensureRequires(serviceDir, apiPkgModules); err != nil {
			fmt.Fprintf(os.Stderr, "警告: 写依赖版本失败: %v\n", err)
		}
		if err := tidy(serviceDir); err != nil {
			fmt.Fprintf(os.Stderr, "警告: tidy 失败（网络/代理？tidy 不认 workspace）: %v\n", err)
		}
	}

	printAPINext(os.Stdout, domain, mod, desc)
	return nil
}

// fixTestNames 把 goctl 生成的 TestpingHandler 改成 TestPingHandler（go vet 要求）。
func fixTestNames(dir string) error {
	return filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if fixed := renameTestFuncs(string(b)); fixed != string(b) {
			return os.WriteFile(p, []byte(fixed), 0o644)
		}
		return nil
	})
}

func renameTestFuncs(src string) string {
	const prefix = "func Test"
	var b strings.Builder
	for i := 0; i < len(src); {
		if strings.HasPrefix(src[i:], prefix) {
			j := i + len(prefix)
			if j < len(src) && src[j] >= 'a' && src[j] <= 'z' {
				b.WriteString(prefix)
				b.WriteByte(src[j] - 'a' + 'A')
				i = j + 1
				continue
			}
		}
		b.WriteByte(src[i])
		i++
	}
	return b.String()
}

// resolveAPIFile 找/造 .api 描述：显式指定的优先，其次项目的 files/apis/<域>.api。
func resolveAPIFile(root, domain, given string, initAPI bool) (string, error) {
	if given != "" {
		abs, err := filepath.Abs(given)
		if err != nil {
			return "", err
		}
		if !isFile(abs) {
			return "", fmt.Errorf("找不到 api 描述文件: %s", given)
		}
		return abs, nil
	}
	if !initAPI {
		return "", errors.New("没有 api 描述文件：用 --api 指定你自己的 .api 文件，或用 --init-api 生成一份骨架")
	}
	p := filepath.Join(root, "files", "apis", domain+".api")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(p, []byte(renderAPI(domain)), 0o644); err != nil {
		return "", err
	}
	fmt.Fprintln(os.Stderr, "   生成骨架描述:", p)
	return p, nil
}

func renderAPI(domain string) string {
	title := title(domain)
	return fmt.Sprintf(`syntax = "v1"

info (
	title:   "%s api"
	desc:    "%s 服务"
	version: "v1"
)

type PingReq {
	Id int64 `+"`json:\"id\"`"+`
}

type PingResp {
	Msg string `+"`json:\"msg\"`"+`
}

@server (
	prefix: /api/v1
)
service %s-api {
	@handler ping
	get /ping returns (PingResp)
}
`, title, domain, title)
}

func printAPINext(w *os.File, domain, mod, desc string) {
	fmt.Fprintf(w, `
完成: %s/api（module %s），goctl 已生成 handler/logic/route/config
api 描述: %s（不复制，直接读你的文件）

下一步:
  1. 定义表：创建 internal/model/*.go
  2. brick gen          # 生成 query/dao/repo/svc
  3. make all           # 编译
  4. 需要 rpc 给别的服务用：brick rpc %s --proto <你的 proto>
`, domain, mod, desc, domain)
}

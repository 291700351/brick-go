// brick 是 brick-go 的命令行工具：一条命令建项目、生成 dao/repo，不用 clone 仓库、
// 也不用 GitHub 的模板功能。二进制里内嵌的是"项目骨架"（模板 + Makefile + 脚本），
// 基础库 pkg/* 仍然通过 go.mod 依赖，不复制源码。
//
//	go install github.com/291700351/brick-go/cmd/brick@latest
//	brick new ~/Projects/myapp github.com/you/myapp
//	brick gen
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "new":
		err = runNew(os.Args[2:])
	case "gen":
		err = runGen(os.Args[2:])
	case "deps":
		err = runDeps(os.Args[2:])
	case "rpc":
		err = runRPC(os.Args[2:])
	case "api":
		err = runAPI(os.Args[2:])
	case "completion":
		err = runCompletion(os.Args[2:])
	case "version", "-v", "--version":
		printVersion()
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "未知子命令: %s\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "brick:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `brick %s —— brick-go 脚手架

用法:
  brick new <目标目录> <module 前缀> [选项]   建新项目（只带模板与脚本，基础库走 go.mod）
  brick api <领域> [选项]                     建 <root>/<领域>/api，并跑 goctl api go
  brick rpc <领域> [选项]                     建 <root>/<领域>/contract + rpc，并跑 goctl 生成 pb
  brick gen [选项] [模块目录...]              扫描各服务 internal/model，生成 query/dao/repo/svc
  brick deps [-root apps]                     给已有项目钉住 pkg 版本并 tidy（修依赖解析失败）
  brick completion <shell>                    输出 bash/zsh/fish 补全脚本

new 选项:
  -g, --git            顺手 git init + 首次提交
  -f, --force          目标目录非空也照样写入（会覆盖同名文件）

api / rpc 选项:
  --root <目录>        服务根目录（默认 apps，别写死 apps 前缀）
  --no-tidy            不跑 go mod tidy
  --force              目标目录已存在且没有 api/proto 时也照样写
  --template <目录>    goctl 模板目录（默认 template，本项目的模板）
api 专有:
  --api <文件>         .api 描述文件（默认 files/apis/<领域>.api，没有就生成示例）
rpc 专有:
  --proto <文件>       proto 文件（默认 <root>/<领域>/contract/<领域>.proto）
                       已有 proto 时重跑不需要 --force，只重新生成 pb/骨架，
                       internal/logic 不会被覆盖（改完 proto 直接再跑一次即可）

gen 选项:
  -root <目录>         扫描服务的根目录（默认 apps）
  -dir <模块目录>      只生成指定模块

deps 选项:
  -root <目录>         扫描服务的根目录（默认 apps）
                       不给参数也可以：brick deps ./apps/user/api

版本策略:
  pkg/* 的版本由 CLI 自动识别（代理 @v/list → go list -versions → 内置兜底），
  生成服务时直接写进 go.mod，不用 @latest，所以新 tag 没被索引也不会卡住。

例子:
  brick new ~/Projects/shop github.com/you/shop --git
  cd ~/Projects/shop
  brick api user                         # apps/user/api
  brick rpc user                         # apps/user/contract + apps/user/rpc
  brick rpc user --root services         # services/user/{contract,rpc}
  vi apps/user/contract/user.proto && brick rpc user   # 改完 proto 重跑生成
  brick gen

新项目依赖已发布的 github.com/291700351/brick-go/pkg/*，不复制基础库源码，
也不需要 tools/gen 或每个服务各自的 cmd/gen。
`, versionString())
	fmt.Fprint(os.Stderr, shellInitHint())
}

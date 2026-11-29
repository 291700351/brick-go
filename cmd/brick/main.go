// brick 是 brick-go 脚手架的命令行工具：不 clone、不依赖 GitHub 模板，
// 二进制里内嵌了整份脚手架（pkg / template / tools/gen / Makefile / script）。
//
//	go install github.com/291700351/brick-go/cmd/brick@latest
//	brick new ~/Projects/myapp github.com/you/myapp
package main

import (
	"fmt"
	"os"
)

// version 由发布脚本用 -ldflags "-X main.version=v0.1.0" 写入。
var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "new":
		err = runNew(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Printf("brick %s (builtin scaffold)\n", version)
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
  brick new <目标目录> <module 前缀> [选项]

选项:
  -e, --drop-example   不要 apps/ 示例服务（从零开始）
  -g, --git            顺手 git init + 首次提交
  -f, --force          目标目录非空也照样写入（会覆盖同名文件）
      --from <目录>    不从内嵌脚手架解压，改用本地仓库目录（开发/离线用）

例子:
  brick new ~/Projects/shop github.com/you/shop
  brick new ~/Projects/shop github.com/you/shop --drop-example --git

脚手架内容: pkg/（8 个基础库）、template/（goctl 模板）、tools/gen（代码生成）、
Makefile、script/、go.work。新建的目录自带这些能力，不需要再回到本仓库。
`, version)
}

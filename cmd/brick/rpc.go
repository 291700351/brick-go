// brick rpc：一条命令建出「协议契约 + rpc 服务」两个模块，并跑 goctl 生成 pb 与 zrpc 骨架。
//
//	brick rpc user --proto apis/user/v1/user.proto   # 用你自己的 proto，不动它
//	brick rpc user --init-proto                      # 没有 proto 时生成一份骨架
//
// 布局（契约与实现分家，api 只依赖契约，不依赖 rpc 服务）：
//
//	apis/user/v1/user.proto                       # proto 放你自己的位置，brick 不复制、不落进 contract
//	apps/user/
//	├── contract/   module usercontract   userv1/  ← pb only，包名 userv1
//	└── rpc/        module userrpc        etc/ internal/ user.go
//
// pb 由 goctl 生成在 rpc 模块里（goctl 只会按 zrpc 模块推 import），这里再搬到 contract
// 并改写 import，所以最终 api 侧 go.mod 只需要 contract 一个依赖。
// 契约模块只放 pb：client 包装放到调用方，避免把 zrpc/go-zero 带进契约依赖。
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

type rpcOptions struct {
	domain    string
	root      string
	proto     string
	initProto bool
	force     bool
	noTidy    bool
	template  string
}

// pbPkg 是契约模块里 pb 的目录名与 Go 包名：user → userv1。
// 和 proto 的 package user.v1 对齐，带版本号，后面加 v2 不冲突。
func pbPkg(domain string) string { return domain + "v1" }

func runRPC(args []string) error {
	fs := flag.NewFlagSet("brick rpc", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	protoPath := fs.String("proto", "", "你自己的 proto 文件路径（给定了就不会生成示例；也不复制进仓库）")
	initProto := fs.Bool("init-proto", false, "没有 proto 时在 <contract>/<域>.proto 生成一份骨架")
	rootFlag := fs.String("root", "apps", "服务根目录")
	force := fs.Bool("force", false, "目标目录已存在时也继续")
	noTidy := fs.Bool("no-tidy", false, "不跑 go mod tidy")
	tpl := fs.String("template", "template", "模板目录（自动探测；显式 --home 优先）")
	home := fs.String("home", "", "goctl 模板目录，透传 --home（支持 ~ 与相对路径）")
	style := fs.String("style", "", "goctl 命名风格，透传 --style（默认 gozero）")
	var goctlExtra stringList
	fs.Var(&goctlExtra, "goctl-arg", "额外 goctl 参数，可重复，原样追加（如 --goctl-arg=-v）")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: brick rpc <领域> --proto 文件 [--root 目录] [--home 模板目录] [--style gozero] [--goctl-arg 参数] [--force] [--no-tidy]")
	}
	if err := fs.Parse(reorderFlags(args, map[string]bool{"--proto": true, "--root": true, "--template": true, "--home": true, "--style": true, "--goctl-arg": true})); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("需要且只要一个参数：领域名（如 user → apps/user/{contract,rpc}）")
	}
	opts := rpcOptions{
		domain:    strings.ToLower(fs.Arg(0)),
		root:      *rootFlag,
		proto:     *protoPath,
		initProto: *initProto,
		force:     *force,
		noTidy:    *noTidy,
		template:  *tpl,
	}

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
	if _, err := exec.LookPath("protoc"); err != nil {
		return errors.New("没找到 protoc：装 protobuf 编译器并确保在 PATH 里")
	}

	contractDir := filepath.Join(root, opts.root, opts.domain, "contract")
	rpcDir := filepath.Join(root, opts.root, opts.domain, "rpc")
	contractMod := opts.domain + "contract"
	rpcMod := opts.domain + "rpc"
	pkg := pbPkg(opts.domain) // userv1
	legacyProto := filepath.Join(contractDir, opts.domain+".proto")

	// 已经生成过一次（contract 里有 pb 目录、rpc 里有 internal、或 contract 里放着骨架 proto）
	// 就当重生成：不要求 --force，goctl 也不会覆盖已有 internal/logic。
	regen := isDir(filepath.Join(contractDir, pkg)) || isDir(filepath.Join(rpcDir, "internal")) || isFile(legacyProto)
	for _, d := range []string{contractDir, rpcDir} {
		if entries, _ := os.ReadDir(d); len(entries) > 0 && !regen && !opts.force {
			return fmt.Errorf("%s 已存在且非空（确认覆盖请加 --force）", d)
		}
	}

	// proto 只认两种来源：--proto 指定的你的文件；没给就用 --init-proto 在 contract 里生成一份骨架。
	// 生成完不往 contract 里复制 proto，避免仓库里出现两份真源。
	protoSrc := opts.proto
	if protoSrc == "" {
		if opts.initProto {
			if err := os.MkdirAll(contractDir, 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(legacyProto, []byte(renderProto(opts.domain, contractMod, pkg)), 0o644); err != nil {
				return err
			}
			protoSrc = legacyProto
			fmt.Fprintln(os.Stderr, "   生成骨架 proto ->", legacyProto)
		} else {
			return errors.New("没有 proto：用 --proto 指定你自己的 proto 文件，或用 --init-proto 生成一份骨架")
		}
	}
	if !isFile(protoSrc) {
		return fmt.Errorf("proto 不存在: %s", protoSrc)
	}
	protoAbs, err := filepath.Abs(protoSrc)
	if err != nil {
		return err
	}

	// 1. 两个模块的地基
	fmt.Fprintf(os.Stderr, "1/5 建模块 %s/%s/{contract,rpc}\n", opts.root, opts.domain)
	for dir, mod := range map[string]string{contractDir: contractMod, rpcDir: rpcMod} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		gm := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(gm); err != nil {
			if err := os.WriteFile(gm, []byte(fmt.Sprintf("module %s\n\ngo 1.27.3\n", mod)), 0o644); err != nil {
				return err
			}
		}
		if err := goWorkUse(root, dir); err != nil {
			return err
		}
	}

	// 2. 临时放到 rpc 模块根（goctl 只认模块内的 proto 名），顺手把 go_package 对齐到契约模块，
	//    这样生成的所有 import 天然指向 contract/<pkg>，后面不用靠字符串替换兜。
	fmt.Fprintf(os.Stderr, "2/5 proto %s -> go_package %s/%s\n", protoSrc, contractMod, pkg)
	tmpProto := filepath.Join(rpcDir, opts.domain+".proto")
	if err := writeProtoWithPackage(protoAbs, tmpProto, contractMod+"/"+pkg); err != nil {
		return err
	}
	defer os.Remove(tmpProto)

	// 3. goctl：在 rpc 模块里生成 pb + zrpc 骨架，再把 pb 搬到 contract
	fmt.Fprintf(os.Stderr, "3/5 goctl rpc protoc（pb 生成到 rpc/%s，稍后搬到 contract）\n", pkg)
	args2 := []string{"rpc", "protoc", opts.domain + ".proto",
		"--go_out=./" + pkg, "--go_opt=paths=source_relative",
		"--go-grpc_out=./" + pkg, "--go-grpc_opt=paths=source_relative",
		"--zrpc_out=."}
	homeDir, err := resolveHome(root, *home)
	if err != nil {
		return err
	}
	if homeDir == "" {
		homeDir = detectHome(root, *tpl, "rpc/template.tpl")
	}
	g := goctlOpts{home: homeDir, style: *style, extra: goctlExtra}
	if err := runGoctl(rpcDir, g.apply(args2)); err != nil {
		return err
	}

	// 4. pb 搬进契约模块；rpc 里的 client 桩扔掉（契约模块只放 pb，不把 zrpc 带进去）
	fmt.Fprintln(os.Stderr, "4/5 pb 搬到 contract，扔掉 client 桩")
	if err := os.RemoveAll(filepath.Join(contractDir, pkg)); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(rpcDir, pkg), filepath.Join(contractDir, pkg)); err != nil {
		return fmt.Errorf("搬 pb: %w", err)
	}
	if err := pruneGeneratedClient(rpcDir, pkg); err != nil {
		return err
	}
	// 兜一层：proto 里的 go_package 若没被替换干净（老 proto 写法），这里统一到契约路径
	if err := rewriteImports(rpcDir, rpcMod+"/"+pkg, contractMod+"/"+pkg); err != nil {
		return err
	}
	if err := wireGoMod(rpcDir, contractMod, "../contract"); err != nil {
		return err
	}

	// 5. 拉依赖
	if !opts.noTidy {
		fmt.Fprintln(os.Stderr, "5/5 钉住 pkg 依赖版本 + go mod tidy（契约 → rpc）")
		if err := ensureRequires(rpcDir, rpcPkgModules); err != nil {
			fmt.Fprintf(os.Stderr, "警告: 写依赖版本失败: %v\n", err)
		}
		if err := tidy(contractDir); err != nil {
			fmt.Fprintf(os.Stderr, "警告: contract tidy 失败（网络/代理？）: %v\n", err)
		}
		if err := tidy(rpcDir); err != nil {
			fmt.Fprintf(os.Stderr, "警告: rpc tidy 失败（网络/代理？）: %v\n", err)
		}
	}

	printRPCNext(os.Stdout, opts.root, opts.domain, contractMod, rpcMod, protoAbs, pkg)
	return nil
}

func hasFile(entries []os.DirEntry) bool { return len(entries) > 0 }

func goWorkUse(root, dir string) error {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return err
	}
	cmd := exec.Command("go", "work", "use", "./"+filepath.ToSlash(rel))
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	return cmd.Run()
}

// pruneGeneratedClient 删掉 goctl 顺手生成的 client 桩目录：契约模块里已经有一份。
func pruneGeneratedClient(rpcDir, pkg string) error {
	entries, err := os.ReadDir(rpcDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		switch e.Name() {
		case "etc", "internal", pkg:
			continue
		}
		if err := os.RemoveAll(filepath.Join(rpcDir, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

// rewriteImports 把 rpc 模块里对 pb 的引用改指契约模块。
// goctl 的引用风格不统一：有的写 pb.X、有的写 pb_pb.X，import 也不一定带别名，
// 这里统一成"无别名 import + pb.X"。
func rewriteImports(dir, oldPkg, newPkg string) error {
	return filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s := string(b)
		s = strings.ReplaceAll(s, oldPkg, newPkg)
		s = strings.ReplaceAll(s, "pb_pb \"", "\"")
		s = strings.ReplaceAll(s, "pb_pb.", "pb.")
		return os.WriteFile(p, []byte(s), 0o644)
	})
}

// wireGoMod 给 rpc 的 go.mod 补上对契约模块的依赖：本地用 replace，发布后可以去掉。
func wireGoMod(rpcDir, contractMod, rel string) error {
	p := filepath.Join(rpcDir, "go.mod")
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := string(b)
	if strings.Contains(s, "require "+contractMod) || strings.Contains(s, "\n\t"+contractMod+" v") {
		return nil
	}
	s = strings.TrimRight(s, "\n") + fmt.Sprintf("\n\nrequire %s v0.0.0\n\nreplace %s => %s\n", contractMod, contractMod, rel)
	return os.WriteFile(p, []byte(s), 0o644)
}

func tidy(dir string) error {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = dir
	// GONOSUMDB：pkg/* 的 tag 是新打的，sum.golang.org 还没收录，
	// 开着校验会 404；只对我们自己的 module 前缀跳过，其它照常校验。
	cmd.Env = append(os.Environ(), "GOWORK=off", "GONOSUMDB="+pkgSumDBPattern, "GOPROXY="+depsGoProxy())
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	return cmd.Run()
}

func renderProto(domain, contractMod, pkg string) string {
	title := title(domain)
	return fmt.Sprintf(`syntax = "proto3";

package %s.v1;

option go_package = "%s/%s";

message PingReq {
  int64 id = 1;
}

message PingResp {
  int64 id = 1;
  string msg = 2;
}

service %s {
  rpc Ping(PingReq) returns (PingResp);
}
`, domain, contractMod, pkg, title)
}

func title(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func printRPCNext(w *os.File, root, domain, contractMod, rpcMod, protoSrc, pkg string) {
	fmt.Fprintf(w, `
完成: %s/%s/contract（module %s，只放 pb：%s/） + %s/%s/rpc（module %s）
proto: %s（不复制，不落进 contract）

下一步:
  1. 改 %s 里的接口，直接重跑 brick rpc %s --proto %s（internal/logic 不会被覆盖）
  2. 在 %s/%s/rpc/internal/logic 里实现业务（model/dao/repo 也在这个 rpc 模块里，
     写库就写在这里：internal/model → brick gen → dao/repo）
  3. 调用方接线（契约模块只有 pb，client 包装放在调用方自己那层）：
       svc:   UserRpc zrpc.Client          // etc: UserRpc: { Endpoints: [...] }
       logic: c := %s.New%sClient(l.svcCtx.UserRpc.Conn())
              c.Ping(l.ctx, &%s.PingReq{Id: 1})
   api 只 require %s，不依赖 %s；也不需要 go-zero 之外的额外依赖。

  goctl: %s  protoc: %s
`, root, domain, contractMod, pkg, root, domain, rpcMod,
		protoSrc,
		protoSrc, domain, protoSrc,
		root, domain,
		pkg, title(domain), pkg, contractMod, rpcMod, mustLookPath("goctl"), mustLookPath("protoc"))
}

func mustLookPath(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return "(未找到)"
	}
	return p
}

// writeProtoWithPackage 把 proto 复制到临时位置，并统一 go_package 到契约模块，
// 用户自己的 proto 文件不改一个字节。
func writeProtoWithPackage(src, dst, goPkg string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	s := string(b)
	opt := fmt.Sprintf(`option go_package = "%s";`, goPkg)
	if m := goPackageRe.FindStringIndex(s); m != nil {
		s = s[:m[0]] + opt + s[m[1]:]
	} else if m := protoPackageRe.FindStringIndex(s); m != nil {
		s = s[:m[1]] + "\n\n" + opt + s[m[1]:]
	} else {
		return fmt.Errorf("%s 里找不到 package 声明", src)
	}
	return os.WriteFile(dst, []byte(s), 0o644)
}

var (
	goPackageRe    = regexp.MustCompile(`(?m)^option go_package = "[^"]*";`)
	protoPackageRe = regexp.MustCompile(`(?m)^package [A-Za-z0-9_.]+;`)
)

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

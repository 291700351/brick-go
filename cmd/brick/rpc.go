// brick rpc：一条命令建出「协议契约 + rpc 服务」两个模块，并跑 goctl 生成 pb 与 zrpc 骨架。
//
//	brick rpc user                 # apps/user/contract（proto + pb + client 桩）+ apps/user/rpc
//	brick rpc user --proto x.proto # 用已有 proto，不再生成示例
//
// 布局（契约与实现分家，api 只依赖契约，不依赖 rpc 服务）：
//
//	apps/user/
//	├── contract/   module usercontract   user.proto / pb / client.go
//	└── rpc/        module userrpc        etc/ internal/ user.go
//
// pb 由 goctl 生成在 rpc 模块里（goctl 只会按 zrpc 模块推 import），这里再搬到 contract
// 并改写 import，所以最终 api 侧 go.mod 只需要 contract 一个依赖。
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type rpcOptions struct {
	domain   string
	root     string
	proto    string
	force    bool
	noTidy   bool
	template string
}

func runRPC(args []string) error {
	fs := flag.NewFlagSet("brick rpc", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	protoPath := fs.String("proto", "", "已有 proto 文件（默认生成/复用 <contract>/<域>.proto）")
	rootFlag := fs.String("root", "apps", "服务根目录")
	force := fs.Bool("force", false, "目标目录已存在时也继续")
	noTidy := fs.Bool("no-tidy", false, "不跑 go mod tidy")
	tpl := fs.String("template", "template", "goctl 模板目录")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: brick rpc <领域> [--proto 文件] [--force] [--no-tidy]")
	}
	if err := fs.Parse(reorderFlags(args, map[string]bool{"--proto": true, "--root": true, "--template": true})); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("需要且只要一个参数：领域名（如 user → apps/user/{contract,rpc}）")
	}
	opts := rpcOptions{
		domain:   strings.ToLower(fs.Arg(0)),
		root:     *rootFlag,
		proto:    *protoPath,
		force:    *force,
		noTidy:   *noTidy,
		template: *tpl,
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
	protoFile := filepath.Join(contractDir, opts.domain+".proto")
	// 已有 proto 就当成"改完 proto 重新生成"：不要求 --force，逻辑文件也不会被覆盖。
	regen := isFile(protoFile)
	for _, d := range []string{contractDir, rpcDir} {
		if entries, _ := os.ReadDir(d); len(entries) > 0 && !regen && !opts.force {
			return fmt.Errorf("%s 已存在且非空（确认覆盖请加 --force）", d)
		}
	}

	contractMod := opts.domain + "contract"
	rpcMod := opts.domain + "rpc"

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

	// 2. proto：--proto 覆盖，已有则复用（重生成），都没有才写示例
	fmt.Fprintln(os.Stderr, "2/5 proto ->", protoFile)
	switch {
	case opts.proto != "":
		b, err := os.ReadFile(opts.proto)
		if err != nil {
			return err
		}
		if err := os.WriteFile(protoFile, b, 0o644); err != nil {
			return err
		}
	case regen:
		fmt.Fprintln(os.Stderr, "   复用已有 proto（只重新生成 pb 与骨架，internal/logic 保留）")
	default:
		if err := os.WriteFile(protoFile, []byte(renderProto(opts.domain, contractMod)), 0o644); err != nil {
			return err
		}
	}

	// 3. goctl：在 rpc 模块里生成 pb + zrpc 骨架，再把 pb 搬到 contract
	fmt.Fprintln(os.Stderr, "3/5 goctl rpc protoc（pb 生成到 rpc/pb，稍后搬到 contract）")
	tmpProto := filepath.Join(rpcDir, opts.domain+".proto")
	if err := copyFile(protoFile, tmpProto); err != nil {
		return err
	}
	defer os.Remove(tmpProto)

	args2 := []string{"rpc", "protoc", opts.domain + ".proto",
		"--go_out=./pb", "--go_opt=paths=source_relative",
		"--go-grpc_out=./pb", "--go-grpc_opt=paths=source_relative",
		"--zrpc_out=."}
	tplDir := filepath.Join(root, opts.template)
	if isFile(filepath.Join(tplDir, "rpc", "template.tpl")) {
		args2 = append(args2, "--home="+tplDir)
	}
	cmd := exec.Command("goctl", args2...)
	cmd.Dir = rpcDir
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("goctl 生成失败: %w", err)
	}

	// 4. pb 搬进契约模块，改写 import，扔掉落单的 client 桩
	fmt.Fprintln(os.Stderr, "4/5 pb 搬到 contract，改写 import")
	if err := os.RemoveAll(filepath.Join(contractDir, "pb")); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(rpcDir, "pb"), filepath.Join(contractDir, "pb")); err != nil {
		return fmt.Errorf("搬 pb: %w", err)
	}
	if err := pruneGeneratedClient(rpcDir); err != nil {
		return err
	}
	if err := rewriteImports(rpcDir, rpcMod+"/pb", contractMod+"/pb"); err != nil {
		return err
	}
	if err := writeContractClient(contractDir, contractMod, opts.domain); err != nil {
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

	printRPCNext(os.Stdout, opts.root, opts.domain, contractMod, rpcMod)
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
func pruneGeneratedClient(rpcDir string) error {
	entries, err := os.ReadDir(rpcDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		switch e.Name() {
		case "etc", "internal", "pb":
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

// writeContractClient 在契约模块里放一个 client 桩，调用方只依赖 contract 就能连 rpc。
func writeContractClient(contractDir, mod, domain string) error {
	title := title(domain)
	body := fmt.Sprintf(`package %s

import (
	"github.com/zeromicro/go-zero/zrpc"

	"%s/pb"
)

// New%sClient 包一层：调用方拿到 zrpc.Client 就能得到强类型客户端。
func New%sClient(c zrpc.Client) pb.%sClient {
	return pb.New%sClient(c.Conn())
}
`, mod, mod, title, title, title, title)
	return os.WriteFile(filepath.Join(contractDir, "client.go"), []byte(body), 0o644)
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

func renderProto(domain, contractMod string) string {
	title := title(domain)
	return fmt.Sprintf(`syntax = "proto3";

package %s;

option go_package = "%s/pb;pb";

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
`, domain, contractMod, title)
}

func title(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}

func printRPCNext(w *os.File, root, domain, contractMod, rpcMod string) {
	fmt.Fprintf(w, `
完成: %s/%s/contract（module %s） + %s/%s/rpc（module %s）

下一步:
  1. 改 %s/%s/contract/%s.proto 里的接口，直接重跑 brick rpc %s（已有 proto 不会覆盖 logic）
  2. 在 %s/%s/rpc/internal/logic 里实现业务（model/dao/repo 也在这个 rpc 模块里，
     写库就写在这里：internal/model → brick gen → dao/repo）
  3. api 侧接线：
       svc:  UserRpc zrpc.Client        // etc: UserRpc: { Endpoints: [...] }
       logic: c := %s.New%sClient(l.svcCtx.UserRpc)
              c.Ping(l.ctx, &pb.PingReq{Id: 1})
   api 只 require %s，不依赖 %s。

  goctl: %s  protoc: %s
`, root, domain, contractMod, root, domain, rpcMod,
		root, domain, domain, domain,
		root, domain,
		contractMod, title(domain), contractMod, rpcMod, mustLookPath("goctl"), mustLookPath("protoc"))
}

func mustLookPath(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return "(未找到)"
	}
	return p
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

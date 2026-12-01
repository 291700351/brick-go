// 依赖版本解析：brick 用到的 pkg/* 是独立发布的 module，不能让 go 去猜 @latest
// （新 tag 刚推上去时代理的 @latest / sumdb 常常还没索引，tidy 会直接 404）。
//
// 所以生成服务时把版本写死进 go.mod，取值顺序是：
//
//  1. 问代理的 /@v/list，取最大的正式版本（跑得快，不依赖 sumdb）
//  2. go list -m -versions（代理不通 list 时退一步）
//  3. 内置兜底表：CLI 发布时锁定的版本，离线也能量出可用版本
package main

import (
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	pkgModulePrefix = "github.com/291700351/brick-go/pkg/"
	pkgSumDBPattern = "github.com/291700351/*"
)

// pkgFallback 是随 CLI 一起发布的锁定版本：代理不可用、或 tag 还没被索引时的兜底。
// 所有 pkg 模块 + cmd/brick 统一一个版本号，改这里就是改全仓的发布版本。
var pkgFallback = unifiedVersionMap(pkgVersion)

// pkgVersion 是当前统一发布版本；与 script/release.sh 打的 tag 保持一致。
<<<<<<< HEAD
const pkgVersion = "v0.2.3"
=======
const pkgVersion = "v0.2.4"
>>>>>>> brick-20

// unifiedVersionMap 把统一版本铺到每个 pkg 模块上。
func unifiedVersionMap(v string) map[string]string {
	names := []string{"xctx", "xdao", "xerr", "xhttp", "xid", "xjwt", "xresp", "xrpc", "xvalidator", "xgen"}
	m := make(map[string]string, len(names))
	for _, n := range names {
		m[n] = v
	}
	return m
}

// resolvePkgVersion 自动识别某个 pkg 模块当前可用的最新版本（进程内缓存，避免重复查代理）。
// 取所有来源里最大的版本：用户配的代理、内置镜像、以及 go 自己（含 GOPROXY 里的 direct）。
func resolvePkgVersion(name string) string {
	if v, ok := resolvedVersion[name]; ok {
		return v
	}
	mod := pkgModulePrefix + name
	var cands []string
	cands = append(cands, versionsFrom(mod, envProxyEntries())...)
	cands = append(cands, versionsFrom(mod, proxyEntries())...) // 带镜像兜底
	if v := goListLatest(mod); v != "" {
		cands = append(cands, v)
	}
	v := maxVersion(cands)
	if v == "" {
		if fb := pkgFallback[name]; fb != "" {
			fmt.Fprintf(os.Stderr, "  %s 取不到版本（代理未索引？），用内置版本 %s\n", name, fb)
			v = fb
		}
	}
	resolvedVersion[name] = v
	return v
}

var resolvedVersion = map[string]string{}

// versionsFrom 从给定代理列表里取该模块的所有版本。
func versionsFrom(mod string, proxies []string) []string {
	client := &http.Client{Timeout: 10 * time.Second}
	for _, p := range proxies {
		u := strings.TrimSuffix(p, "/") + "/" + mod + "/@v/list"
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			continue
		}
		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		b, rerr := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		resp.Body.Close()
		if rerr != nil || resp.StatusCode != http.StatusOK {
			continue
		}
		if vs := parseVersionList(string(b)); len(vs) > 0 {
			return vs
		}
	}
	return nil
}

// mirrorGoproxy 是兜底镜像，只在用户自己配的代理都拿不到时才会用到。
const mirrorGoproxy = "https://mirrors.aliyun.com/goproxy"

// envProxyEntries 只认用户自己配的 GOPROXY（不含镜像兜底）。
func envProxyEntries() []string { return parseProxyList(os.Getenv("GOPROXY")) }

// proxyEntries 是带镜像兜底的代理链。
func proxyEntries() []string { return parseProxyList(depsGoProxy()) }

// proxyLatest 只问代理链（含镜像）能看到的最高版本。
func proxyLatest(mod string) string { return maxVersion(versionsFrom(mod, proxyEntries())) }

// parseProxyList 把 "a,b,direct" 拆成可用的 http 地址；direct / off 跳过（本机通常连不上 GitHub）。
func parseProxyList(chain string) []string {
	var out []string
	for _, raw := range strings.FieldsFunc(chain, func(r rune) bool { return r == ',' || r == '|' }) {
		p := strings.TrimSpace(raw)
		if p == "" || p == "direct" || p == "off" || p == "none" {
			continue
		}
		if !strings.HasPrefix(p, "http://") && !strings.HasPrefix(p, "https://") {
			continue
		}
		out = append(out, p)
	}
	return out
}

// depsGoProxy 返回带镜像兜底的 GOPROXY：用户配的代理在前，阿里云镜像插在 direct 之前。
func depsGoProxy() string {
	gp := os.Getenv("GOPROXY")
	if gp == "" {
		gp = "https://goproxy.cn,direct"
	}
	if gp == "off" || gp == "none" { // 用户明确关网，别偷偷加镜像
		return gp
	}
	if strings.Contains(gp, mirrorGoproxy) {
		return gp
	}
	if strings.HasSuffix(gp, ",direct") {
		return strings.TrimSuffix(gp, ",direct") + "," + mirrorGoproxy + ",direct"
	}
	return gp + "," + mirrorGoproxy
}

// parseVersionList 解析 /@v/list 的每行版本号。
func parseVersionList(s string) []string {
	var vs []string
	for _, line := range strings.Split(s, "\n") {
		v := strings.TrimSpace(line)
		if v == "" || !strings.HasPrefix(v, "v") {
			continue
		}
		vs = append(vs, v)
	}
	return vs
}

// goListLatest 退一步问 go 自己（会走 GOPROXY + 缓存）。
func goListLatest(mod string) string {
	cmd := exec.Command("go", "list", "-m", "-versions", "-json", mod)
	cmd.Env = append(os.Environ(), "GOWORK=off", "GONOSUMDB="+pkgSumDBPattern, "GOPROXY="+depsGoProxy())
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	var info struct{ Versions []string }
	if err := json.Unmarshal(out, &info); err != nil {
		return ""
	}
	if len(info.Versions) == 0 {
		return ""
	}
	return maxVersion(info.Versions)
}

// maxVersion 取最大的正式版本（带 - 的预发布版本忽略；v0.2.0 > v0.1.10 > v0.1.9）。
func maxVersion(vs []string) string {
	var best string
	var bestN [3]int
	for _, v := range vs {
		n, ok := semverNums(v)
		if !ok {
			continue
		}
		if best == "" || lessN(bestN, n) {
			best, bestN = v, n
		}
	}
	return best
}

func semverNums(v string) ([3]int, bool) {
	var n [3]int
	if !strings.HasPrefix(v, "v") {
		return n, false
	}
	v = strings.TrimPrefix(v, "v")
	// 预发布 / 元数据不算正式版本
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		return n, false
	}
	parts := strings.Split(v, ".")
	if len(parts) < 3 {
		return n, false
	}
	for i := 0; i < 3; i++ {
		x, err := strconv.Atoi(parts[i])
		if err != nil {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

func lessN(a, b [3]int) bool {
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

// ensureRequires 把 pkg 模块以显式版本写进 dir/go.mod。
// 显式 require 之后，go mod tidy 就不会再对它们发 "@latest" 查询，
// 也就不会踩到 "no matching versions for query latest"。
// 已经 require 了更高版本的，保留原样（不降级）。
func ensureRequires(dir string, names []string) error {
	gm := filepath.Join(dir, "go.mod")
	b, err := os.ReadFile(gm)
	if err != nil {
		return err
	}
	existing := requiredVersions(string(b))
	var missing []string
	added := map[string]string{}
	for _, n := range names {
		mod := pkgModulePrefix + n
		if v, ok := existing[mod]; ok && v != "" {
			continue
		}
		v := resolvePkgVersion(n)
		if v == "" {
			continue
		}
		missing = append(missing, mod)
		added[mod] = v
	}
	if len(missing) == 0 {
		return nil
	}
	sort.Strings(missing)

	s := strings.TrimRight(string(b), "\n")
	var sb strings.Builder
	sb.WriteString(s)
	sb.WriteString("\n\nrequire (\n")
	for _, mod := range missing {
		fmt.Fprintf(&sb, "\t%s %s\n", mod, added[mod])
	}
	sb.WriteString(")\n")
	if err := os.WriteFile(gm, []byte(sb.String()), 0o644); err != nil {
		return err
	}
	for _, mod := range missing {
		fmt.Fprintf(os.Stderr, "  require %s %s\n", strings.TrimPrefix(mod, pkgModulePrefix), added[mod])
	}
	return nil
}

// requiredVersions 粗解析 go.mod 里已有的 require（单行和 require 块都认）。
func requiredVersions(src string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(src, "\n") {
		f := strings.Fields(strings.TrimSpace(line))
		if len(f) == 0 {
			continue
		}
		if f[0] == "require" && len(f) >= 3 {
			out[f[1]] = f[2]
			continue
		}
		// require 块里的条目：<mod> <ver> [// indirect]
		if len(f) >= 2 && strings.HasPrefix(f[1], "v") {
			out[f[0]] = f[1]
		}
	}
	return out
}

// runDeps：给已有项目补依赖版本。`brick deps` 会把 apps 下每个模块的 pkg 依赖钉死再 tidy，
// 用来修 "no matching versions for query latest" / 旧 tag 回退那类历史问题。
func runDeps(args []string) error {
	root := "apps"
	for i := 0; i < len(args); i++ {
		switch a := args[i]; a {
		case "-root", "--root":
			if i+1 >= len(args) {
				return fmt.Errorf("%s 需要一个目录参数", a)
			}
			root = args[i+1]
			i++
		default:
			if strings.HasPrefix(a, "-") {
				return fmt.Errorf("未知参数 %s", a)
			}
			root = a
		}
	}
	dirs, err := discoverModules(root)
	if err != nil {
		return fmt.Errorf("扫描 %s: %w", root, err)
	}
	if len(dirs) == 0 {
		return fmt.Errorf("%s 下没有 Go 模块（先用 goctl 生成服务并 go mod init）", root)
	}
	for _, d := range dirs {
		fmt.Printf("%-32s deps\n", d)
		names := scanPkgImports(d)
		if len(names) == 0 {
			names = sortedPkgNames()
		}
		if err := getModules(d, names); err != nil {
			fmt.Fprintf(os.Stderr, "  警告: %v\n", err)
		}
		if err := tidy(d); err != nil {
			return fmt.Errorf("%s: tidy 失败（网络或代理？）: %w", d, err)
		}
	}
	fmt.Fprintf(os.Stderr, "完成：%d 个模块已按识别到的版本升级并 tidy。\n", len(dirs))
	return nil
}

// sortedPkgNames 是 pkgFallback 的键序（扫描不到 import 时兜底用）。
func sortedPkgNames() []string {
	names := make([]string, 0, len(pkgFallback))
	for n := range pkgFallback {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// scanPkgImports 扫模块里的 .go 文件，找出实际 import 了哪些 pkg/<名>。
// 按需装依赖：项目没用到 xrpc 就不会去拉它。
func scanPkgImports(dir string) []string {
	seen := map[string]bool{}
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		f, perr := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if perr != nil {
			return nil
		}
		for _, im := range f.Imports {
			path := strings.Trim(im.Path.Value, `"`)
			if !strings.HasPrefix(path, pkgModulePrefix) {
				continue
			}
			name := strings.Split(strings.TrimPrefix(path, pkgModulePrefix), "/")[0]
			if name != "" {
				seen[name] = true
			}
		}
		return nil
	})
	var names []string
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// legacyPrefix 是改名前的 module 前缀，老项目 go.mod 里可能还留着。
const legacyPrefix = "github.com/icelee/brick_server/pkg/"

// dropStaleRequires 用 go mod edit 摘掉 pkg 模块（含旧前缀）的 require，摘完再按新版本重新加。
func dropStaleRequires(dir string, names []string, env []string) {
	mods := make([]string, 0, len(names)*2)
	for _, n := range names {
		mods = append(mods, pkgModulePrefix+n, legacyPrefix+n)
	}
	for _, mod := range mods {
		cmd := exec.Command("go", "mod", "edit", "-droprequire", mod)
		cmd.Dir = dir
		cmd.Env = env
		cmd.Stdout, cmd.Stderr = nil, nil
		_ = cmd.Run()
	}
}

// getModules 用显式版本 go get 每个 pkg 模块：已有旧版本（例如回退到 v0.1.1）也会被升上去。
func getModules(dir string, names []string) error {
	env := append(os.Environ(), "GOWORK=off", "GONOSUMDB="+pkgSumDBPattern, "GOPROXY="+depsGoProxy())
	// 先把旧的 require 摘掉：历史版本里有 module path 写错的（icelee 前缀），
	// 留着它 go get 任何 pkg 模块都会因为解析依赖图而失败。
	dropStaleRequires(dir, names, env)
	var failed []string
	for _, n := range names {
		v := resolvePkgVersion(n)
		if v == "" {
			failed = append(failed, n+"(无版本)")
			continue
		}
		fmt.Fprintf(os.Stderr, "  get %-11s %s\n", n, v)
		cmd := exec.Command("go", "get", pkgModulePrefix+n+"@"+v)
		cmd.Dir = dir
		cmd.Env = env
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		if err := cmd.Run(); err != nil {
			failed = append(failed, n)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("这些模块没拉到（tag 没推上去或代理不可达？）: %s", strings.Join(failed, ", "))
	}
	return nil
}

// discoverModules 找出 root 下所有 Go 模块（不要求 internal/model）：
// deps 要能修"刚用 goctl 生成、还没建 model"的服务，不能只认 gen 的目标。
func discoverModules(root string) ([]string, error) {
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil, nil
	}
	var dirs []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != "go.mod" {
			return nil
		}
		dirs = append(dirs, filepath.Dir(p))
		return nil
	})
	sort.Strings(dirs)
	return dirs, err
}

// tidy 在模块目录跑 go mod tidy。tidy 不认 workspace，必须显式 GOWORK=off，
// 否则会把工作区里的模块当成已满足、什么都不写。
func tidy(dir string) error {
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	return cmd.Run()
}

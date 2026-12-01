// Package xgen 把"表 → dao / repo / svc 访问器"的生成逻辑集中在这里。
//
// 各服务不再需要自己的 cmd/gen：brick CLI 的 gen 子命令会解析各模块的 internal/model，
// 在模块目录里起一个临时 main 把 model 值交给 Run。
package xgen

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"text/template"

	"gorm.io/gen"
)

// Run 在**当前模块目录**里生成 query / dao / repo / svc 四份代码，
// 所以调用前必须把工作目录切到该服务的模块根（brick gen 用 go run 的方式做到这点）。
//
// models 是模型结构体的零值列表，由调用方的临时 main 传进来——
// 泛型 DO 的生成需要真实的类型，靠反射猜不出来。
func Run(models []any) error {
	if _, err := os.Stat("go.mod"); err != nil {
		return fmt.Errorf("请在服务模块根目录运行（找不到 go.mod）: %w", err)
	}
	if len(models) == 0 {
		return errors.New("models 为空：internal/model 里没有可用结构体")
	}

	g := gen.NewGenerator(gen.Config{
		OutPath:      "./internal/query",
		ModelPkgPath: "./internal/model",
		// DefaultQuery：给 query.Q 单例
		// QueryInterface：导出 IUserDo
		// Generic：生成 IGenericsDo 版本，xdao 的约束靠它
		Mode: gen.WithDefaultQuery | gen.WithQueryInterface | gen.WithGeneric,
	})
	g.ApplyBasic(models...)
	g.Execute()

	metas, err := collectModels(models)
	if err != nil {
		return err
	}
	if len(metas) == 0 {
		// 目录里只有 DTO 之类没有主键的结构体，不算错误，跳过就好
		log.Printf("[gen] 没有带 int64 主键的模型，跳过 dao/repo/svc 生成")
		return nil
	}

	mod, err := modulePath()
	if err != nil {
		return err
	}

	if err := genFile(daoTpl, fileData{
		Models:      metas,
		ImportBlock: importBlock(metas, mod+"/internal/query", "github.com/291700351/brick-go/pkg/xdao"),
	}, filepath.Join("internal", "dao", "session_gen.go")); err != nil {
		return err
	}

	repoImports := importBlock(metas,
		mod+"/internal/dao",
		mod+"/internal/query",
		"github.com/291700351/brick-go/pkg/xdao",
		"github.com/291700351/brick-go/pkg/xerr",
	)
	if needXid(metas) {
		repoImports += "\t\"github.com/291700351/brick-go/pkg/xid\"\n"
	}
	if err := genFile(repoTpl, fileData{Models: metas, ImportBlock: repoImports}, filepath.Join("internal", "repo", "repo_gen.go")); err != nil {
		return err
	}

	if err := genFile(svcTpl, fileData{
		Models:      metas,
		ImportBlock: fmt.Sprintf("\t\"context\"\n\n\t%q\n", mod+"/internal/repo"),
	}, filepath.Join("internal", "svc", "repo_gen.go")); err != nil {
		return err
	}

	// svc 的 DAO / Transaction：模板里已经有的就跳过，没有的（老项目）这里补齐，
	// 这样 service_context.go 不需要手改，gen 也不会跟模板打架。
	shape := scanSvc(filepath.Join("internal", "svc"))
	out := filepath.Join("internal", "svc", "dao_gen.go")
	if shape.HasDAO && shape.HasTransaction {
		if err := os.Remove(out); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	return genFile(svcDaoTpl, svcDaoData{
		Mod:        mod,
		EmitDAO:    !shape.HasDAO,
		EmitTx:     !shape.HasTransaction,
		HasDBField: shape.HasDBField,
	}, out)
}

// svcShape 扫 svc 包现有手写/模板代码，决定哪些生成物需要补。
type svcShape struct {
	HasDAO         bool
	HasTransaction bool
	HasDBField     bool // ServiceContext 上有 DB *gorm.DB 字段
}

// scanSvc 看 svc 包里有没有 DAO / Transaction / DB 字段。
// dao_gen.go 是本包生成物，跳过，否则第二次 gen 会误判成"已经存在"。
func scanSvc(dir string) svcShape {
	var shape svcShape
	entries, err := os.ReadDir(dir)
	if err != nil {
		return shape
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || e.Name() == "dao_gen.go" {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, 0)
		if err != nil {
			continue
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || !isServiceContextRecv(fn.Recv) {
				continue
			}
			switch fn.Name.Name {
			case "DAO":
				shape.HasDAO = true
			case "Transaction":
				shape.HasTransaction = true
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok || ts.Name.Name != "ServiceContext" {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				return true
			}
			for _, fld := range st.Fields.List {
				for _, nm := range fld.Names {
					if nm.Name == "DB" {
						shape.HasDBField = true
					}
				}
			}
			return true
		})
	}
	return shape
}

func isServiceContextRecv(recv *ast.FieldList) bool {
	if recv == nil || len(recv.List) != 1 {
		return false
	}
	switch t := recv.List[0].Type.(type) {
	case *ast.StarExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name == "ServiceContext"
		}
	case *ast.Ident:
		return t.Name == "ServiceContext"
	}
	return false
}

// svcDaoData 是 svc/dao_gen.go 的模板数据。
type svcDaoData struct {
	Mod        string
	EmitDAO    bool
	EmitTx     bool
	HasDBField bool
}

// MustRun 是给临时 main 用的：出错直接退出，别静默生成半截代码。
func MustRun(models []any) {
	if err := Run(models); err != nil {
		log.Fatalf("xgen: %v", err)
	}
}

type modelMeta struct {
	Type    string // 结构体名：User
	PkgPath string // 所在包
	Qual    string // 限定符：model / model2
	PK      string // 主键字段名：Id
	Auto    bool   // 主键是否自增（false 走雪花补号）
}

type importSpec struct {
	Alias string
	Path  string
}

type fileData struct {
	ImportBlock string
	Models      []modelMeta
}

func genFile(tpl string, data any, out string) error {
	var buf bytes.Buffer
	if err := template.Must(template.New("gen").Parse(tpl)).Execute(&buf, data); err != nil {
		return err
	}
	src, err := format.Source(buf.Bytes())
	if err != nil {
		// 模板写错会走到这里，把原文吐出来方便定位
		return fmt.Errorf("模板输出不是合法 Go 代码 (%s): %w\n---\n%s", out, err, buf.String())
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, src, 0o644)
}

func needXid(metas []modelMeta) bool {
	for _, m := range metas {
		if !m.Auto {
			return true
		}
	}
	return false
}

// importBlock 拼 import：模型包（同名包自动加序号）+ 两个固定依赖。
func importBlock(metas []modelMeta, fixed ...string) string {
	bases := map[string][]string{}
	seen := map[string]bool{}
	for _, mt := range metas {
		if seen[mt.PkgPath] {
			continue
		}
		seen[mt.PkgPath] = true
		b := path.Base(mt.PkgPath)
		bases[b] = append(bases[b], mt.PkgPath)
	}

	var specs []importSpec
	for base, paths := range bases {
		sort.Strings(paths)
		if len(paths) == 1 {
			specs = append(specs, importSpec{Path: paths[0]})
			continue
		}
		for i, p := range paths {
			specs = append(specs, importSpec{Alias: fmt.Sprintf("%s%d", base, i+1), Path: p})
		}
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].Path < specs[j].Path })

	var b strings.Builder
	b.WriteString(" \"context\"\n\n")
	for _, s := range specs {
		if s.Alias == "" {
			fmt.Fprintf(&b, "\t%q\n", s.Path)
			continue
		}
		fmt.Fprintf(&b, "\t%s %q\n", s.Alias, s.Path)
	}
	for _, f := range fixed {
		fmt.Fprintf(&b, "\n\t%q\n", f)
	}
	return b.String()
}

func collectModels(models []any) ([]modelMeta, error) {
	var metas []modelMeta
	for _, m := range models {
		t := reflect.TypeOf(m)
		if t == nil {
			continue
		}
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct {
			return nil, fmt.Errorf("%v 不是结构体", m)
		}
		pkgPath := t.PkgPath()
		if pkgPath == "" {
			return nil, fmt.Errorf("%s 不是具名包内类型，生成代码无法引用", t.Name())
		}
		pk, ok := findPK(t)
		if !ok {
			log.Printf("[gen] skip %s: 未识别到 int64 单一主键（复合主键或非 int64），请手写", t.Name())
			continue
		}
		if pk.Name != "Id" {
			log.Printf("[gen] %s 主键字段名是 %q，生成代码按该名字取主键（推荐 Id）", t.Name(), pk.Name)
		}
		metas = append(metas, modelMeta{Type: t.Name(), PkgPath: pkgPath, PK: pk.Name, Auto: pk.Auto})
	}

	// 同名包（如两个 model 包）自动加序号别名
	bases := map[string][]string{}
	seen := map[string]bool{}
	for _, mt := range metas {
		if seen[mt.PkgPath] {
			continue
		}
		seen[mt.PkgPath] = true
		bases[path.Base(mt.PkgPath)] = append(bases[path.Base(mt.PkgPath)], mt.PkgPath)
	}
	for i := range metas {
		paths := bases[path.Base(metas[i].PkgPath)]
		if len(paths) == 1 {
			metas[i].Qual = path.Base(metas[i].PkgPath)
			continue
		}
		sort.Strings(paths)
		for idx, p := range paths {
			if p == metas[i].PkgPath {
				metas[i].Qual = fmt.Sprintf("%s%d", path.Base(p), idx+1)
			}
		}
	}
	return metas, nil
}

type pkField struct {
	Name string
	Auto bool
}

// findPK 返回主键字段的真实名字（与结构体里的写法完全一致，大小写不猜）。
// 优先级：gorm:"primaryKey" 标签 > 名字等于 id（忽略大小写）> 嵌入结构里的主键。
// Auto 由 tag 里的 autoIncrement:false 判定，用来决定 Create 是否补雪花号。
func findPK(t reflect.Type) (pkField, bool) {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return pkField{}, false
	}

	var tagged []pkField
	var byName *pkField
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Anonymous || !isPKType(f.Type) {
			continue
		}
		tag := f.Tag.Get("gorm")
		auto := !strings.Contains(tag, "autoIncrement:false")
		if strings.Contains(tag, "primaryKey") {
			tagged = append(tagged, pkField{Name: f.Name, Auto: auto})
		}
		if byName == nil && strings.EqualFold(f.Name, "id") {
			byName = &pkField{Name: f.Name, Auto: auto}
		}
	}

	switch {
	case len(tagged) == 1:
		return tagged[0], true
	case len(tagged) > 1:
		return pkField{}, false // 复合主键，交给人工
	case byName != nil:
		return *byName, true
	}

	// 兜底：去嵌入结构（BaseModel / SnowflakeModel）里找
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.Anonymous {
			continue
		}
		if pk, ok := findPK(f.Type); ok {
			return pk, true
		}
	}
	return pkField{}, false
}

// isPKType xdao.WrapDao 只收 field.Int64，所以主键必须是 int64。
func isPKType(t reflect.Type) bool {
	return t.Kind() == reflect.Int64
}

func modulePath() (string, error) {
	b, err := os.ReadFile("go.mod")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")), nil
		}
	}
	return "", errors.New("go.mod 里没找到 module 声明")
}

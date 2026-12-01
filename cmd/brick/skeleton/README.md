# {{NAME}}

由 `brick new` 生成，module 为 `{{MODULE}}`。

## 这个仓库里有什么

只有业务侧的东西：构建脚本、goctl 模板。建服务、生成 pb 都由 goctl 完成，brick 只做骨架、
`gen`（query/dao/repo）和依赖版本管理。

**基础库不在这个仓库里。** `xdao` / `xhttp` / `xresp` / `xerr` / `xgen` 等是已发布的
Go module（`github.com/291700351/brick-go/pkg/...`），各服务在自己的 `go.mod` 里 require。
升级基础库就是 `go get ...@latest`，不用同步源码、也不用跟着上游 rebase。

```
{{NAME}}/
├── Makefile             build / vet / test / tidy / gen
<<<<<<< HEAD
├── go.work              工作区，brick api/rpc 会把新服务登记进来
├── apis/                .api / .proto 放这里（brick api --api xxx / brick rpc --proto xxx）
└── template/            goctl 模板（svc 接 DB/dao/事务、model 等）
=======
├── go.work               工作区，新建服务后 go work use ./apps/user/api
├── apis/                 .api / .proto 放这里（位置自由，goctl 直接读）
└── template/             goctl 模板（xresp / DB 懒连接 / 事务 / model 等）
>>>>>>> brick-20
```

## 建 api 服务

```bash
<<<<<<< HEAD
brick api user --api apis/user/v1/user.api              # 1. 建 api 服务（首次会拉依赖）
vi apps/user/api/internal/model/user.go                 # 2. 定义表结构
make gen                                                # 3. 生成 query / dao / repo / svc
make all                                                # 4. 编译
=======
mkdir -p apps/user/api && cd apps/user/api
go mod init userapi
goctl api go --api ../../../apis/user/v1/user.api --dir . --home ../../../template --test

cd ~/Projects/{{NAME}}
go work use ./apps/user/api
brick deps apps/user/api        # 钉住 pkg 版本 + tidy
vi apps/user/api/internal/model/user.go
brick gen ./apps/user/api       # 生成 query / dao / repo
make all
>>>>>>> brick-20
```

`--home` 必须指到本项目的 `template/`，否则用的是 goctl 自带模板（没有 xresp、DB、事务）。
goctl 对已存在文件不会覆盖（`exists, ignored generation`），要重生成先删文件。

## 建 rpc 服务

pb 与 client 留在 rpc 模块内，消费方 import `<module>/pb`。

```bash
<<<<<<< HEAD
brick api user --api apis/user/v1/user.api   # apps/user/api
brick rpc user --proto apis/user/v1/user.proto   # apps/user/contract + apps/user/rpc
brick api order --api apis/order/v1/order.api --root services
brick rpc order --proto apis/order/v1/order.proto --root services
brick api user --api apis/user/v1/user.api --test
```

`make gen` 调用 `brick gen`，先装 CLI：

```bash
GOPROXY=https://goproxy.cn GOSUMDB=off go install github.com/291700351/brick-go/cmd/brick@latest
```

生成器也在已发布的 module 里（`pkg/xgen`）：本项目没有 `tools/gen`，也没有
`cmd/gen/main.go`，所有服务共用同一个 CLI。

## 新建 rpc 服务

api 与 rpc 之间隔一层协议契约：pb 放在独立 module，api 只依赖契约，不依赖 rpc 服务，
所以 rpc 里的 gorm/logic 依赖不会漏到 api。

```bash
brick rpc user --proto apis/user/v1/user.proto   # 用你自己的 proto，brick 只读不复制
vi apis/user/v1/user.proto && brick rpc user --proto apis/user/v1/user.proto   # 改完 proto 再跑一次就够
```

产出：

```
apps/user/
├── contract/     module usercontract     user.proto / pb / client.go
└── rpc/          module userrpc          etc/ internal/ user.go
=======
mkdir -p apps/user/rpc && cd apps/user/rpc
go mod init userrpc
cp ../../../apis/user/v1/user.proto ./user.proto     # goctl 只认模块内的 proto
goctl rpc protoc user.proto \
  --go_out=./pb --go_opt=paths=source_relative \
  --go-grpc_out=./pb --go-grpc_opt=paths=source_relative \
  --zrpc_out=. --home ../../../template
rm user.proto

cd ~/Projects/{{NAME}}
go work use ./apps/user/rpc
brick deps apps/user/rpc
>>>>>>> brick-20
```

proto 里 `option go_package = "<rpc module>/pb"`（如 `userrpc/pb`），`package <域>.v1`。
rpc 模板已对齐 api：`main` 挂 `xrpc.UnaryServerInterceptor()`（xerr → gRPC status、panic 兜底、
requestId 进 ctx），`internal/svc` 只放配置——DB 用 `xdao.Init` 登记成懒连接，
`Dsn` 留空就不连库，只做转发的服务不用配库。

业务错误直接 `return nil, xerr.New(xerr.CodeNotFound, "xxx 不存在")`。

## 生成物与 ServiceContext 无关

`brick gen` 只写 `internal/query`、`internal/dao/session_gen.go`、`internal/repo/repo_gen.go`，
不会往 `internal/svc` 塞任何东西。repo 由 ctx 直接构造：

```go
r := repo.NewUserRepo(ctx)                 // 事务优先，否则 xdao 默认连接池
_, err := r.FindById(id)

q := query.Q.User
_, err = r.Query().Where(q.Status.Eq(1)).Order(q.CreatedAt.Desc()).Page(&page, &size)
```

<<<<<<< HEAD
需要 cli 之外的工具链：`goctl`（`go install github.com/zeromicro/go-zero/tools/goctl@v1.9.2`）
与 `protoc` + `protoc-gen-go` / `protoc-gen-go-grpc`。

`contract/<域>v1` 已存在时，再跑 `brick rpc <域> --proto ...` 就是"重新生成"：不需要 `--force`，
只重跑 goctl 并搬 pb；`internal/logic` 是生成时缺则创建、存在则保留，不会被覆盖。
=======
事务：`xdao.Tx(ctx, xdao.DB(ctx), func(tx *gorm.DB) error { ctx = xdao.WithTx(ctx, tx); ... })`，
回调里再用 `repo.NewUserRepo(ctx)` 就落到同一事务。
>>>>>>> brick-20

## 版本与补全

```bash
brick version              # 用 go install ...@vX.Y.Z 装就显示 vX.Y.Z（本地 go build 显示 commit）
source <(brick completion bash)                     # bash
brick completion zsh > "${fpath[1]}/_brick"         # zsh
brick completion fish > ~/.config/fish/completions/brick.fish
```

## 依赖与代理

服务 `go.mod` 里出现的就是 brick 基础库的版本号；`make tidy` 逐个模块 tidy
（显式 `GOWORK=off`，因为 `go mod tidy` 不认 workspace）。

国内网络建议（`goproxy.cn` 对刚发布的版本经常还没索引，阿里云镜像能立刻拿到）：

```bash
go env -w GOPROXY=https://mirrors.aliyun.com/goproxy,https://goproxy.cn,direct
go env -w GONOSUMDB=github.com/291700351/*
```

如果 `make tidy` 报 `no matching versions for query "latest"`、或者 `xctx` 被解析回 `v0.1.1`
（旧 module path），跑一次 `brick deps`：它扫出各服务实际 import 的 brick 包、摘掉旧 require、
按识别到的版本重新 `go get` 并 tidy。

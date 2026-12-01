# {{NAME}}

由 `brick new` 生成，module 为 `{{MODULE}}`。

## 这个仓库里有什么

只有业务侧的东西：构建脚本、goctl 模板、示例 api。建服务靠 CLI，仓库里不放脚手架脚本。

**基础库不在这个仓库里。** `xdao` / `xhttp` / `xresp` / `xerr` / `xgen` 等是已发布的
Go module（`github.com/291700351/brick-go/pkg/...`），各服务在自己的 `go.mod` 里 require。
升级基础库就是 `go get ...@latest`，不用同步源码、也不用跟着上游 rebase。

```
{{NAME}}/
├── Makefile             build / vet / test / tidy / gen
├── go.work              工作区，brick api/rpc 会把新服务登记进来
├── apis/                .api / .proto 放这里（brick api --api xxx / brick rpc --proto xxx）
└── template/            goctl 模板（svc 接 DB/dao/事务、model 等）
```

## 快速开始

```bash
brick api user --api apis/user/v1/user.api              # 1. 建 api 服务（首次会拉依赖）
vi apps/user/api/internal/model/user.go                 # 2. 定义表结构
make gen                                                # 3. 生成 query / dao / repo / svc
make all                                                # 4. 编译
```

建服务统一走 CLI，两个子命令同一套参数：

```bash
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
```

rpc 模板已对齐 api：`main` 挂 `xrpc.UnaryServerInterceptor()`（xerr → gRPC status、panic 兜底、
requestId 进 ctx），`internal/svc` 带 `DB` 与 `Transaction`（`Dsn` 留空就不连库），logic 里
业务错误直接 `return nil, xerr.New(xerr.CodeNotFound, "xxx 不存在")`。

两个模块会被自动登记进 `go.work`，`make all` 会一起编译；rpc 对 contract 是
`require usercontract v0.0.0 + replace ../contract`，等契约发布到私有仓库后可以换成真实版本。

api 侧接线（只 require `usercontract`）：

```go
// internal/svc：UserRpc zrpc.Client（etc：UserRpc: { Endpoints: ["127.0.0.1:8080"] }）
c := usercontract.NewUserClient(svcCtx.UserRpc)
resp, err := c.Ping(ctx, &pb.PingReq{Id: 1})
```

需要 cli 之外的工具链：`goctl`（`go install github.com/zeromicro/go-zero/tools/goctl@v1.9.2`）
与 `protoc` + `protoc-gen-go` / `protoc-gen-go-grpc`。

`contract/<域>v1` 已存在时，再跑 `brick rpc <域> --proto ...` 就是"重新生成"：不需要 `--force`，
只重跑 goctl 并搬 pb；`internal/logic` 是生成时缺则创建、存在则保留，不会被覆盖。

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

`GONOSUMDB` 只跳过自家 brick 包的校验和（新 tag 还没进 sum.golang.org），其它依赖照常校验。

如果 `make tidy` 报 `no matching versions for query "latest"`、或者 `xctx` 被解析回 `v0.1.1`
（旧 module path），跑一次：

```bash
brick deps
```

它会扫出各服务实际 import 的 brick 包、摘掉旧的 require、按识别到的版本重新 `go get` 并 tidy。
`brick api` / `brick rpc` 生成服务时也会直接把版本写进 `go.mod`，不会留 `@latest` 查询。

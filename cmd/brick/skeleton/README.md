# {{NAME}}

由 `brick new` 生成，module 为 `{{MODULE}}`。

## 这个仓库里有什么

只有业务侧的东西：构建脚本、goctl 模板、示例 api、新服务脚本。

**基础库不在这个仓库里。** `xdao` / `xhttp` / `xresp` / `xerr` / `xgen` 等是已发布的
Go module（`github.com/291700351/brick-go/pkg/...`），各服务在自己的 `go.mod` 里 require。
升级基础库就是 `go get ...@latest`，不用同步源码、也不用跟着上游 rebase。

```
{{NAME}}/
├── Makefile             build / vet / test / tidy / gen
├── go.work              工作区，new-api.sh 会把新服务登记进来
├── files/apis/          api 描述文件
├── template/            goctl 模板（svc 接 DB/dao/事务、model 等）
└── script/new-api.sh    scaffold 新服务
```

## 快速开始

```bash
./script/new-api.sh files/apis/user.api apps/user/api   # 1. 建服务（首次会拉依赖）
vi apps/user/api/internal/model/user.go                 # 2. 定义表结构
make gen                                                # 3. 生成 query / dao / repo / svc
make all                                                # 4. 编译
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
brick rpc user            # apps/user/contract + apps/user/rpc，并跑 goctl 生成
brick rpc user --proto path/to/user.proto   # 用已有 proto
```

产出：

```
apps/user/
├── contract/     module usercontract     user.proto / pb / client.go
└── rpc/          module userrpc          etc/ internal/ user.go
```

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

注意 `brick rpc` 会重跑生成，改完 proto 用 `brick rpc <域> --force`；逻辑文件（`internal/logic`）
是生成时缺则创建、存在则保留。

## 依赖与代理

服务 `go.mod` 里出现的就是 brick 基础库的版本号；`make tidy` 逐个模块 tidy
（显式 `GOWORK=off`，因为 `go mod tidy` 不认 workspace）。

国内网络建议：

```bash
go env -w GOPROXY=https://goproxy.cn
go env -w GOSUMDB=off
```

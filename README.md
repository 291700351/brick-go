# brick-go

go-zero + gorm/gen 的 API 服务基座。把"每次开新项目都要重写一遍"的东西固化下来：

- **统一协议**：响应体固定 `{code,msg,data,requestId}`，错误码分区，框架内部错误也归一化
- **自动生成**：`make gen` 扫描 model，生成 `query` / `dao.Session` / `repo` / `svc` 访问器，一张表零手写
- **goctl 模板**：`template/api` 里的模板自带 DB 初始化、事务、统一响应，`goctl --home template` 直接产出可运行服务
- **可独立依赖的基础库**：`pkg/*` 各自一个 module，独立打 tag，别的项目 `go get` 单个包就行

`apps/user/api` 只是**示例**，删掉不影响任何 `pkg`。

## 目录

| 目录 | 内容 |
| --- | --- |
| `apps/` | 业务服务。一个服务一个 module，示例是 `apps/user/api` |
| `pkg/` | 基础库，每包独立 `go.mod` 并单独打 tag：`xctx` `xerr` `xresp` `xhttp` `xdao` `xid` `xjwt` `xvalidator` `xrpc` `xgen` |
| `template/` | goctl 模板。`template/api`、`template/rpc` 都已接 brick（错误归一化、DB、事务），另有 `model/mongo/gateway/kube` |
<<<<<<< HEAD
| `cmd/brick/` | CLI：`brick new` 建项目、`brick api`/`brick rpc` 建服务、`brick gen` 生成 dao/repo、`brick completion` 出补全；`cmd/brick/skeleton/` 是新项目骨架 |
| `apis/`（推荐，位置自由） | `.api` / `.proto` 定义，`brick api/rpc` 只读不复制 |
=======
| `cmd/brick/` | CLI：`brick new` 建项目、`brick gen` 生成 query/dao/repo、`brick deps` 钉依赖版本、`brick completion` 出补全；`cmd/brick/skeleton/` 是新项目骨架 |
| `apis/`（推荐，位置自由） | `.api` / `.proto` 定义，goctl 直接读你指定的文件 |
>>>>>>> brick-20
| `script/` | `release.sh`（给子模块打 tag）；建服务统一走 CLI，不再有 `new-api.sh` |
| `go.work` | 工作区：把 apps 与 pkg 串起来，本地改动互相可见，**必须提交** |

## 快速开始

```bash
git clone https://github.com/291700351/brick-go.git && cd brick-go

make all       # 逐个模块 build + vet
make test      # 逐个模块 go test
make gen       # 扫 apps/*/*/internal/model，生成 query / dao / repo
make example   # 起示例服务（先改 apps/user/api/etc/user-api.yaml 的 DB.Dsn）
```

Go 版本以 `go.work` 为准（当前 `1.27.3`），首次构建会自动拉 toolchain；`GOPROXY=https://goproxy.cn,direct` 可加速。

命令都写在 `Makefile` 里，`make help` 有清单。模块清单是 `find . -name go.mod` 自动发现的，**新服务不用改 Makefile**。

## 用 CLI 创建新项目

`cmd/brick` 是个可执行程序，`brick new` 建出来的项目**只带模板与脚本，不带基础库源码**：
`pkg/*` 是已发布的 Go module，新项目在自己的 `go.mod` 里 require 它们，升级靠 `go get ...@latest`。

二进制里内嵌的是"项目骨架"（`cmd/brick/skeleton/` + `template/`），解压即可用，
不需要 clone 本仓库，也不需要用 GitHub 的模板功能。

```bash
GOPROXY=https://goproxy.cn GOSUMDB=off go install github.com/291700351/brick-go/cmd/brick@latest
# 或者在仓库里：make cli，然后 ./bin/brick new ...

brick new ~/Projects/myapp github.com/you/myapp
```

建出来的目录：

```
myapp/
├── Makefile              build / vet / test / tidy / gen
<<<<<<< HEAD
├── go.work               工作区，brick api/rpc 会把服务登记进来
├── apis/                 .api / .proto 放这里（位置自由，由 --api / --proto 指定）
=======
├── go.work               工作区，新建服务后 go work use 登记进来
├── apis/                 .api / .proto 放这里（位置自由，goctl 直接读）
>>>>>>> brick-20
└── template/             goctl 模板
```

没有 `pkg/`、没有 `apps/`、没有 `tools/gen`，也没有每个服务各自的 `cmd/gen`。

`cmd/brick` 只依赖标准库，`go.mod` 声明 `go 1.21`——**Go ≥ 1.21 都能直接装**，不会触发 toolchain 下载。
国内网络装不上时基本是这两类，都跟 CLI 本身无关：

```bash
# 1) sumdb 校验 404 或 "Could not connect to github.com"
#    新打的 tag 还没被 sum.golang.org 收录，或 github 直连不通：走代理 + 跳过校验
GOPROXY=https://goproxy.cn GOSUMDB=off go install github.com/291700351/brick-go/cmd/brick@latest
# 永久生效：go env -w GOPROXY=https://goproxy.cn,direct && go env -w GOSUMDB=off

# 2) invalid version / unknown revision
#    cmd/brick/vX.Y.Z 这个 tag 没推上去（git push origin --tags）。@latest 只认子目录模块自己的 tag
```

| `brick new` 参数 / 选项 | 说明 |
| --- | --- |
| `<目标目录>` | 必须不存在、为空，或显式加 `--force`；绝不默认覆盖已有项目 |
| `<module 前缀>` | 本项目的 Go module 前缀，写进服务 `go.mod`、README 与示例 |
| `-g, --git` | 顺手 `git init` + 首次提交 |
| `-f, --force` | 目标目录非空也写入（会覆盖同名文件） |

### 建服务：goctl + 本项目模板

brick **不再提供 api / rpc 生成子命令**：建服务、生成 pb 都交给 goctl，brick 只负责项目骨架、
模板和 `gen`（query/dao/repo）。模板在项目根的 `template/`，goctl 用 `--home` 指过去。

**api 服务**

```bash
cd ~/Projects/myapp
<<<<<<< HEAD
brick api user --api apis/user/v1/user.api              # 1. 建 api 服务（apps/user/api，首次会拉依赖）
vi apps/user/api/internal/model/user.go                 # 2. 定义表结构
make gen                                                # 3. 生成 query/dao/repo/svc（= brick gen）
make all                                                # 4. 编译
=======
mkdir -p apps/user/api && cd apps/user/api
go mod init userapi

goctl api go \
  --api ../../../apis/user/v1/user.api \
  --dir . --home ../../../template \
  --test          # 可选：连带 handler/logic 测试

cd ~/Projects/myapp
go work use ./apps/user/api
brick deps apps/user/api      # 钉 pkg 版本 + tidy（内部 GOWORK=off，tidy 不认 workspace）
>>>>>>> brick-20
```

**rpc 服务（pb 在 rpc 模块内）**

```bash
<<<<<<< HEAD
brick api user --api apis/user/v1/user.api        # apps/user/api
brick rpc user --proto apis/user/v1/user.proto    # apps/user/contract + apps/user/rpc
brick api order --api apis/order/v1/order.api --root services
brick rpc order --proto apis/order/v1/order.proto --root services
brick api user --api apis/user/v1/user.api --test # 连带 handler/logic 测试
```

两个命令都必须给出描述文件：`--api` 指 `.api`，`--proto` 指 `.proto`。都不复制进服务目录，
直接读你给的文件；只想先要个骨架时用 `--init-api` / `--init-proto`。
=======
cd ~/Projects/myapp
mkdir -p apps/user/rpc && cd apps/user/rpc
go mod init userrpc

cp ../../../apis/user/v1/user.proto ./user.proto   # goctl 只认模块内的 proto
goctl rpc protoc user.proto \
  --go_out=./pb --go_opt=paths=source_relative \
  --go-grpc_out=./pb --go-grpc_opt=paths=source_relative \
  --zrpc_out=. --home ../../../template
rm user.proto

cd ~/Projects/myapp
go work use ./apps/user/rpc
brick deps apps/user/rpc
```

proto 里 `option go_package` 写成 `<rpc module>/pb`（如 `userrpc/pb`），`package` 用 `<域>.v1`；
不写 `go_package` 会生成 `pb_pb` 这类编不过的包名。goctl 1.9.2 必须显式给
`--go_out` / `--go-grpc_out`，配 `paths=source_relative` 才会把 pb 放在 `./pb`，
否则路径会按 `go_package` 叠一层（`pb/userrpc/pb/...`）。

pb 与 client 都留在 rpc 模块里：调用方 import `userrpc/pb` 即可，不用再加 contract 模块。
代价是消费方会连带 rpc 模块依赖（go-zero / gorm / brick pkg），纯契约共享时再抽独立模块。

**goctl 通用开关**（也就是 brick 之前透传的那几个，现在直接用原生命令）

| 参数 | 作用 |
| --- | --- |
| `--home <目录>` | 模板目录，必须指到项目的 `template/`，否则用的是 goctl 自带模板（没有 xresp / DB / 事务） |
| `--style <名字>` | 文件命名风格，默认 `gozero`；`--style=goctl` 之类按 goctl 文档来 |
| `--remote <repo>` | 用远端模板仓库，和 `--home` 互斥、优先级更高 |

注意：`goctl` 对**已存在文件**是 `exists, ignored generation`，改了 `.api` / `.proto` 想重生成骨架时，
先删目标文件或换成临时目录，别指望它覆盖。
>>>>>>> brick-20

### brick gen

```bash
brick gen                        # 扫描 ./apps 下带 internal/model 的服务
brick gen ./apps/order/api       # 只生成一个
brick gen -root .                # 服务不在 apps/ 下
```

生成 `internal/query`、`internal/dao/session_gen.go`、`internal/repo/repo_gen.go` 三份，
**不碰 `internal/svc`**：repo 由 ctx 直接构造，跟 ServiceContext 没有关系。
生成器在 `pkg/xgen`（已发布），CLI 只负责找服务、写临时 main、`go run` 它；
服务 `go.mod` 里没 require xgen 时，`brick gen` 会按代理可用版本自动 `go get`（低于最新会自动升级）。

改动模型名 / `TableName` 后重跑不用先删 `internal/query`：gen 会清掉带 gorm gen 头注释的旧文件。

### pkg 版本是怎么定的（不用 @latest）

`@latest` 对新打 tag 的仓库不可靠：代理的 latest 索引和 sum.golang.org 往往还没收录，
`go mod tidy` 会直接报 `no matching versions for query "latest"` 或者 sumdb 404。
所以 CLI 一律先解析出**具体版本号**，再写进 `go.mod`：

1. 请求代理的 `/<module>/@v/list`（不走 sumdb，最快看到新 tag）、`go list -m -versions`（含 `GOPROXY` 里的 `direct`）、以及内置镜像，**取这些来源里最大的正式版本**
2. 都拿不到就用 CLI 内置的 `pkgFallback`（由 `cmd/brick/deps.go` 的 `pkgVersion` 铺满），离线也能定版本

代理链路上会自动补一个阿里云镜像 `https://mirrors.aliyun.com/goproxy`（插在 `direct` 之前）：
`goproxy.cn` / `goproxy.io` 对刚推上去的新仓库经常返回
`not found: ... git ls-remote ... failed`（是代理自己连不上 GitHub），阿里云镜像通常能立刻拿到。
`GOPROXY=off` 时不会加镜像。

`brick deps` 会把用到的 `pkg/*` 以显式版本写进服务 `go.mod`，
之后 `go mod tidy` 就不会再对这些模块发 `@latest` 查询。tidy 里同时带
`GONOSUMDB=github.com/291700351/*`，只跳过自家模块的 sumdb 校验（其它模块照常）。

### brick deps：修已有项目的依赖

老项目如果已经踩过 `no matching versions for query "latest"`、回退到 `v0.1.1`（旧 module path）这类问题：

```bash
brick deps                 # 扫描 apps 下每个服务模块
brick deps -root services  # 换根目录
```

它做三件事：扫 `.go` 文件找出实际 import 的 `pkg/<名>`（没用到的不碰）→ 先 `go mod edit -droprequire`
摘掉旧 require（包括 `icelee` 前缀的历史条目，留着它们 `go get` 任何一包都会解析失败）→
按识别到的版本 `go get` 并 `tidy`。跑完 `go list -m all | grep brick-go` 应该全是新版本。

<<<<<<< HEAD
### brick rpc：协议契约 + rpc 服务

proto 由你自己维护，brick **不生成、不复制**；pb 单独一个契约模块，只放 pb，不放 client 包装：

```
apis/user/v1/user.proto                        ← 你的 proto（--proto 指定，brick 只读）
apps/user/
├── contract/   module usercontract   userv1/  ← api 只依赖这个
└── rpc/        module userrpc        etc/ internal/ user.go
```

```bash
brick rpc user --proto apis/user/v1/user.proto   # 必填
brick rpc user --init-proto                      # 没有 proto 时生成一份骨架
brick rpc user --proto ... --force               # 目标目录已存在时强制重跑
brick rpc user --proto ... --no-tidy             # 不联网，自己 tidy
```

一条命令做了这些事：建两个 module（`<域>contract` / `<域>rpc`）并登记进 `go.work`；把 proto 复制到
rpc 模块根（goctl 只认模块内的 proto 名），同时把 `go_package` 改成 `<域>contract/<域>v1`——**你的 proto 文件不改一个字节**；
在 rpc 模块根跑 `goctl rpc protoc`（pb 生成到 `rpc/<域>v1`）；把 `<域>v1` 搬到 contract；删掉 goctl 顺手生成的
client 桩目录；给 rpc 的 go.mod 补 `require + replace`；最后两个模块各跑一次 `GOWORK=off go mod tidy`。

pb 的 Go 包名是 `<域>v1`，和 proto 的 `package <域>.v1` 对齐，后面加 v2 不冲突。契约模块里没有 client 包装，
所以调用方只需要 pb + zrpc：

```go
import userv1 "usercontract/userv1"

c := userv1.NewUserClient(svcCtx.UserRpc.Conn())   // svcCtx.UserRpc 是 zrpc.Client
```

为什么非要在 rpc 模块根跑 goctl：它推 pb 的 import 用的是「proto 里的 go_package」，从仓根或 contract 目录跑
都会把 cwd 拼进去（实测生成 `<域>rpc/tmp/.../apps/<域>/contract/pb` 这类编不过的路径）。

需要的工具：`goctl` v1.9.2、`protoc`、`protoc-gen-go`、`protoc-gen-go-grpc`。
rpc 的 `internal/logic` 不会被重跑覆盖，proto 改动只影响 pb 与 server/main 骨架。

=======
>>>>>>> brick-20
### 改了骨架或模板要重新打包

CLI 内嵌的是编译期生成的 `cmd/brick/scaffold.tar.gz`，由 `cmd/brick/skeleton/` 与仓库根的
`template/` 组成。改了这两处必须重打，否则 `brick new` 建出来的还是旧内容：

```bash
cd cmd/brick && go generate ./...     # 等价 go run ./internal/pack -out scaffold.tar.gz
```

打包器会校验骨架完整性（缺 `Makefile`/`go.work`/`template/api` 直接报错），
并拒绝把 `pkg/`、`apps/`、`cmd/` 打进去。

### 发布到 GitHub（版本统一）

仓库内开发靠 `go.work`，不打 tag 也能编；但**别的项目取用**必须靠 tag。
<<<<<<< HEAD
`pkg/*` 与 `cmd/brick` 现在**统一一个版本号**（如 `v0.2.3`），不再各自升版本：

| 用途 | tag |
| --- | --- |
| `go get .../pkg/xdao@v0.2.3` | `pkg/xdao/v0.2.3` |
| `go install .../cmd/brick@v0.2.3` | `cmd/brick/v0.2.3` |
=======
`pkg/*` 与 `cmd/brick` 现在**统一一个版本号**（如 `v0.2.4`），不再各自升版本：

| 用途 | tag |
| --- | --- |
| `go get .../pkg/xdao@v0.2.4` | `pkg/xdao/v0.2.4` |
| `go install .../cmd/brick@v0.2.4` | `cmd/brick/v0.2.4` |
>>>>>>> brick-20

一条命令打齐本机所有 tag、可选重置旧 tag、可选推远端：

```bash
git push origin master                       # tag 必须指向已推送的提交
<<<<<<< HEAD
./script/release.sh v0.2.3                   # 只打本机 tag（dry-run 可加 --dry-run）
./script/release.sh v0.2.3 --reset --push     # 删旧 tag（本机+远端）并推送新 tag
=======
./script/release.sh v0.2.4                   # 只打本机 tag（dry-run 可加 --dry-run）
./script/release.sh v0.2.4 --reset --push     # 删旧 tag（本机+远端）并推送新 tag
>>>>>>> brick-20
```

脚本做的事：

1. 工作区干净检查、`HEAD == origin/master` 检查；
2. 校验 `pkg/*/go.mod` 里 brick 内部依赖已经是目标版本（版本归一化没做完就退出）；
3. `--reset`：删掉 `pkg/*/v*` 与 `cmd/brick/v*` 的旧 tag（远端一并删）；
4. 给 `pkg/*`（10 个模块）+ `cmd/brick` 打 annotated tag；
5. `--push`：`git push --force` 逐个推 tag（重置后同一版本号指向新提交，必须 force）。

版本号只在一个地方改：`cmd/brick/deps.go` 里的 `pkgVersion` 常量（`pkgFallback` 由它铺满各模块）。
**改版本时三处要一起改**：`pkgVersion`、`pkg/*/go.mod` 里的互相依赖、以及 README 里的示例版本。

删掉旧 tag 后，老项目里的 `go.mod`/`go.sum` 会因为找不到旧版本而报错，让它跑一次
`brick deps`（见上节）把依赖升到统一版本即可。

## 分层

```
HTTP
 └─ handler      只做路由绑定：xhttp.Bind*(svcCtx, NewXxxLogic, (*XxxLogic).Xxx)   一行
     └─ logic   业务：参数校验(xvalidator)、事务(xdao.Tx)、编排 repo；返回 (resp, err)
         └─ repo   数据源编排：缓存 → DB → 远程，业务只认 repo 方法
             └─ dao.Session  一次请求一个：有事务走事务，否则走连接池
                 └─ xdao.ChainDao  gorm/gen 类型安全查询 + 全表写守卫
                     └─ MySQL
```

| 层 | 该做 | 不该做 |
| --- | --- | --- |
| handler | 绑定 logic 方法 | 拼 JSON、判错误、写业务分支 |
| logic | 校验入参、开事务、调 repo | 直接摸 `*gorm.DB` / `dao.Session` |
| repo | 缓存/DB/远程编排、字段裁剪 | 处理 HTTP 语义、返回 `types.XxxResp` |
| dao.Session | 按表给出 `ChainDao` | 写业务条件（那是 repo 的事） |

事务用 ctx 承载，不用把 `tx` 一路透传：

```go
err := xdao.Tx(ctx, xdao.DB(ctx), func(tx *gorm.DB) error {
    // 回调里的 ctx 已绑定事务：之后 NewXxxRepo(ctx) 全部落到同一个事务
    ctx = xdao.WithTx(ctx, tx)
    _, err := repo.NewUserRepo(ctx).UpdatesById(id, map[string]any{"status": 2})
    return err
})
```

### 登录态

api 文件里给路由组声明 `jwt: JwtAuth`，模板会生成 `jwtRoutes(serverCtx, routes...)`，把 `svcCtx.JWTAuth`
挂到这组路由上；`JWTAuth` 由 `xhttp.JWTAuth(manager, xhttp.ClaimsToCtx)` 构造：校验 token → 把 userId / role 写进 ctx。

logic 里直接取，不用再解一遍 token：

```go
uid := xctx.UserID(l.ctx)   // 0 = 未登录
role := xctx.Role(l.ctx)
```

签发用 `pkg/xjwt`。**不要再加 `rest.WithJwt`**：两套校验并存的结果是"框架放行了，但 logic 拿不到用户"。

## 统一协议

所有接口（含 404、限流、参数解析失败）都返回同一个结构：

```json
{"code": 0, "msg": "ok", "data": {...}, "requestId": "9f2c..."}
```

| code | 含义 | HTTP |
| --- | --- | --- |
| `0` | 成功 | 200 |
| `1xxxx` | 参数（10001 非法 / 10002 缺失 / 10003 类型） | 400 |
| `2xxxx` | 认证与权限（20001 未登录 / 20002 凭据错 / 20003 无权限） | 401/403 |
| `3xxxx` | 业务（30001 不存在 / 30002 冲突） | 200 |
| `42901` | 限流 | 429 |
| `5xxxx` | 系统（50000 内部 / 50200 上游） | 500/502 |

- 业务错误默认 HTTP 200，只有认证/权限/限流这类"客户端该走特定分支"的才带非 200 状态。
- `requestId` 由 `xhttp.RequestId()` 中间件生成或透传，写进 ctx，SQL 日志与响应体共用一个值。
- handler 侧无需关心：模板生成的 `main` 已注册 `httpx.SetErrorHandlerCtx(xresp.ErrorHandlerCtx)` 与 `rest.WithNotFoundHandler`。

## rpc 服务与错误归一化

`template/rpc` 与 `template/api` 同一套约定：`pkg/xrpc` 负责把 `xerr` 的业务错误转成 gRPC status，
客户端再还原回来。用 goctl 直接生成即可：

```bash
cd apps/user/rpc
goctl rpc protoc user.proto --go_out=./pb --go_opt=paths=source_relative \
  --go-grpc_out=./pb --go-grpc_opt=paths=source_relative --zrpc_out=. --home ../../../template
```

生成出来的东西：

- `main` 注册 `xrpc.UnaryServerInterceptor()`：panic 兜成 `Internal`、requestId 进 ctx（`xctx.RequestId`）、失败打日志
- `internal/config` 带 `DB` 段（与 api 完全同名字段），`Dsn` 留空就不连库
- `internal/svc` 持有 `*gorm.DB`，`DBFrom(ctx)` 自动落到事务、`Transaction(ctx, fn)` 复用外层事务
- `internal/logic` 里业务错误直接 `return nil, xerr.New(xerr.CodeNotFound, "xxx 不存在")`，不用自己拼 status

错误码映射（`pkg/xrpc` 双向映射，客户端拿到仍是 `*xerr.Error`）：

| xerr | gRPC |
| --- | --- |
| 1xxxx 参数 | `InvalidArgument` |
| 20001/20002 | `Unauthenticated` |
| 20003/20004 | `PermissionDenied` |
| 30001 | `NotFound` |
| 30002 | `AlreadyExists` |
| 42901 | `ResourceExhausted` |
| 5xxxx | `Internal` / `Unavailable` |

客户端创建时记得挂拦截器，否则拿到的是原始 status：

```go
zrpc.MustNewClient(c.UserRpc, zrpc.WithUnaryClientInterceptor(xrpc.UnaryClientInterceptor()))
```

两个 goctl 侧的坑（与模板无关，但会撞上）：

- `option go_package` 别写 `"xxx/pb;pb"`。goctl 1.9.2 会把它渲染成 `pb_pb.Xxx` 且 import 不带别名，生成即编译失败；写 `"xxx/pb"`（包名自动取 `pb`）就正常。
- `gorm.io/plugin/dbresolver` 必须 ≥ `v1.6.2`（`pkg/xdao`/`pkg/xgen` 已固定），旧的 `v1.5.3` 与 gorm ≥ v1.30 不兼容（`undefined: gorm.Stmt`）。

## 新建一个服务

```bash
<<<<<<< HEAD
# 1) 写 api 定义（放你自己的位置，brick 只读不复制）
vim apis/order/v1/order.api

# 2) 生成（先建 module 并 go work use，再 goctl，顺序不能反）
brick api order --api apis/order/v1/order.api --test
```

产出直接可用：`config` 带 `DB` 段、`svc` 带 `DB/DAO/Transaction`、handler 一行、`main` 注册统一错误处理、四类测试（handler / logic / svc / 集成）。

手动执行等价于：

```bash
cd apps/order/api
goctl api go -api ../../../apis/order/v1/order.api -dir . --home ../../../template --test
```

`--home` 必须指向仓库 `template/`，否则用的是 goctl 自带模板（没有 DB / dao / 事务 / 统一响应）。
=======
mkdir -p apps/order/api && cd apps/order/api
go mod init orderapi
goctl api go --api ../../../apis/order/v1/order.api --dir . --home ../../../template --test
cd ~/Projects/myapp && go work use ./apps/order/api && brick deps apps/order/api
```

产出直接可用：`config` 带 `DB` 段、`svc` 只放配置与 JWT、handler 一行、`main` 注册统一错误响应；
`xdao` 是懒连接，纯转发 rpc 的服务不配 `DB.Dsn` 也能启动。
>>>>>>> brick-20

## 加一张表

```go
// apps/order/api/internal/model/order.go
type Order struct {
    xdao.SnowflakeModel
    No     string `gorm:"size:64;uniqueIndex" json:"no"`
    Status int8   `gorm:"default:1" json:"status"`
}

func (*Order) TableName() string { return "orders" }
```

```bash
make gen
```

生成三处，都不用手写，也不经过 ServiceContext：

| 产物 | 用法 |
| --- | --- |
| `internal/query/orders.gen.go` | gorm/gen 的 DO 与类型安全字段（条件从 `query.Q.Order` 取） |
| `internal/dao/session_gen.go` | `dao.From(ctx)`（事务优先，否则默认池）；`s.Orders()`、`s.OrdersFindById(id)` 等按表透传 |
| `internal/repo/repo_gen.go` | `repo.NewOrderRepo(ctx).FindById(id)`（缓存→DB→远程）；`Query()` 直出链式 `Where/Order/Page` |

生成物文件名都带 `_gen`（下次生成会覆盖）。**不要往 repo 里加查询方法**：业务条件用
`repo.NewOrderRepo(ctx).Query()` 现场拼；缓存实现这类真扩展才写 `internal/repo/*_repo_ext.go`。

## 模板清单（`template/api`）

| 文件 | 作用 |
| --- | --- |
| `handler.tpl` | 一行 `xhttp.Bind*`，无重复骨架 |
| `handler_test.tpl` | httptest 断言 `code`，有请求体才生成"非法 body"用例 |
| `logic.tpl` / `logic_test.tpl` | logic 骨架；测试默认 `t.Skip`，补完 mock 再放开 |
| `routes.tpl` / `middleware.tpl` | 路由与中间件 |
| `config.tpl` / `etc.tpl` | 配置结构（含 `DB` 映射 `xdao.Config`）、yaml 样例 |
| `context.tpl` | `ServiceContext`：只放配置与 JWT；DB 配置用 `xdao.Init` 登记成懒连接，不建连接、不放 DAO |
| `main.tpl` | 注册统一错误处理 + `rest.WithNotFoundHandler` |
| `svc_test.tpl` / `integration_test.tpl` | 不连库的 svc 测试、真起服务真端口的集成测试（DSN 为占位值时跳过） |
| `sse_handler.tpl` / `sse_logic.tpl` | SSE 路由 |
| `types.tpl` / `route-addition.tpl` / `template.tpl` | 类型、增量路由、api 定义样例 |

## 基础库

| 包 | 一句话 | 文档 |
| --- | --- | --- |
| `xctx` | 请求级 ctx 键（requestId） | [README](pkg/xctx/README.md) |
| `xerr` | 错误模型与业务码 | [README](pkg/xerr/README.md) |
| `xresp` | 统一响应体、分页、错误处理回调 | [README](pkg/xresp/README.md) |
| `xhttp` | 中间件 + handler 胶水（`Handle*` / `Bind*`） | [README](pkg/xhttp/README.md) |
| `xvalidator` | 参数校验 + 中文文案 | [README](pkg/xvalidator/README.md) |
| `xjwt` | HS256 签发/校验 | [README](pkg/xjwt/README.md) |
| `xdao` | GORM 接入层、`ChainDao`、事务、全表写守卫 | [README](pkg/xdao/README.md) |
| `xid` | 雪花 ID（零依赖） | [README](pkg/xid/README.md) |

### 被外部服务引用

每个 `pkg/*` 都是独立 module，`go.mod` 里的 `replace ../xctx` 这类写法**只在仓库内（`go.work`）生效**。
别的项目 `go get` 它时 replace 会被忽略，依赖按 `require` 的版本从远端拉——所以被依赖的包必须真的打过 tag，
否则报 `unknown revision`。

<<<<<<< HEAD
tag 形式是 `<模块目录>/v<版本>`（Go 规范），版本全仓统一，例如 `pkg/xerr/v0.2.3`：

```bash
make release v=v0.2.3                     # = script/release.sh v0.2.3
make release v=v0.2.3 ARGS="--reset --push"  # 删旧 tag + 推远端
=======
tag 形式是 `<模块目录>/v<版本>`（Go 规范），版本全仓统一，例如 `pkg/xerr/v0.2.4`：

```bash
make release v=v0.2.4                     # = script/release.sh v0.2.4
make release v=v0.2.4 ARGS="--reset --push"  # 删旧 tag + 推远端
>>>>>>> brick-20
```

别的服务里引用（版本号都写成同一个）：

```go
require (
<<<<<<< HEAD
	github.com/291700351/brick-go/pkg/xdao  v0.2.3
	github.com/291700351/brick-go/pkg/xhttp v0.2.3
=======
	github.com/291700351/brick-go/pkg/xdao  v0.2.4
	github.com/291700351/brick-go/pkg/xhttp v0.2.4
>>>>>>> brick-20
)
```

```bash
<<<<<<< HEAD
go get github.com/291700351/brick-go/pkg/xdao@v0.2.3
=======
go get github.com/291700351/brick-go/pkg/xdao@v0.2.4
>>>>>>> brick-20
```

发布顺序：**先 `script/release.sh vX.Y.Z --push` 把 tag 推上去，再建服务/升级依赖**。
`brick gen` 用到 `pkg/xgen`、`brick deps` 写进服务 `go.mod` 的版本来自 `pkgVersion`（`cmd/brick/deps.go`），
tag 还没上线就会拉不到。

两个约束：

- **改完代码要新版本才对外可见**：同一个版本号上的改动，外部项目拉到的是旧内容。
- **版本统一升级**：`pkg/*` 内部互相 require 的版本必须一起改成新版本（`release.sh` 会先校验，
不一致直接退出），避免外部项目拿到不匹配的组合。

## 约定

- **主键统一 `Id`**：模型字段、生成物方法（`FindById` / `UpdatesById` / `DeleteById` / `ExistsById`）全部 `Id`，不出现 `ID` 混写。
- **错误只走 `xerr`**：`return xerr.ErrRecordNotFound` 或 `xerr.Newf(code, ...)`；`fmt.Errorf` 直出会落到 500。
- **repo 不给 logic 之外的人用**：logic 里不要出现 `dao.Session`。
- **生成物不手改**：`*_gen.go`、`internal/query`、`handler/routes.go` 由生成器维护；要改行为改模板或写扩展文件。
- **`go.work` 与 `go.work.sum` 必须提交**：本仓库靠它们串多模块与 `replace`，被忽略后 clone 直接构建不了。

## 常见坑

| 现象 | 原因与解法 |
| --- | --- |
| `goctl` 报 `go.mod already exists` | 新模块没有先 `go work use`，goctl 里 `go env GOMOD` 得到 `/dev/null` 误判成非模块。先 `go mod init` + `go work use` 再跑 goctl |
| `module api appears multiple times` | 一个 `go.work` 不能有两个同名 module，新服务 module 名默认 `<父目录>api` |
| 工作区构建报 `-mod=mod` 冲突 | workspace 模式不能带 `-mod=mod`，用 `GOFLAGS= make build` |
| 重新生成后 handler 没变 | goctl 对已存在文件是 `exists, ignored generation`，删掉目标文件再生成，或先 scaffold 到临时目录再拷 |
| 示例服务起不来 | `etc/user-api.yaml` 的 `DB.Dsn` 还是 `CHANGE_ME`，改成真实 MySQL |
| 改了 model 但 dao 没更新 | 忘了 `make gen`；生成器只认 `apps/*/*/internal/model` 下的导出 struct |
| `make gen` 说「没有找到带 internal/model 的服务」 | 服务刚 scaffold、还没写 model；`internal/dao` 与 `internal/query` 是生成的，没有模型就不会生成，`svc` 也就编译不过 |
| `no matching versions for query "latest"` / sumdb 404 | 代理没索引新 tag，或 `sum.golang.org` 还没收录。跑 `brick deps`（会补阿里云镜像 + 只跳过自家模块的 sumdb），或手动 `GOPROXY=https://mirrors.aliyun.com/goproxy,direct GONOSUMDB='github.com/291700351/*' go mod tidy` |
| `pkg/xctx@v0.1.1 ... declares its path as github.com/icelee/...` | 用了改名前的旧 tag：`brick deps` 会先摘掉旧 require 再按新版本装；手工修就是 `go mod edit -droprequire` 后重新 `go get` |

## 测试

```bash
make test                 # 全仓
cd pkg/xresp && go test -cover ./...   # 单包 + 覆盖率
```

`pkg` 的测试都在包内（`*_test.go`），不依赖 MySQL；`xdao.ChainDao` 需要 `gorm/gen` 生成的 DO 与真实库，行为验证放在服务的集成测试里（`apps/user/api/user-api_test.go`，DSN 不可用时自动跳过）。

# brick-go

go-zero + gorm 的 API 服务基座。把"每次开新项目都要重写一遍"的东西固化下来：

- **统一协议**：响应体固定 `{code,msg,data,requestId}`，错误码分区，框架内部错误也归一化
- **手写 repo，不生成**：`xdao.DB(ctx)` 取连接、`xdao.RunTx` 走事务、`xdao.TranslateGormErr` 归一错误，repo 就是普通 Go 代码
- **goctl 模板**：`template/api` 里的模板自带 DB 初始化、事务、统一响应，`goctl --home template` 直接产出可运行服务
- **可独立依赖的基础库**：`pkg/*` 各自一个 module，独立打 tag，别的项目 `go get` 单个包就行

仓库里**不带业务服务**：`pkg/*` 是基座、`template/` 是 goctl 模板、`cmd/brick` 是脚手架 CLI，
新建服务按下面的步骤在自己的项目里生成。

## 目录

| 目录 | 内容 |
| --- | --- |
| `pkg/` | 基础库，每包独立 `go.mod` 并单独打 tag：`xctx` `xerr` `xresp` `xhttp` `xvalidator` `xjwt` `xid` `xdao` `xrpc`（`xgen` 仅保留历史生成能力）。用法见下文[「基础库」](#基础库) |
| `template/` | goctl 模板。`template/api`、`template/rpc` 都已接 brick（错误归一化、DB、事务），另有 `model/mongo/gateway/kube` |
| `cmd/brick/` | CLI：`brick new` 建项目、`brick deps` 钉依赖版本、`brick completion` 出补全（**不做代码生成**）；`cmd/brick/skeleton/` 是新项目骨架 |
| `apis/`（推荐，位置自由） | `.api` / `.proto` 定义，goctl 直接读你指定的文件 |
| `script/` | `release.sh`（给子模块打 tag）；建服务统一走 CLI，不再有 `new-api.sh` |
| `go.work` | 工作区：把 `cmd/` 与 `pkg/*` 串起来，本地改动互相可见，**必须提交** |

## 快速开始

```bash
git clone https://github.com/291700351/brick-go.git && cd brick-go

make all       # 逐个模块 build + vet
make lint      # 逐个模块 staticcheck（首次自动装到 bin/staticcheck，不依赖 PATH）
make vuln      # 逐个模块 govulncheck（Go 官方漏洞库，首次自动装到 bin/govulncheck）
make test      # 逐个模块 go test
```

Go 版本以 `go.work` 为准（当前 `1.27.4`，工具链补丁版本别降：`1.27.4` 修了 stdlib 的漏洞），首次构建会自动拉 toolchain；`GOPROXY=https://goproxy.cn,direct` 可加速。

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
├── Makefile              build / vet / test / tidy
├── go.work               工作区，新建服务后 go work use 登记进来
├── apis/                 .api / .proto 放这里（位置自由，goctl 直接读）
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
| `<module 前缀>` | 本项目的 Go module 前缀，写入 README，并用于服务模块路径示例 |
| `-g, --git` | 顺手 `git init` + 首次提交 |
| `-f, --force` | 目标目录非空也写入（会覆盖同名文件） |

### 建服务：goctl + 本项目模板

brick **不提供任何代码生成子命令**：建服务、生成 pb 都交给 goctl，brick 只负责项目骨架与模板
（`brick new` / `brick deps` / `brick completion`）。模板在项目根的 `template/`，goctl 用 `--home` 指过去，
query/dao/repo 也一并由 goctl 的 `model` 模板产出，repo 再按需手写。

**api 服务**

```bash
cd ~/Projects/myapp
mkdir -p apps/user/api && cd apps/user/api
go mod init github.com/you/myapp/apps/user/api

cd ../../..
go work use ./apps/user/api      # 先登记，goctl 才能从 go.mod 取到正确的 module path
cd apps/user/api

goctl api go \
  --api ../../../apis/user/v1/user.api \
  --dir . --home ../../../template \
  --test          # 可选：连带 handler/logic 测试

cd ~/Projects/myapp
brick deps apps/user/api      # 钉 pkg 版本 + tidy（内部 GOWORK=off，tidy 不认 workspace）
```

**rpc 服务（pb 在 rpc 模块内）**

```bash
cd ~/Projects/myapp
mkdir -p apps/user/rpc && cd apps/user/rpc
go mod init github.com/you/myapp/apps/user/rpc

cd ../../..
go work use ./apps/user/rpc
cd apps/user/rpc

cp ../../../apis/user/v1/user.proto ./user.proto   # goctl 只认模块内的 proto
goctl rpc protoc user.proto \
  --go_out=./pb --go_opt=paths=source_relative \
  --go-grpc_out=./pb --go-grpc_opt=paths=source_relative \
  --zrpc_out=. --home ../../../template
rm user.proto

cd ~/Projects/myapp
brick deps apps/user/rpc
```

proto 里 `option go_package` 写成 `<rpc module>/pb`（如 `github.com/you/myapp/apps/user/rpc/pb`），`package` 用 `<域>.v1`；
不写 `go_package` 会生成 `pb_pb` 这类编不过的包名。goctl 1.9.2 必须显式给
`--go_out` / `--go-grpc_out`，配 `paths=source_relative` 才会把 pb 放在 `./pb`，
否则路径会按 `go_package` 叠一层（`pb/userrpc/pb/...`）。

pb 与 client 都留在 rpc 模块里：调用方 import `github.com/you/myapp/apps/user/rpc/pb` 即可，不用再加 contract 模块。
代价是消费方会连带 rpc 模块依赖（go-zero / gorm / brick pkg），纯契约共享时再抽独立模块。

**goctl 通用开关**（也就是 brick 之前透传的那几个，现在直接用原生命令）

| 参数 | 作用 |
| --- | --- |
| `--home <目录>` | 模板目录，必须指到项目的 `template/`，否则用的是 goctl 自带模板（没有 xresp / DB / 事务） |
| `--style <名字>` | 文件命名风格，默认 `gozero`；`--style=goctl` 之类按 goctl 文档来 |
| `--remote <repo>` | 用远端模板仓库，和 `--home` 互斥、优先级更高 |

API 服务的 `main` 自动启用 request ID 中间件；`goctl api go --test` 生成的集成测试也会验证统一 404 响应与 request ID，
且不要求配置数据库连接（xdao 是懒连接）。

注意：`goctl` 对**已存在文件**是 `exists, ignored generation`，改了 `.api` / `.proto` 想重生成骨架时，
先删目标文件或换成临时目录，别指望它覆盖。

### 不提供代码生成

`brick` 只做骨架和依赖版本管理，`gen` 命令已经移除：repo / dao 手写，api / rpc 交给 goctl。
理由很实际——生成物一旦被业务改过就再也合不回去，而 gorm 的链式 API 已经够短：

```go
// internal/repo/user_repo.go
type UserRepo struct{ ctx context.Context }

func NewUserRepo(ctx context.Context) *UserRepo { return &UserRepo{ctx: ctx} }

func (r *UserRepo) FindById(id int64) (*model.User, error) {
    var u model.User
    if err := xdao.DB(r.ctx).First(&u, id).Error; err != nil {
        return nil, xdao.TranslateGormErr(err)   // ErrRecordNotFound → xerr.ErrRecordNotFound
    }
    return &u, nil
}

func (r *UserRepo) List(status *int8, page, size int) ([]*model.User, int64, error) {
    q := xdao.DB(r.ctx).Model(&model.User{})
    if status != nil {
        q = q.Where("status = ?", *status)
    }
    var total int64
    if err := q.Count(&total).Error; err != nil {
        return nil, 0, xdao.TranslateGormErr(err)
    }
    var list []*model.User
    err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error
    return list, total, xdao.TranslateGormErr(err)
}
```

事务不用改 repo：`xdao.RunTx(ctx, func(ctx context.Context) error { ... })` 会把 tx 绑进 ctx，
回调里重新 `repo.NewUserRepo(ctx)` 拿到的就是同一个事务（外层已有事务时直接复用，不嵌套）。
多库同理：`xdao.Register("order", db)` + `xdao.WithDB(ctx, "order")`，repo 一行不动。

`pkg/xgen` 与 `xdao.ChainDao` 仍然保留、照常编译（老项目还在用），只是 CLI 不再调用它们。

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
`pkg/*` 与 `cmd/brick` 现在**统一一个版本号**（如 `v0.3.4`），不再各自升版本：

| 用途 | tag |
| --- | --- |
| `go get .../pkg/xdao@v0.3.4` | `pkg/xdao/v0.3.4` |
| `go install .../cmd/brick@v0.3.4` | `cmd/brick/v0.3.4` |

一条命令打齐本机所有 tag、可选重置旧 tag、可选推远端：

```bash
git push origin master                       # tag 必须指向已推送的提交
./script/release.sh v0.2.5                   # 只打本机 tag（dry-run 可加 --dry-run）
./script/release.sh v0.2.5 --reset --push     # 删旧 tag（本机+远端）并推送新 tag
```

脚本做的事：

1. 工作区干净检查；
2. **自动版本归一化**：把 `pkg/*/go.mod` 的内部依赖、`cmd/brick/deps.go` 的 `pkgVersion`、
   README 示例版本一起改成目标版本，然后自动提交 `chore(release): 统一版本 vX.Y.Z`——不用再手工改三处；
3. 复查归一化结果（漏改会直接退出）；
4. `--push`：先把上面那个提交推到 `origin/master`（tag 必须指向远端存在的提交）；
5. `--reset`：删掉 `pkg/*/v*` 与 `cmd/brick/v*` 的旧 tag（远端一并删）；
6. 给 `pkg/*`（10 个模块）+ `cmd/brick` 打 annotated tag；
7. `--push`：`git push --force` 逐个推 tag（重置后同一版本号指向新提交，必须 force）。

也就是说日常发版只要一条命令（工作区干净即可）：

```bash
./script/release.sh v0.2.6 --reset --push
```

版本号的事实来源是 `cmd/brick/deps.go` 的 `pkgVersion`，其它地方由脚本改写，不用手维护。

删掉旧 tag 后，老项目里的 `go.mod`/`go.sum` 会因为找不到旧版本而报错，让它跑一次
`brick deps`（见上节）把依赖升到统一版本即可。

### 配置段：DB 就是 `xdao.Config`

服务的 `config.Config` 不再抄一份 DB 字段，直接嵌基础库的结构体：

```go
type Config struct {
    rest.RestConf
    JwtAuth struct{ ... }
    DB      xdao.Config
}
```

```go
xdao.Init(c.DB)   // 只登记配置，不连库；首次 xdao.DB(ctx) / RunTx 才连
```

好处是字段、默认值、yaml 标签只有一份：`Driver` 默认 mysql、连接池 100/20、生命周期 1h、
慢查询 200ms，全在 `pkg/xdao` 的 tag 里。yaml 要注意 **时间字段必须带单位**：

```yaml
DB:
  Driver: mysql
  Dsn: "root:pass@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=True&loc=Local"
  ConnMaxLifetime: 1h      # 写 3600 会报 expect string for field DB.ConnMaxLifetime
  SlowThreshold: 200ms
```

老配置里的 `ConnMaxLifetime: 3600` / `SlowThresholdMs: 200` 要改成 `1h` / `200ms`，
字段名也从 `SlowThresholdMs` 变成 `SlowThreshold`。`LogLevel: debug` 会自动打开逐条 op 日志。

不用 go-zero 的项目直接 `yaml.Unmarshal` 到 `xdao.Config` 也能用，键名是 snake_case
（`dsn` / `max_open_conns` / `conn_max_lifetime`）。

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

事务用 ctx 承载，不用把 `tx` 一路透传，也不需要 `ServiceContext.Transaction`：

```go
err := xdao.RunTx(l.ctx, func(ctx context.Context) error {
    r := repo.NewOrderRepo(ctx)          // 回调里的 ctx 已绑事务，repo 自动跟随
    if err := r.Create(&order); err != nil {
        return err
    }
    _, err := r.UpdatesById(order.Id, map[string]any{"status": 2})
    return err
})
```

三条规则：

- **repo 必须在事务回调里构造**：`NewXxxRepo(ctx)` 在构造时 `dao.From(ctx)` 就定下连接，事务外先建好再传进去不会生效。
- **嵌套调用直接复用外层**：`RunTx` 发现 ctx 里已有事务就只执行回调，不新开 savepoint；service 方法之间互调不用再传 tx。
- **底层原语是 `xdao.Tx(ctx, db, fn)`**：它只开事务不改 ctx，只有自己控制连接时才直接用；日常业务一律 `RunTx`。
- 回调返回 error 或 panic 都回滚；提交成功才返回 nil。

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
- 普通 `errors.New` / `fmt.Errorf` / gorm 原始错误一律 `50000`，文案不外露；要对外可见必须用
  `xerr.New(code, msg)`。存量错误不想改调用点，就在启动时 `xerr.Register(...)` 登记映射
  （见 [pkg/xerr README](pkg/xerr/README.md)）。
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
- `internal/svc` 只放配置；DB 由 `xdao.Init` 注册成懒连接，事务统一 `xdao.RunTx(ctx, fn)`，repo 在回调里构造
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
mkdir -p apps/order/api && cd apps/order/api
go mod init orderapi
goctl api go --api ../../../apis/order/v1/order.api --dir . --home ../../../template --test
cd ~/Projects/myapp && go work use ./apps/order/api && brick deps apps/order/api
```

产出直接可用：`config` 带 `DB` 段、`svc` 只放配置与 JWT、handler 一行、`main` 注册统一错误响应；
`xdao` 是懒连接，纯转发 rpc 的服务不配 `DB.Dsn` 也能启动。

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

不需要跑任何生成器，写两个文件就够：

```go
// apps/order/api/internal/repo/order_repo.go
type OrderRepo struct{ ctx context.Context }

func NewOrderRepo(ctx context.Context) *OrderRepo { return &OrderRepo{ctx: ctx} }

func (r *OrderRepo) FindByNo(no string) (*model.Order, error) {
    var o model.Order
    if err := xdao.DB(r.ctx).Where("no = ?", no).First(&o).Error; err != nil {
        return nil, xdao.TranslateGormErr(err)
    }
    return &o, nil
}

func (r *OrderRepo) Page(status int8, page, size int) ([]*model.Order, int64, error) {
    q := xdao.DB(r.ctx).Model(&model.Order{}).Where("status = ?", status)
    var total int64
    if err := q.Count(&total).Error; err != nil {
        return nil, 0, xdao.TranslateGormErr(err)
    }
    var list []*model.Order
    err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error
    return list, total, xdao.TranslateGormErr(err)
}
```

参考实现就是模板产出的 `internal/repo/*.go`：读、分页、批量、写、软删、事务的写法都在 `template/api` 里。

分层约定：logic 里不出现 `*gorm.DB`；repo 只返回 `xerr` 错误；条件拼在 repo 里，
不要为了"复用"把 `Where` 参数从 logic 透传下来。

## 模板清单（`template/api`）

| 文件 | 作用 |
| --- | --- |
| `handler.tpl` | 一行 `xhttp.Bind*`（无 returns 的接口走 `BindNoResp` / `BindEmptyNoResp`），无重复骨架 |
| `handler_test.tpl` | httptest 断言 `code`，有请求体才生成"非法 body"用例 |
| `logic.tpl` / `logic_test.tpl` | logic 骨架；测试默认 `t.Skip`，补完 mock 再放开 |
| `routes.tpl` / `middleware.tpl` | 路由与中间件 |
| `config.tpl` / `etc.tpl` | 配置结构（含 `DB` 映射 `xdao.Config`）、yaml 样例 |
| `context.tpl` | `ServiceContext`：只放配置与 JWT；DB 配置用 `xdao.Init` 登记成懒连接，不建连接、不放 DAO |
| `main.tpl` | 注册统一错误处理 + `rest.WithNotFoundHandler` |
| `svc_test.tpl` / `integration_test.tpl` | 不连库的 svc 测试、真起服务真端口的集成测试（验证统一 404 与 requestId，不要求数据库） |
| `sse_handler.tpl` / `sse_logic.tpl` | SSE 路由 |
| `types.tpl` / `route-addition.tpl` / `template.tpl` | 类型、增量路由、api 定义样例 |

## 基础库

十个包，各自一个 module、各自打 tag，用哪个 `go get` 哪个。

| 包 | 一句话 | 文档 |
| --- | --- | --- |
| `xctx` | 请求级 ctx 键（requestId / userId / role） | [README](pkg/xctx/README.md) |
| `xerr` | 错误模型与业务码 | [README](pkg/xerr/README.md) |
| `xresp` | 统一响应体、分页、错误处理回调 | [README](pkg/xresp/README.md) |
| `xhttp` | 中间件 + handler 胶水（`Bind*` / `Handle*`） | [README](pkg/xhttp/README.md) |
| `xvalidator` | 参数校验 + 中文文案 | [README](pkg/xvalidator/README.md) |
| `xjwt` | HS256 签发/校验 | [README](pkg/xjwt/README.md) |
| `xid` | 雪花 ID（零依赖） | [README](pkg/xid/README.md) |
| `xdao` | GORM 接入层、事务、多库、全表写守卫 | [README](pkg/xdao/README.md) |
| `xgen` | 表 → query/dao/repo 的生成引擎（`brick gen` 已移除，仅保留能力） | [README](pkg/xgen/README.md) |
| `xrpc` | gRPC 拦截器：`xerr` ↔ status、requestId 透传 | [README](pkg/xrpc/README.md) |

下面的片段都是"能直接贴进服务里"的最小用法，完整签名和边界条件看各包 README。

### xctx：ctx 上的请求级元数据

中间件负责写、业务只读，服务不用自己造 context key：

```go
id := xctx.RequestId(ctx) // 由 xhttp.RequestId / xrpc 拦截器写入，没有就返回 ""
uid := xctx.UserID(ctx)   // 0 = 未登录（自增与雪花都从 1 开始）
role := xctx.Role(ctx)    // 没挂 JWT 中间件的路由返回 ""
```

自己塞（单测、消息消费、定时任务）用 `xctx.WithRequestId` / `WithUserID` / `WithRole`。

### xerr：错误模型

一个 `*xerr.Error` 同时带业务码、HTTP 状态码和可以直接展示的文案：

```go
return xerr.ErrRecordNotFound                                 // 预置：30001 / 200
return xerr.New(xerr.CodeForbidden, "不是你的订单")             // 自定义码
return xerr.Newf(xerr.CodeConflict, "订单 %s 已支付", no)       // 带格式化
return xerr.WithStatus(xerr.CodeBadGateway, 502, "上游不可用")  // 指定 HTTP 状态
return xerr.WithCause(xerr.ErrInternal, err)                  // 保留原始 error 给日志
```

第三方错误先登记，之后整个项目自动归一：

```go
xerr.Register(redis.Nil, xerr.ErrRecordNotFound)                // 哨兵 error
xerr.RegisterType[*json.UnmarshalTypeError](xerr.ErrParamInvalid) // 类型化 error
```

不登记也不会漏：`xresp.Fail` 兜底成 `ErrInternal`（500），但客户端拿不到有意义的 code。

### xresp：统一响应体

响应体固定 `{code,msg,data,requestId}`，业务里只写这几行：

```go
xresp.Ok(w, r, data)       // 成功
xresp.OkEmpty(w, r)        // 无返回体（删除、登出）
xresp.Fail(w, r, err)      // 失败：状态码和业务码都从 *xerr.Error 取
xresp.Ok(w, r, xresp.NewPage(page, size, total, list)) // 分页，list 为 nil 也序列化成 []
```

框架内部错误（404/405、限流、超时、参数解析失败）在 `main` 里挂一次就同构了：

```go
httpx.SetErrorHandlerCtx(xresp.ErrorHandlerCtx)
```

### xhttp：handler 胶水

模板生成的 handler 只有一行，因为"绑定 → new logic → 调用 → 写响应"都在这里：

```go
func CreateOrderHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return xhttp.BindJSON(svcCtx,
        logic.NewCreateOrderLogic,
        (*logic.CreateOrderLogic).CreateOrder)
}
```

四个变体按 `.api` 里有没有 request / returns 选：

| 函数 | request | returns |
| --- | --- | --- |
| `BindJSON` | 有 | 有 |
| `BindNoResp` | 有 | 无（goctl 没写 `returns`） |
| `BindGet` | 无 | 有 |
| `BindEmptyNoResp` | 无 | 无 |

不走 logic 的单文件 handler 用 `xhttp.HandleJSON(w, r, fn)` / `Handle` / `HandleGet` / `HandleEmpty`。

中间件与跨域：

```go
server := rest.MustNewServer(c.RestConf,
    xhttp.CorsOption([]string{"https://app.example.com"}, true, []string{xresp.HeaderRequestId}))
server.Use(
    xhttp.RequestId(),                                                     // 透传或生成 X-Request-Id
    xhttp.AccessLog(xhttp.SkipPaths("/healthz"), xhttp.WithSlowThreshold(500*time.Millisecond)),
)

svcCtx.JWTAuth = xhttp.JWTAuth(manager, xhttp.ClaimsToCtx) // 给需要登录的路由组挂上
```

### xvalidator：参数校验

go-zero 的 `httpx.Parse` 只做类型绑定，业务校验放 logic 第一行：

```go
func (l *CreateOrderLogic) CreateOrder(req *types.CreateOrderReq) (*types.OrderResp, error) {
    if err := xvalidator.Struct(req); err != nil {
        return nil, err // 已经是可直接展示的 *xerr.Error（10001 / 400）
    }
    ...
}
```

单值校验与自定义 tag：

```go
if err := xvalidator.Var(req.Size, "gte=1,lte=100"); err != nil {
    return nil, err
}
xvalidator.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
    return len(fl.Field().String()) == 11
})
```

### xjwt：签发与校验 token

```go
m := xjwt.NewManager(xjwt.Config{
    Secret: c.JwtAuth.AccessSecret,
    Expire: int64(time.Duration(c.JwtAuth.AccessExpire) * time.Second), // 单位是纳秒
    Issuer: "user-api",
})

token, err := m.Generate(uid, "admin") // 登录接口签发
claims, err := m.ParseRequest(r)       // 手动校验；挂了中间件就直接 xctx.UserID(ctx)
expiresIn := m.Expire()                // 登录响应里的有效期
```

**`Expire` 是 `time.Duration`（纳秒）**，直接写 `86400` 拿到的是 86µs 就过期的 token，必须像上面那样 `* time.Second`。
`Secret` 为空时 `Generate` 直接报错——空密钥签出来的 token 谁都能伪造，不允许静默成功。

### xid：雪花 ID

```go
id := xid.NextInt64()  // 零初始化：节点号按 XID_NODE / WORKER_ID 环境变量取，没有就主机名哈希
xid.SetNode(3)         // 想钉死节点号（多实例部署必须各不相同，否则同毫秒撞号）
g, err := xid.New(3)   // 或者自己建生成器
ids := g.NextN(100)    // 批量预分配
```

返回给前端时别直接给数字（64 位超过 2^53，Flutter Web 会丢位）：

```go
type OrderResp struct {
    Id xid.ID `json:"id"` // 序列化成 "1876543210987654321"
}
```

数据库字段仍是 `int64`，只有 DTO 用 `xid.ID`；反过来要把自增 ID 也转字符串用 `xid.Format(id)`。

### xdao：GORM 接入层

配置段直接嵌 `xdao.Config`，`Init` 只登记、不建连接：

```go
func NewServiceContext(c config.Config) *svc.ServiceContext {
    xdao.Init(c.DB) // 不配 Dsn 也能启动，第一次真正用库时才连
    return &svc.ServiceContext{Config: c}
}
```

repo 就是普通 Go 代码，连接和事务都从 ctx 走：

```go
type OrderRepo struct{ ctx context.Context }

func NewOrderRepo(ctx context.Context) *OrderRepo { return &OrderRepo{ctx: ctx} }

func (r *OrderRepo) FindById(id int64) (*model.Order, error) {
    var m model.Order
    if err := xdao.DB(r.ctx).First(&m, id).Error; err != nil {
        return nil, xdao.TranslateGormErr(err) // 记录不存在 / 唯一键冲突 / 其它
    }
    return &m, nil
}
```

事务用 `RunTx`，回调里构造的 repo 自动落在同一事务（嵌套调用复用外层，不开 savepoint）：

```go
err := xdao.RunTx(ctx, func(ctx context.Context) error {
    if err := repo.NewOrderRepo(ctx).Create(&order); err != nil {
        return err
    }
    return repo.NewStockRepo(ctx).Decr(order.SkuId, 1)
})
```

模型基座两个，都满足 `xdao.Base`：

```go
type Order struct {
    xdao.SnowflakeModel // 或 xdao.Model（自增）；Id / CreatedAt / UpdatedAt / DeletedAt
    No string `gorm:"size:64;uniqueIndex" json:"no"`
}
```

多库：`xdao.Register("report", db)` 登记命名池，请求里 `ctx = xdao.WithDB(ctx, "report")`，
之后 `xdao.DB(ctx)` 自动选库，`RunTx` 也在该库开事务（跨库写不在一个事务里）。

`ChainDao`（需要 `gorm.io/gen` 的 DO）、`PageQuery`、全表写守卫、SQL/op 日志见 [pkg/xdao/README.md](pkg/xdao/README.md)。

### xgen：表 → dao/repo（历史能力）

`brick gen` 已移除，新项目按上面的姿势手写 repo。仍想用生成器时，在服务模块根目录放一个临时文件：

```go
//go:build ignore

package main

import (
    "github.com/291700351/brick-go/pkg/xgen"
    "user-api/internal/model"
)

func main() { xgen.MustRun([]any{&model.Order{}, &model.User{}}) }
```

`go run gen.go` 会在**当前模块**下生成 `internal/query`、`internal/dao`、`internal/repo`——
所以必须 `cd` 到该服务的模块根再跑，在仓库根跑会把文件生成到错误位置。

### xrpc：gRPC 的错误与链路

服务端一行拦截器搞定"业务错误 → status、panic → Internal、requestId 注入 ctx"：

```go
s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
    pb.RegisterUserServer(grpcServer, server.NewUserServer(ctx))
})
s.AddUnaryInterceptors(xrpc.UnaryServerInterceptor()) // 必须在 Start 之前
```

客户端必须带配套拦截器，否则拿到的是原始 status，`errors.Is(err, xerr.ErrRecordNotFound)` 不成立：

```go
cli := zrpc.MustNewClient(c.UserRpc,
    zrpc.WithUnaryClientInterceptor(xrpc.UnaryClientInterceptor()))
```

业务码通过 status message 的 `[30001] ` 前缀往返，api 层看到的 code 与 rpc 内部一致；
手工转换用 `xrpc.ToStatus(err)` / `xrpc.FromStatus(err)`，取链路 id 用 `xrpc.RequestId(ctx)`。

### 被外部服务引用

每个 `pkg/*` 都是独立 module，`go.mod` 里的 `replace ../xctx` 这类写法**只在仓库内（`go.work`）生效**。
别的项目 `go get` 它时 replace 会被忽略，依赖按 `require` 的版本从远端拉——所以被依赖的包必须真的打过 tag，
否则报 `unknown revision`。

tag 形式是 `<模块目录>/v<版本>`（Go 规范），版本全仓统一，例如 `pkg/xerr/v0.2.5`：

```bash
make release v=v0.2.5                     # = script/release.sh v0.2.5
make release v=v0.2.5 ARGS="--reset --push"  # 删旧 tag + 推远端
```

别的服务里引用（版本号都写成同一个）：

```go
require (
	github.com/291700351/brick-go/pkg/xdao  v0.3.11
	github.com/291700351/brick-go/pkg/xhttp v0.3.11
)
```

```bash
go get github.com/291700351/brick-go/pkg/xdao@v0.3.11
```

发布顺序：**先 `script/release.sh vX.Y.Z --push` 把 tag 推上去，再建服务/升级依赖**。
`brick deps` 写进服务 `go.mod` 的版本来自 `pkgVersion`（`cmd/brick/deps.go`），
tag 还没上线就会拉不到。

两个约束：

- **改完代码要新版本才对外可见**：同一个版本号上的改动，外部项目拉到的是旧内容。
- **版本统一升级**：`pkg/*` 内部互相 require 的版本必须一起改成新版本（`release.sh` 会先校验，
不一致直接退出），避免外部项目拿到不匹配的组合。

## 约定

- **主键统一 `Id`**：模型字段与 repo 方法（`FindById` / `UpdatesById` / `DeleteById` / `ExistsById`）全部 `Id`，不出现 `ID` 混写。
- **错误只走 `xerr`**：`return xerr.ErrRecordNotFound` 或 `xerr.Newf(code, ...)`；`fmt.Errorf` 直出会落到 500。
- **repo 不给 logic 之外的人用**：logic 里不要出现 `dao.Session`。
- **生成物只来自 goctl**：`handler/routes.go`、`types.go`、`pb/` 由 goctl 生成，改 `.api`/`.proto` 后重新生成；repo 是手写代码，随便改。
- **`go.work` 与 `go.work.sum` 必须提交**：本仓库靠它们串多模块与 `replace`，被忽略后 clone 直接构建不了。

## 常见坑

| 现象 | 原因与解法 |
| --- | --- |
| `goctl` 报 `go.mod already exists` | 新模块没有先 `go work use`，goctl 里 `go env GOMOD` 得到 `/dev/null` 误判成非模块。先 `go mod init` + `go work use` 再跑 goctl |
| `module api appears multiple times` | 一个 `go.work` 不能有两个同名 module，新服务 module 名默认 `<父目录>api` |
| 工作区构建报 `-mod=mod` 冲突 | workspace 模式不能带 `-mod=mod`，用 `GOFLAGS= make build` |
| 重新生成后 handler 没变 | goctl 对已存在文件是 `exists, ignored generation`，删掉目标文件再生成，或先 scaffold 到临时目录再拷 |
| 示例服务起不来 | `etc/user-api.yaml` 的 `DB.Dsn` 还是 `CHANGE_ME`，改成真实 MySQL |
| 改了 model 但查询报列不存在 | 手写 repo 的字段名/表名没跟着改；`TableName()` 一改，SQL 里的表名也要同步 |
| `make lint` 刷一屏 `unsupported version: 5` / `Staticcheck was built with go1.22.6` | PATH 里的 staticcheck 是老 Go 编的，读不了新工具链的导出数据。`make lint` 已经固定版本装到 `bin/staticcheck`，别手动把老二进制放进 PATH |
| `no matching versions for query "latest"` / sumdb 404 | 代理没索引新 tag，或 `sum.golang.org` 还没收录。跑 `brick deps`（会补阿里云镜像 + 只跳过自家模块的 sumdb），或手动 `GOPROXY=https://mirrors.aliyun.com/goproxy,direct GONOSUMDB='github.com/291700351/*' go mod tidy` |
| `pkg/xctx@v0.1.1 ... declares its path as github.com/icelee/...` | 用了改名前的旧 tag：`brick deps` 会先摘掉旧 require 再按新版本装；手工修就是 `go mod edit -droprequire` 后重新 `go get` |

## 依赖安全

`make vuln` 用 Go 官方漏洞库逐模块扫（`-scan=module`，含没被调用的依赖），有洞直接 exit 1。
它和 IDE 里 Mend / Qodana 的名单不完全一致：后者按"依赖存在即报"，前者看可达性，
所以两边对不上时按下面三条判：

- `govulncheck` 报的 → 必须修（升级或改代码）。
- Mend 报、`govulncheck` 不报 → 先看漏洞在哪个函数、我们有没有调用；确认不可达就在
  扫描平台标 `Not exploitable` 并写明理由，别直接 ignore。
- 两边都没有、但 `go list -m -u` 显示落后 → 按需升，不算安全问题。

当前一处已知项：`CVE-2026-142187`（gorm ≤ 1.31.2 的 `Migrator.CreateView` SQL 注入，
无修复版本），本仓库不调用该 API，详见 `pkg/xdao/README.md` 的说明。

## 测试

```bash
make test                 # 全仓
make lint                 # staticcheck；首次自动装 bin/staticcheck（固定 v0.8.2）
make vuln                 # govulncheck；首次自动装 bin/govulncheck，有漏洞会列出模块与修复版本
cd pkg/xresp && go test -cover ./...   # 单包 + 覆盖率
cd pkg/xdao && go test -race ./...     # 并发相关改动（连接池、路由、回调）
```

`staticcheck` 的两条检查在 `staticcheck.conf` 里刻意关掉，别当成漏配：`SA5008`
（go-zero 的 `json:",default=100"` 不是标准 json 选项）、`ST1003`（全项目统一 `Id`）。
业务项目（`brick new` 生成的骨架）还会关掉 `ST1000`：`internal/*` 是包内实现，不需要包注释。

`pkg` 的测试都在包内（`*_test.go`），不依赖 MySQL：`xdao` 用纯 Go 的 sqlite 内存库验证连接、事务、多库路由与配置解析。
`xdao.ChainDao` 需要 `gorm/gen` 生成的 DO 类型，pkg 内造不出来，行为验证放在业务服务自己的集成测试里
（模板生成的 `*_test.go` 已带 DSN 占位时自动跳过的骨架）。

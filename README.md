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
| `pkg/` | 基础库，每包独立 `go.mod`：`xctx` `xerr` `xresp` `xhttp` `xdao` `xid` `xjwt` `xvalidator` |
| `template/` | goctl 模板。`template/api` 是 api 服务全套，另有 `model/mongo/rpc/gateway/kube` |
| `tools/gen/` | 仓库级代码生成器（唯一入口，服务里不放 `cmd/gen`） |
| `files/apis/` | `.api` 定义 |
| `script/` | `new-project.sh`（派生成新项目）、`new-api.sh`（新建服务）、`release.sh`（给 `pkg` 打 tag） |
| `go.work` | 工作区：把 apps 与 pkg 串起来，本地改动互相可见，**必须提交** |

## 快速开始

```bash
git clone https://github.com/291700351/brick-go.git && cd brick-go

make all       # 逐个模块 build + vet
make test      # 逐个模块 go test
make gen       # 扫 apps/*/*/internal/model，生成 query / dao / repo / svc
make example   # 起示例服务（先改 apps/user/api/etc/user-api.yaml 的 DB.Dsn）
```

Go 版本以 `go.work` 为准（当前 `1.27.3`），首次构建会自动拉 toolchain；`GOPROXY=https://goproxy.cn,direct` 可加速。

命令都写在 `Makefile` 里，`make help` 有清单。模块清单是 `find . -name go.mod` 自动发现的，**新服务不用改 Makefile**。

## 派生一个新项目（当脚手架用）

这个仓库两种用法：**就地改**（clone 下来直接在上面写业务），或者**当模板派生成新项目**。
派生用一条命令，`pkg/`、`template/`、`tools/gen`、`Makefile`、`script/` 全部带过去，只把 module 前缀换掉：

```bash
./script/new-project.sh ~/Projects/myapp github.com/you/myapp
```

| 参数 | 说明 |
| --- | --- |
| `<target-dir>` | 目标目录，必须不存在或为空（不覆盖已有项目） |
| `<new-module-prefix>` | 你新仓库的 module 前缀，例如 `github.com/you/myapp`；`pkg/xerr` 会变成 `github.com/you/myapp/pkg/xerr` |
| `--drop-example` | 删掉 `apps/` 示例服务并从 `go.work` 摘掉；想一开始就干净选它 |
| `--git` | 顺手 `git init` + 首次提交 |

脚本做的事：整仓复制（排除 `.git`、`bin`、`_gentmp`） → 把 49 处 `github.com/icelee/brick_server` 换成你的前缀
（`go.mod` 的 module/require、各包 import、`template/*.tpl` 里的 `projectPkg`、`tools/gen` 的 import、文档示例）→ 可选删示例 → 可选 `git init`。
`replace ../xctx` 这类相对路径不用动，`go.work` 也不用动。

派生后先跑一遍，确认链路是通的：

```bash
cd ~/Projects/myapp
make all          # 全模块 build + vet
make test         # 全模块 go test
make gen          # 有 apps 示例时会生成；没有服务会提示跳过，不算失败
```

然后建业务服务（顺序别错：scaffold 之后**必须先写 model**，否则 `dao`/`query` 不会生成、`svc` 编译不过）：

```bash
./script/new-api.sh files/apis/order.api apps/order/api     # 1. scaffold
vi apps/order/api/internal/model/order.go                   # 2. 写模型
make gen                                                    # 3. 生成 query/dao/repo/svc
make all                                                    # 4. 编译
```

### 发布到 GitHub

```bash
git remote add origin git@github.com:you/myapp.git
git push -u origin master
git push origin --tags          # pkg 的 tag 要跟着走，否则外部 go get 找不到版本
```

仓库内开发靠 `go.work` + `replace`，**不打 tag也能编**；但别的项目 `go get 你的仓库/pkg/xdao` 就要求有
`pkg/xdao/v0.1.0` 这种 tag。派生时 module 路径变了，旧 tag 不能复用，要在新仓库重打：

```bash
for n in xctx xdao xerr xhttp xid xjwt xresp xvalidator; do ./script/release.sh pkg/$n v0.1.0; done
git push origin --tags
```

想让别人一键复制整个脚手架：GitHub 仓库 Settings → 勾 **Template repository**，
之后新建仓库时选 "Use this template"，比手工 clone + 删 `.git` 干净。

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
err := svcCtx.Transaction(ctx, func(ctx context.Context) error {
    // 回调里的 ctx 已绑定事务：DAO(ctx)、XxxRepo(ctx) 自动落到同一个事务
    _, err := svcCtx.UserRepo(ctx).UpdatesById(id, map[string]any{"status": 2})
    return err
})
```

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

## 新建一个服务

```bash
# 1) 写 api 定义
vim files/apis/order.api

# 2) 生成（脚本会先 go work use 再 goctl，顺序不能反）
./script/new-api.sh files/apis/order.api apps/order/api --test
```

产出直接可用：`config` 带 `DB` 段、`svc` 带 `DB/DAO/Transaction`、handler 一行、`main` 注册统一错误处理、四类测试（handler / logic / svc / 集成）。

手动执行等价于：

```bash
cd apps/order/api
goctl api go -api ../../../files/apis/order.api -dir . --home ../../../template --style go_zero --test
```

`--home` 必须指向仓库 `template/`，否则用的是 goctl 自带模板（没有 DB / dao / 事务 / 统一响应）。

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

生成三处，都不用手写：

| 产物 | 用法 |
| --- | --- |
| `internal/query/orders.gen.go` | gorm/gen 的 DO 与类型安全字段 |
| `internal/dao/session_gen.go` | `s.Orders()`、`s.OrdersFindById(id)` 等透传 |
| `internal/repo/repo_gen.go` | `svcCtx.OrderRepo(ctx).FindById(id)`（缓存→DB→远程，ctx 在构造时已绑定） |
| `internal/svc/repo_gen.go` | `ServiceContext.OrderRepo(ctx)` 访问器 |

生成物文件名都带 `_gen`（`*_gen.go` 会被下次生成覆盖）。业务扩展写在 `internal/repo/*_repo_ext.go`、`internal/dao/*_dao.go`。

## 模板清单（`template/api`）

| 文件 | 作用 |
| --- | --- |
| `handler.tpl` | 一行 `xhttp.Bind*`，无重复骨架 |
| `handler_test.tpl` | httptest 断言 `code`，有请求体才生成"非法 body"用例 |
| `logic.tpl` / `logic_test.tpl` | logic 骨架；测试默认 `t.Skip`，补完 mock 再放开 |
| `routes.tpl` / `middleware.tpl` | 路由与中间件 |
| `config.tpl` / `etc.tpl` | 配置结构（含 `DB` 映射 `xdao.Config`）、yaml 样例 |
| `context.tpl` | `ServiceContext`：DB 初始化、`DAO(ctx)`、`Transaction(ctx,fn)`、repo 访问器 |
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

子目录模块的 tag 必须是 `<模块目录>/v<版本>`（Go 规范），例如 `pkg/xerr/v0.1.0`：

```bash
make release m=pkg/xresp v=v0.1.0     # = script/release.sh，要求工作区干净
git push origin pkg/xresp/v0.1.0      # 或 git push origin --tags
```

别的服务里引用：

```go
require (
	github.com/icelee/brick_server/pkg/xdao  v0.1.0
	github.com/icelee/brick_server/pkg/xhttp v0.1.0
)
```

```bash
go get github.com/icelee/brick_server/pkg/xdao@v0.1.0
```

当前全套统一 `v0.1.0`，已打的 tag：`pkg/xctx`、`pkg/xerr`、`pkg/xresp`、`pkg/xjwt`、`pkg/xvalidator`、`pkg/xhttp`、`pkg/xdao`、`pkg/xid`。

两个约束：

- **改完代码要新 tag 才对外可见**：同一个 `v0.1.0` 上的改动，外部项目拉到的是旧内容。
- **`pkg` 之间互相 require 的版本要一起发**：改了 `xerr` 的 API，`xdao`/`xhttp`/`xresp`/`xvalidator`/`xjwt` 都得提版本重新 require，否则外部项目会拿到不匹配的组合。

## 约定

- **主键统一 `Id`**：模型字段、生成物方法（`FindById` / `UpdatesById` / `DeleteById` / `ExistsById`）全部 `Id`，不出现 `ID` 混写。
- **错误只走 `xerr`**：`return xerr.ErrRecordNotFound` 或 `xerr.Newf(code, ...)`；`fmt.Errorf` 直出会落到 500。
- **repo 不给 logic 之外的人用**：logic 里不要出现 `dao.Session`。
- **生成物不手改**：`*_gen.go`、`internal/query`、`handler/routes.go` 由生成器维护；要改行为改模板或写扩展文件。
- **`go.work` 与 `go.work.sum` 必须提交**：本仓库靠它们串多模块与 `replace`，被忽略后 clone 直接构建不了。

## 常见坑

| 现象 | 原因与解法 |
| --- | --- |
| `goctl` 报 `go.mod already exists` | 新模块没有先 `go work use`，goctl 里 `go env GOMOD` 得到 `/dev/null` 误判成非模块。用 `script/new-api.sh` |
| `module api appears multiple times` | 一个 `go.work` 不能有两个同名 module，新服务 module 名默认 `<父目录>api` |
| 工作区构建报 `-mod=mod` 冲突 | workspace 模式不能带 `-mod=mod`，用 `GOFLAGS= make build` |
| 重新生成后 handler 没变 | goctl 对已存在文件是 `exists, ignored generation`，删掉目标文件再生成，或先 scaffold 到临时目录再拷 |
| 示例服务起不来 | `etc/user-api.yaml` 的 `DB.Dsn` 还是 `CHANGE_ME`，改成真实 MySQL |
| 改了 model 但 dao 没更新 | 忘了 `make gen`；生成器只认 `apps/*/*/internal/model` 下的导出 struct |
| `make gen` 说「没有找到带 internal/model 的服务」 | 服务刚 scaffold、还没写 model；`internal/dao` 与 `internal/query` 是生成的，没有模型就不会生成，`svc` 也就编译不过 |

## 测试

```bash
make test                 # 全仓
cd pkg/xresp && go test -cover ./...   # 单包 + 覆盖率
```

`pkg` 的测试都在包内（`*_test.go`），不依赖 MySQL；`xdao.ChainDao` 需要 `gorm/gen` 生成的 DO 与真实库，行为验证放在服务的集成测试里（`apps/user/api/user-api_test.go`，DSN 不可用时自动跳过）。

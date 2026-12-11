# xdao

GORM 接入层：连接池、SQL 日志、两套 BaseModel、`ChainDao`（基于 `gorm.io/gen` 的类型安全仓储）、
全表写守卫、分页、轻量 op 日志、事务入口。

```bash
go get github.com/291700351/brick-go/pkg/xdao@v0.3.11
go get gorm.io/gen@v0.3.29
```

依赖：`gorm.io/gorm`、`gorm.io/gen`、`go-zero/core/logx`（只为日志出口一致）。
数据库驱动按需内置：`gorm.io/driver/mysql`（默认）、`gorm.io/driver/postgres`、
`gorm.io/driver/sqlserver`、`github.com/glebarez/sqlite`（纯 Go，不依赖 CGO）。

> `gorm.io/gen` 在 Go 1.26+ 下要配较新的 `golang.org/x/tools`，版本过低会在生成时报 `invalid array length -delta * delta`。

## 连接

```go
db := xdao.MustNew(xdao.Config{
    Driver:          "mysql",   // mysql（默认，可省）/ postgres / sqlite / sqlserver
    Dsn:             "root:pass@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=True&loc=Local",
    MaxOpenConns:    50,
    MaxIdleConns:    10,
    ConnMaxLifetime: time.Hour,
    ConnMaxIdleTime: 30 * time.Minute,
    LogLevel:        "warn",                 // silent / error / warn / info
    SlowThreshold:   200 * time.Millisecond,
    IgnoreNotFoundError: true,               // 查不到不算慢查询
    TablePrefix:     "",
    DisablePrepareStmt: false,
    OpLog:           false,                  // 逐条 op 日志，默认关
})
```

| 字段 | 默认 | 说明 |
| --- | --- | --- |
| `Driver` | mysql | 数据库类型，空值按 mysql；别名 `mariadb`/`postgresql`/`sqlite3`/`mssql` 自动归一 |
| `Dsn` | 必填 | 按 `Driver` 决定的连接串，空或空白直接报错 |
| `MaxOpenConns` / `MaxIdleConns` | 100 / 20 | `<=0` 用默认，与 yaml 的 `default=100/20` 一致 |
| `ConnMaxLifetime` | 1h | `<=0` 用默认 |
| `ConnMaxIdleTime` | 不设置 | 只在 `>0` 时生效 |
| `LogLevel` | warn | `silent/error/warn/info`，未识别按 warn（不静默丢日志） |
| `SlowThreshold` | 200ms | 超过走 `logx.Slowf` |
| `IgnoreNotFoundError` | false | 打开后 `ErrRecordNotFound` 不进错误日志 |
| `TablePrefix` | 空 | 表名前缀 |
| `DisablePrepareStmt` | false | 关掉 prepared statement 缓存 |
| `OpLog` | false | 逐条 SQL 打一行 `op/表/行数/耗时` |

### 雪花主键

内嵌 `xdao.SnowflakeModel` 的模型，`Create` / `CreateInBatches` 会自动补全：回调在
`gorm:create` 之前跑，`Id` 为 0 才补，调用方自己指定了主键就不覆盖。业务代码不用再手写
`xid.NextInt64()`（手写也不会错，只是重复）。补号实现见 `snowflake.go`，用接口断言识别模型，
普通 `Model`（自增主键）完全不受影响。

## 在 go-zero 项目里当配置段用

`Config` 带好了 go-zero 的 `json` 标签和默认值，直接嵌进服务的 `Config` 就行，不用再抄一份字段：

```go
type Config struct {
    rest.RestConf
    DB xdao.Config
}
```

```go
xdao.Init(c.DB)   // 只登记，不连库；第一次用 DB(ctx) / RunTx 才连
```

yaml 里注意 **`time.Duration` 字段要带单位**，写数字会报 `expect string for field DB.ConnMaxLifetime`：

```yaml
DB:
  Driver: mysql
  Dsn: "root:pass@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=True&loc=Local"
  MaxOpenConns: 100
  MaxIdleConns: 20
  ConnMaxLifetime: 1h      # 不是 3600
  ConnMaxIdleTime: 30m
  LogLevel: info
  SlowThreshold: 200ms     # 不是 200
```

不用 go-zero 的普通项目，直接 `yaml.Unmarshal` 也行（`Config` 带 `yaml` 标签，键名是 snake_case：
`dsn` / `max_open_conns` / `conn_max_lifetime`）。`LogLevel: debug` 会自动打开逐条 op 日志，
不必再单独配 `OpLog`。

## 支持哪些数据库

| Driver | DSN 写法 | 备注 |
| --- | --- | --- |
| `mysql`（默认） | `root:pass@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=True&loc=Local` | 兼容 `mariadb`、TiDB 这类 MySQL 协议库 |
| `postgres` | `host=127.0.0.1 user=postgres password=pass dbname=app port=5432 sslmode=disable` | 别名 `pg` / `postgresql` |
| `sqlite` | `/var/data/app.db`，或 `:memory:` | 纯 Go 实现，无 CGO；连接池自动收敛为 1（内存库多连接会"丢表"） |
| `sqlserver` | `sqlserver://sa:pass@127.0.0.1:1433?database=app` | 别名 `mssql` |

上层能力（连接池、日志、分页、`RunTx`、`ChainDao`、错误翻译）与数据库无关：
`TranslateError: true` 让各家驱动把唯一键/外键冲突翻译成 `gorm.ErrDuplicatedKey` /
`gorm.ErrForeignKeyViolated`，所以 `xerr.ErrConflict` 的映射不用按库分支。

不想把某些驱动编进二进制（体积敏感的服务）：

```bash
go build -tags "nopostgres nosqlserver nosqlite" ./...
```

接其它方言（OceanBase、DuckDB、ClickHouse 等）：

```go
xdao.RegisterDriver("oceanbase", func(cfg xdao.Config) (gorm.Dialector, error) {
    return mysql.Open(cfg.Dsn), nil   // 协议兼容的，复用现成 dialector 即可
})
xdao.New(xdao.Config{Driver: "oceanbase", Dsn: "..."})
```

`xdao.Drivers()` 返回已注册的驱动名，配置写错时报错信息里也会列出来。

内置 `SkipDefaultTransaction: true`（单条写不加事务）、`TranslateError: true`（唯一键冲突变成 `gorm.ErrDuplicatedKey`，不用解析 1062）。

```go
xdao.Ping(db)     // 启动时可选的连通性检查
xdao.Close(db)    // 优雅关闭
```

## 多库路由（主库 + 报表库 / 租户库）

默认池的用法完全不变。额外库用 `Register` 登记名字，用 `WithDB` 把"这次请求用哪个库"放进
ctx，`dao.From(ctx)` 和所有 repo 自动跟随，**生成物一行都不用改**：

```go
main := xdao.MustNew(mainCfg)
report := xdao.MustNew(reportCfg)

xdao.SetDefault(main)
xdao.Register("report", report)      // 名字自取：report / tenant42 / cold ...
xdao.Register("", otherDB)           // 空名字或 "default" 等价于 SetDefault

ctx = xdao.WithDB(ctx, "report")     // 这个 ctx 派生的所有 repo 都打到 report 库
orders, err := repo.NewOrderRepo(ctx).Query().Find()
```

解析顺序：**事务 > ctx 指定的库 > 默认池**。

| API | 说明 |
| --- | --- |
| `Register(name, db)` / `Unregister(name)` | 登记 / 移除命名池，重复登记以最后一次为准 |
| `Named(name)` / `Names()` | 取单个 / 列出已登记的名字，配置写错时排查用 |
| `WithDB(ctx, name)` / `DBName(ctx)` | 把库名绑进 ctx / 读出来；名字会去空格 |
| `DBOf(ctx, name)` | 显式取，返回 `(*gorm.DB, error)`，名字不存在是 error 不是 panic |
| `RunTxOn(ctx, name, fn)` | 在指定库上开事务；`RunTx` 则用 ctx 上指定的库（没指定就是默认库） |

几个边界：

- **事务内不换库**：外层已有事务时一律复用，不嵌套 savepoint；一个事务只属于一个连接池。
- **跨库写不是一个事务**：主库和报表库各自提交，一致性靠补偿/消息，别指望一起回滚。
- **写错库名是配置错误**：`DB(ctx)` 会 panic（和懒连接失败一致），不想 panic 就先用 `DBOf`。
- **只影响走 ctx 的地方**：显式 `DBFrom(ctx, myDB)` 传进来的连接仍然优先。

## 模型

两套基座，都满足 `ChainDao` 的约束 `xdao.Base`（`GetId() int64` + 标记方法 `XdaoBase()`）：

| 基座 | 主键 | 软删 | 适用 |
| --- | --- | --- | --- |
| `Model` | 自增 `Id` | `DeletedAt` | 单库单表、插入后才需要 ID |
| `SnowflakeModel` | 雪花 `Id`（Create 回调自动补号） | `DeletedAt` | 分库分表、写库前就要 ID、给前端当单号 |

```go
type Order struct {
    xdao.SnowflakeModel       // Id / CreatedAt / UpdatedAt / DeletedAt
    No     string `gorm:"size:64;uniqueIndex" json:"no"`
    Status int8   `gorm:"default:1" json:"status"`
}

func (*Order) TableName() string { return "orders" }
```

要点：

- 主键字段名统一 `Id`，json 输出 `"id"`；雪花基座额外 `json:"id,string"`（64 位超过 JS 的 2^53，Flutter Web 不丢位）。
- `XdaoBase()` 是标记方法：自己手写一个 `Id int64` 的结构体不满足约束，编译期就挡住。
- 雪花赋值是 **Create 回调**，所以不要在内嵌结构上写 `BeforeCreate`——GORM 看不见提升方法。

## 手写 repo（默认姿势）

不需要任何代码生成：`xdao.DB(ctx)` 拿连接，`xdao.TranslateGormErr` 归一错误，
`xdao.RunTx` 管事务。一个 repo 就是普通 Go 代码：

```go
type UserRepo struct{ ctx context.Context }

func NewUserRepo(ctx context.Context) *UserRepo { return &UserRepo{ctx: ctx} }

func (r *UserRepo) FindById(id int64) (*model.User, error) {
    var u model.User
    if err := xdao.DB(r.ctx).First(&u, id).Error; err != nil {
        return nil, xdao.TranslateGormErr(err)
    }
    return &u, nil
}

func (r *UserRepo) Page(status int8, page, size int) ([]*model.User, int64, error) {
    q := xdao.DB(r.ctx).Model(&model.User{}).Where("status = ?", status)
    var total int64
    if err := q.Count(&total).Error; err != nil {
        return nil, 0, xdao.TranslateGormErr(err)
    }
    var list []*model.User
    err := q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&list).Error
    return list, total, xdao.TranslateGormErr(err)
}
```

`xdao.DB(ctx)` 的选择顺序是「事务 > `WithDB` 指定的库 > 默认池」，所以 repo 不用关心
自己是在事务、还是在多库里的哪个库。

## 可选：ChainDao（需要 gorm/gen 的 DO）

> 这一节只对还在用 `gorm.io/gen` 的项目有意义。`brick gen` 已移除，新项目请按上一节手写 repo。

每张表的 DO 与查询接口由 `gorm.io/gen` 生成，生成引擎在 `pkg/xgen`。
老项目里拿到的是 `dao.Session`，一次请求一个，绑定该请求的 ctx：

```go
s := dao.From(ctx)                          // 事务里自动落事务，否则走 xdao 默认池
r := s.User()                               // *xdao.ChainDao[model.User, query.IUserDo]

u, err := r.FindById(id)                          // 查不到 → nil, nil
list, err := r.Where(q.User.Status.Eq(1)).Find()  // 条件用 DO 里的类型安全字段
```

业务代码一般连 `dao.Session` 都不碰，直接用 gen 出来的 `repo.NewUserRepo(ctx)`；
事务用 `xdao.RunTx`，回调里构造的 repo 自动跟随。

手工构造（不在服务里时）：

```go
q := query.Use(db)
r := xdao.WrapDao(q.User.WithContext(ctx), q.User.Id)   // pk 可省略，默认按 "id" 列推导
```

为什么必须从 `WithContext` 取 Do：`*user` 上的 `As(alias)` 与 `IUserDo` 要求的 `As(alias) gen.Dao` 签名冲突，
`*user` 不满足自己的接口值；`WithContext` 返回的正好是接口值。

`ChainDao` 是**请求级**对象（Do 内部是一份 `*gorm.DB` 副本，构造只是结构体拷贝），
不要塞进单例或缓存，每方法取一个。事务里用 `query.Use(tx)` 重新取 q 再 `WrapDao`。

### 链式与逃生口

```go
r.Reset()          // 丢掉所有条件，回到构造时
r.DO()             // 底层 Do：聚合、ToSQL、自定义 Scan 从这里走
r.PK()             // 主键 column（field.Int64）
r.ToSQL(func(d D) {...})   // 只打印 SQL，不执行
```

支持 `Where/Not/Or/Having/Select/Omit/Distinct/Order/Group/Limit/Offset/Join/LeftJoin/RightJoin/Preload/Unscoped/Debug/Session/Clauses/Scopes/Attrs/Assign`，
每个都返回新的 `*ChainDao`，不修改原对象。

### 常用方法

| 类别 | 方法 |
| --- | --- |
| 单条 | `First` / `Take` / `Last` / `FindById(id)` / `FirstOrCreate` / `FirstOrInit` |
| 多条 | `Find` / `FindIn(ids...)` / `FindInBatch(batchSize, fn)` / `FindInBatches(&list, batchSize, fn)` |
| 聚合 | `Count` / `Exists` / `ExistsById(id)` / `Pluck(col, dest)` / `Scan(dest)` / `Rows` / `Row` |
| 分页 | `Page(page, size *int)` |
| 写 | `Create(...)` / `CreateInBatches` / `Save(...)` / `Update(col,val)` / `UpdateSimple` / `Updates(map)` / `UpdateColumn(s)` / `UpdatesById(id, map)` / `Delete(...)` / `DeleteById(id)` / `DeleteByIDs(ids...)` |

`First/Take/Last/Find` 内部已把 gorm 错误翻成 `xerr`，**查不到返回 `nil, nil`**，要不要变成 `xerr.ErrRecordNotFound` 由业务决定。

## 分页

```go
page, err := r.Where(...).Page(req.Page, req.Size)   // xresp.Page[*model.Order]

page.Page / Size / Total / Pages / List / HasMore
```

规则（`page == nil` 表示不分页）：

| 入参 | 行为 |
| --- | --- |
| `page == nil` | 查全部：`Size = Total = len(list)`、`Pages = 1`（`total=0` 时为 0） |
| `page != nil` | 从 1 开始，`page <= 0` 兜底 1 |
| `size == nil` 或 `<= 0` | 兜底 20 |
| `size > 100` | 按 100 截断 |
| 超过末页 | 不报错，返回空 list + 真实 total |

`PageQuery{Page, Size *int}` 可直接嵌进 `types.XxxReq`，`Args()` 透传；
`Normalize()` 可单独应用与 `ChainDao.Page` 相同的默认值，`Offset()` 安全计算偏移量（溢出时饱和到 `MaxInt`）：

```go
type ListOrderReq struct {
    xdao.PageQuery
    Status *int8 `json:"status,optional"`
}

q := req.PageQuery.Normalize()
offset := req.PageQuery.Offset()
```

## 全表写守卫

`Update` / `UpdateSimple` / `Updates` / `UpdateColumn` / `UpdateColumns` / 无实体的 `Delete()` 在**没有任何条件**时直接拒绝：

```go
_, err := r.Updates(map[string]any{"status": 2})
// err: xerr.ErrInternal(50000) 包着 xdao.ErrMissingCondition
errors.Is(err, xdao.ErrMissingCondition)  // true
```

- `Where`/`Not`/`Or`/`Having` 各 +1 条件计数，`Scopes` 保守 +1；`Unscoped`/`Limit`/`Order` 不算条件。
- `UpdatesById` / `DeleteById` / `DeleteByIDs` 自带主键条件，不受限制。
- 真要做整表修复，显式 `Scopes(func(gen.Dao) gen.Dao {...})` 或 `DO()` 走原生 API——但别写进业务代码。

## 错误

```go
err = xdao.TranslateGormErr(err)
```

| gorm 错误 | 归一为 |
| --- | --- |
| `ErrRecordNotFound` | `xerr.ErrRecordNotFound`（30001 / 200） |
| `ErrDuplicatedKey` | `xerr.ErrConflict`（30002 / 200） |
| `ErrForeignKeyViolated` | `xerr.ErrConflict` |
| `ErrInvalidData` / `ErrInvalidValue` | `xerr.ErrParamInvalid`（10001 / 400） |
| 其它 | `xerr.ErrInternal`（50000 / 500，原因留在 cause） |
| 已是 `*xerr.Error` | 原样返回，不再包一层 |

## 事务：`RunTx`

业务只用一个入口，回调里构造的 repo 自动落同一事务：

```go
err := xdao.RunTx(ctx, func(ctx context.Context) error {
    if err := repo.NewOrderRepo(ctx).Create(&order); err != nil {
        return err         // 返回 error 就回滚
    }
    return repo.NewStockRepo(ctx).Decr(order.SkuId, 1)
})
```

- 外层已有事务时直接复用，不嵌 savepoint；
- 返回 error 回滚，panic 也回滚（gorm 的 `Transaction` 内置 recover 后重抛）；
- 事务落在哪个库由 ctx 决定：`WithDB(ctx, "report")` 就在 report 库开事务，跨库写不在一个事务里；
- 没有连接池时返回 `xerr.CodeInternal`，不会 panic。

底层原语 `xdao.Tx(ctx, db, fn)` 只做 Begin/Commit/Rollback、不改 ctx，需要显式拿 `*gorm.DB` 时才用：

```go
err := xdao.Tx(ctx, db, func(tx *gorm.DB) error {
    q := query.Use(tx)                     // 事务内重新取 query
    return xdao.WrapDao(q.Stock.WithContext(ctx), q.Stock.Id).
        UpdatesById(pid, map[string]any{"count": gorm.Expr("count - 1")})
})
```

## 日志

两套，都走 `logx`，和 HTTP 访问日志同一个 requestId：

| 日志 | 开关 | 输出 |
| --- | --- | --- |
| SQL 日志 | `LogLevel` / `SlowThreshold` | `[GORM] SELECT ... \| rows=0 \| cost=340µs`，超过阈值走 `Slowf` |
| op 日志 | `Config.OpLog` 或 `xdao.SetOpLog(true)` | `[xdao] op=updates_by_id table=orders rows=1 cost=1.2ms` |

`op` 是操作名（`find_by_id` / `page` / `updates_by_id` / `delete` / `count`…），失败时追加 `err=`。

## 测试

```bash
cd pkg/xdao && go test -cover ./...
```

单测覆盖纯逻辑：空 DSN 校验、`TranslateGormErr` 全分支、日志级别解析、SQL 单行化、默认值兜底。

`ChainDao` 的行为需要 `gorm/gen` 生成的 DO 类型与真实 MySQL，pkg 内造不出这个类型，
所以由业务服务自己的集成测试覆盖（模板生成的测试骨架带 DSN 占位值自动跳过）。

## 已知依赖风险：gorm 的 `Migrator.CreateView`

CVE-2026-142187（CVSS 6.5，2026-12 披露）影响 **gorm ≤ 1.31.2**：`Migrator.CreateView`
在 MySQL / MariaDB 上拼接视图定义时，`logger.ExplainSQL` 直接内联绑定值、不转义反斜杠，
攻击者传入 `\'` 这类值就能提前闭合字符串，改写视图定义（例如把 `password` 列暴露出去）。

- 触发面很窄：只有调用 `db.Migrator().CreateView(name, gorm.ViewOption{...})`
  并且把**外部输入**当作 SubQuery 的绑定值才会中招。
- 本包不调用 `CreateView`（`AutoMigrate` 不走这条路径），所以 brick 自己不受影响；
  `govulncheck` 也扫不出来（它的可达性分析到不了这条路径）。
- 业务里如果确实要运行时建视图：视图名与定义都走白名单，别把请求参数塞进 SubQuery；
  临时绕法是用 `db.Exec("CREATE VIEW ...")` 自己拼，值必须走参数化或严格转义。
- gorm 目前最新仍是 1.31.2，等 1.31.3+ 修完再升级；升级前在 Mend / Qodana 里标
  "不可达，待上游修复" 即可，别当成误报直接忽略。

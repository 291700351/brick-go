# xgorm

GORM 接入层：连接池、SQL 日志、四套 BaseModel、基于 `gorm.io/gen` 的类型安全仓储、全表写守卫、分页、轻量 op 日志。

```bash
go get github.com/icelee/brick_server/pkg/xgorm@v0.3.0
go get gorm.io/gen@v0.3.29
```

依赖：`gorm.io/gorm`、`gorm.io/driver/mysql`、`gorm.io/gen`、`go-zero/core/logx`（只为日志出口一致）。

> `gorm.io/gen` 在 Go 1.26 下必须配 `golang.org/x/tools@latest`，版本过低会在代码生成时报 `invalid array length -delta * delta`。

## 连接

```go
db := xgorm.MustNew(xgorm.Config{
    Dsn:             "root:pass@tcp(127.0.0.1:3306)/app?charset=utf8mb4&parseTime=True&loc=Local",
    MaxOpenConns:    50,
    MaxIdleConns:    10,
    ConnMaxLifetime: time.Hour,
    ConnMaxIdleTime: 30 * time.Minute,
    LogLevel:        "warn",                        // silent / error / warn / info
    SlowThreshold:   200 * time.Millisecond,
    TablePrefix:     "",
    OpLog:           false,                         // 轻量 op 日志开关，默认关
})
```

默认值：池 50/10、寿命 1h、慢查询 200ms。`New` 返回 error（启动期用），`MustNew` 直接 panic（交给 `svc` 初始化）。
`TranslateError: true` 已内置：唯一键冲突变成 `gorm.ErrDuplicatedKey`，不用解析 MySQL 1062。
`IgnoreNotFoundError` 打开后慢日志不再记 `ErrRecordNotFound`（查不到不是慢查询）。

## 模型

四套基座，都满足 Repo 的泛型约束 `xgorm.Base`（`GetID() int64` + 标记方法 `XgormBase()`）：

| 基座 | 主键 | 软删 |
| --- | --- | --- |
| `BaseModel` | 自增 `ID` | `DeletedAt` |
| `BaseModelNoSoftDelete` | 自增 `ID` | — |
| `SnowflakeModel` | 雪花 `ID`（DB 级 Create 回调赋值） | `DeletedAt` |
| `SnowflakeModelNoSoftDelete` | 雪花 `ID` | — |

```go
type Order struct {
    xgorm.BaseModel          // ID / CreatedAt / UpdatedAt / DeletedAt
    No     string `gorm:"size:64;uniqueIndex"`
    Status int8   `gorm:"default:1"`
}

func (Order) TableName() string { return "orders" }
```

雪花 ID 走 DB 级 Create 回调，所以**不要**在嵌入结构上写 `BeforeCreate`（GORM 看不到提升方法）。

## 代码生成

仓库根 `tools/gen`，每个服务只声明模型；产物进 `internal/query`、`internal/dao`、`internal/repo`、`internal/svc`：

```go
g := gen.NewGenerator(gen.Config{
    OutPath:       "./internal/query",
    ModelPkgPath:  "./internal/model",
    Mode:          gen.WithDefaultQuery | gen.WithQueryInterface | gen.WithGeneric, // WithGeneric 必开
    FieldNullable: false,
})
g.ApplyBasic(model.Order{})
g.Execute()
```

`WithGeneric` 是这层的硬前提：没有它生成不出 `IOrderDo`，`Repo[T, D]` 就没法用。
生成物只读，业务改动永远写在自己的 `internal/repo`，避免下次 `gen` 覆盖。

## Repo

```go
type OrderRepo struct{ q *query.Query }

func NewOrderRepo(db *gorm.DB) *OrderRepo { return &OrderRepo{q: query.Use(db)} }

func (r *OrderRepo) repo(ctx context.Context) *xgorm.Repo[model.Order, query.IOrderDo] {
    return xgorm.NewRepo(r.q.Order.WithContext(ctx), r.q.Order.ID)
}
```

签名是 `Repo[T Base, D gen.IGenericsDo[D, *T]]`，`T` 是**值类型**（`model.Order`），第二个参数按 `*T` 约束。
所以方法签名统一是 `*T` / `[]*T`，不用到处 `&v`：

```go
func (r *OrderRepo) FindByNo(ctx context.Context, no string) (*model.Order, error) {
    return r.repo(ctx).Where(r.q.Order.No.Eq(no)).First()   // 查不到 → nil, nil
}

func (r *OrderRepo) List(ctx context.Context, page, size *int) (xresp.Page[*model.Order], error) {
    return r.repo(ctx).Where(r.q.Order.Status.Eq(1)).Page(page, size)
}
```

要点：

- `NewRepo` 必须传 DO（`*user` 本身不满足 `IUserDo`：`As(alias)` 签名冲突），所以 Repo 是**请求级**的，每方法取一个，不要塞进单例。
- `pk` 参数（`q.X.ID`）是给 `FindByID` / `ExistsByID` / `DeleteByID` 用的；`field.Expr` 接口没有 `Eq`，必须存具体的 `field.Int64`。
- 链式方法都返回新的 `*Repo`，`Reset()` 回到构造时的状态。

## 全表写守卫

`Update` / `UpdateSimple` / `Updates` / `UpdateColumn` / `UpdateColumns` / 无实体的 `Delete()` 在**没有任何条件**时直接拒绝，不落到 GORM：

```go
_, err := r.repo(ctx).Updates(map[string]any{"status": 2})
// err: xerr.ErrInternal 包裹 xgorm.ErrMissingCondition
errors.Is(err, xgorm.ErrMissingCondition) // true
```

- `Where` / `Not` / `Or` / `Having` 各 +1 条件计数，`Scopes` 保守 +1；`Unscoped`、`Limit`、`Order` 这些不算条件（它们不构成过滤）。
- `UpdatesByID` / `DeleteByID` / `DeleteByIDs` 自带主键条件，不受限制。
- 确实要整表写（数据修复脚本），显式 `Scopes(func(gen.Dao) gen.Dao { return ... })` 或直接拿 `DO()` 走 gen 原生 API——但那就绕过了这层保护，别写进业务代码。

## 分页

```go
list, err := xgorm.NewRepo(...).Where(...).Page(req.Page, req.Size)  // xresp.Page[*model.Order]
```

`PageQuery{Page, Size *int}` 可直接嵌进 `types.XxxReq`，`Args()` 转给 `Page`：

```go
page, err := r.List(ctx, q.Args())
```

规则：两个指针都为 nil = 查全部（`Size = len(list)`、`Pages = 1`）；`page <= 0` 兜底 1，`size <= 0` 兜底 20，`size > 100` 按 100 截断。

## 错误

```go
err = xgorm.TranslateGormErr(err)  // ErrRecordNotFound / ErrDuplicatedKey / ErrForeignKeyViolated / ErrInvalidData
```

仓储层内部已经把 gen 返回的 gorm 错误翻成 `xerr`；`First`/`Take`/`Last` 查不到返回 `nil, nil`，翻不翻成 `xerr.ErrRecordNotFound` 交给业务层决定（example 里翻了，让 logic 只判一种错误）。

## op 日志

`Config.OpLog` 打开后，每个读写操作输出一行：

```
[xgorm] op=updates table=orders rows=1 cost=1.2ms
[xgorm] op=find_by_id table=orders rows=0 cost=340µs
```

`op` 是操作名（`find_by_id` / `page` / `updates_by_id` / `delete` / `count` …），`rows` 是影响行数，失败时追加 `err=`。
默认关闭，`xgorm.SetOpLog(true)` 可在运行时切换。走 `logx` 包级函数，和 go-zero 同一个出口。

## 事务

```go
err := xgorm.Tx(ctx, db, func(tx *gorm.DB) error {
    q := query.Use(tx)                     // 事务内重新取 query
    if err := q.Order.WithContext(ctx).Create(&o); err != nil { return err }
    return xgorm.NewRepo(q.Stock.WithContext(ctx), q.Stock.ID).
        UpdatesByID(pid, map[string]any{"count": gorm.Expr("count - 1")})
})
```

`Tx` 只做 Begin/Commit/Rollback，Repo 不绑定事务——传 `tx` 进 `query.Use` 即可，避免两套连接语义。

## 日志

慢 SQL 走 `logx.Slowf`，错误走 `logx.Errorf`，和 go-zero 的日志同一个出口、同一个 requestId。


## 生成器: 仓库根 `tools/gen`（全局一份）

服务里不再放 `cmd/gen/main.go`。生成器扫 `apps/*/*/internal/model` 下导出的 struct，
在模块目录里起一个以 `_` 开头的临时 main（go 工具链忽略，不污染 `./...`），
把模型零值交给 `xgen.Run`，一次产出四份代码：

| 产物 | 内容 |
| --- | --- |
| `internal/query` | gorm/gen 的 DO、`IUserDo`、`query.Q` |
| `internal/dao/session_gen.go` | `dao.Session`（一次请求一个）+ 每表 CRUD 透传（`User()/UserFindById/...`） |
| `internal/repo/repo_gen.go` | 每表 `Repo`：缓存 / DB / 远程三源编排，`FindById/UpdatesById/DeleteById` |
| `internal/svc/repo_gen.go` | `ServiceContext.UserRepo(ctx)` 等访问器 |

```bash
make gen                       # 全仓
go run ./tools/gen             # 同上
go run ./tools/gen ./apps/order/api   # 只生成一个服务
```

加一张表：在 `internal/model` 里加 struct → 回仓库根跑 `make gen`。
主键认 `gorm:"primaryKey"`，其次字段名忽略大小写等于 `id`；`autoIncrement:false` 视为雪花主键，
生成的 `Create` 会自动 `xid.NextInt64()` 补号。

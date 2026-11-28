# tools/gen

仓库级的代码生成器。**服务里不放 `cmd/gen`**，加表、改字段都只跑这一处。

```bash
make gen                              # 全仓：扫描 apps/*/*/internal/model
go run ./tools/gen                    # 同上
go run ./tools/gen ./apps/order/api   # 只生成一个服务
go run ./tools/gen -dir ./apps/user/api
```

## 一个服务怎么加表

1. 在 `apps/<svc>/api/internal/model/` 里加 struct（内嵌 `xgorm.SnowflakeModel` 或自己写 `int64` 主键）；
2. 回仓库根跑 `make gen`；
3. 生成的 `internal/dao`、`internal/repo`、`internal/svc` 里就多了这张表的 accessor / Repo / `XxxRepo(ctx)`。

`internal/model` 下**导出的 struct** 就是候选清单，不需要手写 models 列表。

## 为什么要在模块里起临时 main

gorm/gen 的 `ApplyBasic` 必须拿到模型类型的真实值才能生成泛型 `IUserDo`，
反射和 AST 都造不出这个类型，只能让目标模块自己编译一次把值传进来。
生成器因此在模块内写一个 `_gentmp/main.go`（`_` 开头，`go build ./...` 默认忽略），
`go run` 完立刻删除。

## 主键规则

| 情况 | 处理 |
| --- | --- |
| `gorm:"primaryKey"` 只有一个 int64 字段 | 用它 |
| 字段名忽略大小写等于 `id` | 用它（`Id` / `ID` / `id` 都认） |
| 嵌在 `BaseModel` / `SnowflakeModel` 里 | 进嵌入结构找 |
| 复合主键或非 int64 | 跳过并打日志，手写 |

`autoIncrement:false`（雪花）→ 生成的 `Create` 里补 `xid.NextInt64()`。

## 产物

| 文件 | 内容 |
| --- | --- |
| `internal/query/*.gen.go` | gorm/gen 的 DO、`IUserDo`、`query.Q` |
| `internal/dao/session_gen.go` | `Session`（一次请求一个）+ `User()/UserFindById/UserCreate/...` |
| `internal/repo/repo_gen.go` | 每表 `Repo`：缓存 → DB → 远程兜底 |
| `internal/svc/repo_gen.go` | `ServiceContext.UserRepo(ctx)` |

手写的东西只留两类：`internal/dao/*_dao.go`（条件查询，用 `qs.Query()`）、
`internal/repo/*_repo_ext.go`（业务方法）。

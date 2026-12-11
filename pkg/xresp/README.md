# xresp

统一响应体：`{code, msg, data, requestId}`。所有接口（含 404、限流、参数解析失败）都走这里。

```bash
go get github.com/291700351/brick-go/pkg/xresp@v0.3.11
```

## 三个写出函数

```go
xresp.Ok(w, r, data)        // 200 + code 0 + msg "ok"
xresp.OkEmpty(w, r)         // 同上但不带 data（删除、登出）
xresp.Fail(w, r, err)       // 状态码与业务码都由 *xerr.Error 决定
```

`Fail` 的行为：

| 传入 | HTTP | code |
| --- | --- | --- |
| `xerr.ErrParamInvalid` | 400 | 10001 |
| `xerr.ErrUnauthorized` | 401 | 20001 |
| `xerr.ErrRecordNotFound` | 200 | 30001 |
| `errors.New("boom")` | 500 | 50000（底层文案不外露） |
| `nil` | 500 | 50000 |

`write` 内部统一设置 `Content-Type: application/json; charset=utf-8`、`X-Content-Type-Options: nosniff`，
并从 ctx 里取 requestId 填进响应头 `X-Request-Id`（`HeaderRequestId`）与响应体。

## 接框架内部错误

go-zero 的限流、超时、路由未命中、参数解析失败产生的是它自己的 error，需要注册回调才会变成统一结构：

```go
// main.tpl 已内置
httpx.SetErrorHandlerCtx(xresp.ErrorHandlerCtx)

// 404 默认是纯文本，要额外挂
server := rest.MustNewServer(c.RestConf,
    rest.WithNotFoundHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        xresp.Fail(w, r, xerr.WithStatus(xerr.CodeNotFound, http.StatusNotFound, "接口不存在"))
    })),
)
```

两个回调的区别：

```go
xresp.ErrorHandler(err)                 // func(error) (int, any)，拿不到 ctx
xresp.ErrorHandlerCtx(ctx, err)         // func(context.Context, error) (int, any)，能带 requestId
```

go-zero v1.6 起推荐 `SetErrorHandlerCtx`，因为回调只给 `context.Context`（不是 `*http.Request`），
requestId 从 `xctx.RequestId(ctx)` 取。

## 分页

```go
p := xresp.NewPage(page, size, total, list)   // xresp.Page[T]

p.Page, p.Size, p.Total, p.Pages, p.List, p.HasMore
```

规则：

- `list == nil` 序列化成 `[]`，前端不用判空。
- `size <= 0` 视为"不分页/查全部"：`pages = 0`、`hasMore = false`。
- `pages = ceil(total/size)`；计算避免大数相加或相乘溢出。

需要将数据库模型转换成响应 DTO 时，`MapPage` 映射列表并保留分页元数据：

```go
response := xresp.MapPage(page, func(item *model.User) UserDTO {
    return toUserDTO(item)
})
```

`Page` 是协议的一部分，所以放在 xresp 而不是 xdao——查库层只负责算这些数字（`xdao.ChainDao.Page`）。

## 字段说明

| 字段 | 说明 |
| --- | --- |
| `code` | 0 成功，其余见 [xerr](../xerr/README.md) 分区表 |
| `msg` | 可直接展示给用户的文案 |
| `data` | `omitempty`：失败/无返回体时不出现 |
| `requestId` | `omitempty`：ctx 里没有时不出现 |

## 测试

```bash
cd pkg/xresp && go test -cover ./...
```

覆盖：成功/失败/空返回体、非法 json 解析、requestId 头与体、requestId 缺失时字段省略、两个 ErrorHandler、分页边界（nil list、整除、最后一页、size=0、total=0）。

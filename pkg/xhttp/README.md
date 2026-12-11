# xhttp

HTTP 层：中间件 + handler 胶水。go-zero rest 专用。

```bash
go get github.com/291700351/brick-go/pkg/xhttp@v0.3.11
```

依赖 `go-zero/rest` 与同仓库的 `xctx/xresp/xjwt/xerr`；只想要错误码和响应体的话别引这个包，引 `xerr` + `xresp` 就够。

## handler 胶水：Handle* / Bind*

goctl 生成的 handler 骨架在每个接口都复制一遍"解析 → new logic → 调方法 → 写响应"。
这一组函数把它收敛掉：

| 请求体 | 响应体 | 函数 | 典型场景 |
| --- | --- | --- | --- |
| 有 | 有 | `HandleJSON` / `BindJSON` | POST/PUT 返回数据 |
| 有 | 无 | `Handle` / `BindNoResp` | 删除、状态变更（logic 只返回 error） |
| 无 | 有 | `HandleGet` / `BindGet` | `GET /xxx/info` |
| 无 | 无 | `HandleEmpty` / `BindEmptyNoResp` | 登出、ping |

`Handle*` 只接"解析 + 调用 + 写响应"的回调：

```go
func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        xhttp.HandleJSON(w, r, func(ctx context.Context, req *types.LoginReq) (*types.LoginResp, error) {
            return user.NewLoginLogic(ctx, svcCtx).Login(req)
        })
    }
}
```

`Bind*` 连 "new logic" 也接上，用方法表达式指业务方法：

```go
func LoginHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
    return xhttp.BindJSON(svcCtx, user.NewLoginLogic, (*user.LoginLogic).Login)
}
```

`template/api/handler.tpl` 生成的就是后者，新接口只有 1 行、没有重复骨架。

**无响应体的接口用 `BindNoResp` / `BindEmptyNoResp`**：goctl 对没写 `returns` 的接口生成的是
`func (l *X) M(req *types.Req) error`，和 `Bind` 要求的 `(Resp, error)` 对不上，直接编译失败。
`Bind` / `BindEmpty` 已弃用但仍保留以兼容"logic 有返回值但接口忽略"的旧代码；新接口请使用表中与 logic 签名匹配的函数。

行为统一在 `Handle*` 里，`Bind*` 只是它的薄包装：

- 解析失败 → `10001 / 400`，框架的 field/type 文案不外露。
- 回调返回 `*xerr.Error` → 按它的 code 与 HTTP 状态。
- 回调返回普通 error → `50000 / 500`，底层文案不外露。
- 成功 → `xresp.Ok`；无响应体 → `xresp.OkEmpty`（不带 `data`）。

> 用 `Bind*` 时业务方法必须是**指针接收者**（goctl 默认如此），否则方法表达式类型对不上，编译期就会报出来。

## RequestID

```go
server.Use(xhttp.RequestId())   // 透传 X-Request-Id，没有就生成 32 位 hex
```

写入两处：context（`xctx.RequestId`）和响应头（`xresp.HeaderRequestId`）。`NewID()` 单独可用，纯 hex、不依赖雪花。

## 访问日志

```go
server.Use(xhttp.AccessLog(
    xhttp.SkipPaths("/health", "/metrics"),
    xhttp.WithSlowThreshold(500*time.Millisecond),
))
```

输出一行：`GET /api/v1/user/info 200 12ms ip=1.2.3.4`。
分级：5xx → `Errorf`，超过 `WithSlowThreshold` → `Slowf`，其余 `Infof`。
已实现 `http.Flusher`，SSE 不会被 statusWriter 吞掉。

## JWTAuth

校验 `Authorization`（认 `Bearer xxx`，也认裸 token）。通过后把 claims 交给 `claimsDo`，
**它返回的 ctx 会传给下游 handler**——这是把 userId / role 带到 logic 的唯一正确姿势。

```go
// 服务里（模板 context.tpl 已自动生成这一段）
jwtManager := xjwt.NewManager(xjwt.Config{
    Secret: c.JwtAuth.AccessSecret,
    Expire: int64(time.Duration(c.JwtAuth.AccessExpire) * time.Second),
})
svcCtx.JWTAuth = xhttp.JWTAuth(jwtManager, xhttp.ClaimsToCtx)

// 路由：模板对声明了 jwt: JwtAuth 的 group 生成 jwtRoutes(serverCtx, routes...)
server.AddRoutes(
    rest.WithMiddlewares([]rest.Middleware{svcCtx.JWTAuth}, routes...),
    rest.WithPrefix("/api/v1"),
)
```

logic 里直接取，不用再解一遍 token：

```go
uid := xctx.UserID(l.ctx)   // 0 = 未登录
role := xctx.Role(l.ctx)
```

| 情况 | 行为 |
| --- | --- |
| `claimsDo` 返回 nil | 按"没改动"处理，用原 ctx 继续，不 panic |
| `claimsDo` 传 nil | 只校验不注入（不需要用户上下文的路由） |
| 要塞更多东西（租户、权限位） | 自己写同形状的函数 `func(ctx, *Claims) context.Context` |
| token 无效 | `xresp.Fail(w, r, err)`，xjwt 已包成 `xerr.ErrUnauthorized`（401 / 20001） |

> 不要混用 go-zero 的 `rest.WithJwt`：它只校验签名，claims 进不了下游 ctx，logic 只能把 token 再解一次。
> 本仓库的模板已经改成 `jwtRoutes` 包一层 `xhttp.JWTAuth`，示例服务也按这个链路。

## CORS

```go
server := rest.MustNewServer(c.RestConf,
    xhttp.CorsOption([]string{"https://a.com"}, true, []string{"X-Request-Id"}),
)
```

**必须是 `RunOption`，不能写成 `server.Use`。** go-zero 的 CORS 在路由之前处理 `OPTIONS` 预检，
挂在路由内部的中间件拦不到预检请求，浏览器会直接报跨域失败。

`origins` 传 `"*"` 时不能再 `allowCredentials: true`（浏览器规范禁止）；要带 cookie 就写具体域名。

## 测试

```bash
cd pkg/xhttp && go test -cover ./...
```

覆盖：`RequestId` 透传/生成、`NewID` 唯一性、四个 `Handle*` 的成功/解析失败/业务错误/未包装错误/空返回体、
四个 `Bind*` 的泛型推导与调用、`JWTAuth` 放行/无 token/签名错误。

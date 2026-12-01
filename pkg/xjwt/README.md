# xjwt

JWT 签发与校验，只接受 HS256（go-zero 同款：`golang-jwt/v4`）。

```bash
<<<<<<< HEAD
go get github.com/291700351/brick-go/pkg/xjwt@v0.2.3
=======
go get github.com/291700351/brick-go/pkg/xjwt@v0.2.4
>>>>>>> brick-20
```

## 配置与构造

```go
m := xjwt.NewManager(xjwt.Config{
    Secret: "change-me",
    Expire: int64(2 * time.Hour),   // 注意：time.Duration 的纳秒值
    Issuer: "brick",
    Prefix: "Bearer",               // 省略默认 Bearer
})
```

`Config` 直接映射 yaml：

```yaml
JwtAuth:
  Secret: "change-me"
  Expire: 604800000000000   # 7 天，纳秒；yaml 想写秒就在 svc 里乘 time.Second
  Issuer: "brick"
```

> `Expire` 是 `int64` 装的 `time.Duration`（纳秒）。如果你习惯配置秒，构造前自己转：
> `Expire: int64(time.Duration(c.JwtAuth.AccessExpire) * time.Second)`。

## 签发与校验

```go
token, err := m.Generate(userID, "admin")     // HS256，Subject=userID 字符串

claims, err := m.Parse(raw)                   // 裸 token
claims, err := m.ParseRequest(r)              // 从 Authorization 头取

claims.UserID   // int64
claims.Role     // string
claims.Issuer   // 来自 Config.Issuer
m.Expire()      // time.Duration，给前端算刷新时机
```

`Extract` 兼容三种写法：

```go
"Bearer xxx"    // OK
"bearer xxx"    // OK，大小写不敏感
"xxx"           // OK，裸 token
"Digest xxx"    // 返回 ""，其它方案不认
```

## 失败一律 401

```go
errors.Is(err, xerr.ErrUnauthorized)   // true
xerr.Code(err)                         // 20001
```

覆盖的情况：空 token、签名不对（换 secret）、已过期、`alg: none` 伪造、claims 类型不对。

## 为什么显式校验 alg

`Parse` 的 keyfunc 里断言 `t.Method.Alg() == HS256`，挡掉两类经典攻击：

- `alg: none`：攻击者去掉签名，声称"无需验签"。
- RS/HS 混淆：拿公钥当 HMAC 密钥，让服务端用"公钥验签"的路径去验一个自己签的 token。

## 测试

```bash
cd pkg/xjwt && go test -cover ./...
```

覆盖：签发/解析往返、issuer、有效期、错误 secret、过期、空 token、`alg:none` 拒绝、`Extract` 六种 header 写法、默认前缀。

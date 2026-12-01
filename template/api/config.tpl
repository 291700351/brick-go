// Code scaffolded by goctl. Safe to edit.
// goctl {{.version}}

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf

	// token 由 pkg/xjwt 签发、pkg/xhttp.JWTAuth 校验。
	// AccessSecret 留空时，挂了 JWT 中间件的路由一律 401——不会"没配密钥就裸奔"。
	// 没有登录接口的服务可以不动这段。
	JwtAuth struct {
		AccessSecret string `json:",optional"`
		AccessExpire int64  `json:",default=86400"` // 秒
	}

	// DB 直接映射 xdao.Config，字段名保持一一对应，减少一层转换。
	DB struct {
		// Driver 数据库类型：mysql（默认）/ postgres / sqlite / sqlserver，
		// 其它方言用 xdao.RegisterDriver 注册后在这里写驱动名。
		Dsn             string `json:",optional"`
		Driver          string `json:",default=mysql"`
		MaxOpenConns    int    `json:",default=100"`
		MaxIdleConns    int    `json:",default=20"`
		ConnMaxLifetime int    `json:",default=3600"` // 秒
		LogLevel        string `json:",default=info"` // silent / error / warn / info / debug
		SlowThresholdMs int    `json:",default=200"`
		TablePrefix     string `json:",optional"`
	}
}

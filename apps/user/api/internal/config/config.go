// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import "github.com/zeromicro/go-zero/rest"

type Config struct {
	rest.RestConf
	// token 由 pkg/xjwt 签发、pkg/xhttp.JWTAuth 校验；AccessSecret 留空则挂 JWT 的路由一律 401。
	JwtAuth struct {
		AccessSecret string `json:",optional"`
		AccessExpire int64  `json:",default=86400"`
	}

	// DB 直接映射 xdao.Config，字段名保持一一对应，减少一层转换。
	DB struct {
		Dsn             string
		MaxOpenConns    int    `json:",default=100"`
		MaxIdleConns    int    `json:",default=20"`
		ConnMaxLifetime int    `json:",default=3600"` // 秒
		LogLevel        string `json:",default=info"` // silent / error / warn / info / debug
		SlowThresholdMs int    `json:",default=200"`
		TablePrefix     string `json:",optional"`
	}
}

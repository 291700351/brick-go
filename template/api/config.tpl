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
	// 每个字段都带 yaml 标签：直接 yaml.Unmarshal 用 snake_case，
	// go-zero 的 conf 按字段名匹配（大小写不敏感），两套写法都能认。
	DB struct {
		// Driver 数据库类型：mysql（默认）/ postgres / sqlite / sqlserver，
		// 其它方言用 xdao.RegisterDriver 注册后在这里写驱动名。
		Driver          string `json:",default=mysql" yaml:"driver"`
		Dsn             string `json:",optional" yaml:"dsn"`
		MaxOpenConns    int    `json:",default=100" yaml:"max_open_conns"`
		MaxIdleConns    int    `json:",default=20" yaml:"max_idle_conns"`
		ConnMaxLifetime int    `json:",default=3600" yaml:"conn_max_lifetime"` // 秒
		LogLevel        string `json:",default=info" yaml:"log_level"`         // silent / error / warn / info / debug
		SlowThresholdMs int    `json:",default=200" yaml:"slow_threshold_ms"`
		TablePrefix     string `json:",optional" yaml:"table_prefix"`
	}
}

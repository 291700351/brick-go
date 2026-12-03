// Code scaffolded by goctl. Safe to edit.

package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf

	// DB 直接映射 xdao.Config，字段名与 api 模板保持一致。
	// Dsn 留空时服务不连库（只做计算/转发的 rpc 可以不动这段）。
	// 每个字段都带 yaml 标签：直接 yaml.Unmarshal 用 snake_case，
	// go-zero 的 conf 按字段名匹配（大小写不敏感），两套写法都能认。
	DB struct {
		Driver              string `json:",default=mysql" yaml:"driver"`
		Dsn                 string `json:",optional" yaml:"dsn"`
		MaxOpenConns        int    `json:",default=100" yaml:"max_open_conns"`
		MaxIdleConns        int    `json:",default=20" yaml:"max_idle_conns"`
		ConnMaxLifetime     int    `json:",default=3600" yaml:"conn_max_lifetime"` // 秒
		LogLevel            string `json:",default=info" yaml:"log_level"`         // silent / error / warn / info / debug
		SlowThresholdMs     int    `json:",default=200" yaml:"slow_threshold_ms"`
		TablePrefix         string `json:",optional" yaml:"table_prefix"`
		IgnoreNotFoundError bool   `json:",default=false" yaml:"ignore_not_found_error"`
	}
}

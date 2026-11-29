// Code scaffolded by goctl. Safe to edit.

package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf

	// DB 直接映射 xdao.Config，字段名与 api 模板保持一致。
	// Dsn 留空时服务不连库（只做计算/转发的 rpc 可以不动这段）。
	DB struct {
		Dsn                 string `json:",optional"`
		MaxOpenConns        int    `json:",default=100"`
		MaxIdleConns        int    `json:",default=20"`
		ConnMaxLifetime     int    `json:",default=3600"` // 秒
		LogLevel            string `json:",default=info"` // silent / error / warn / info / debug
		SlowThresholdMs     int    `json:",default=200"`
		TablePrefix         string `json:",optional"`
		IgnoreNotFoundError bool   `json:",default=false"`
	}
}

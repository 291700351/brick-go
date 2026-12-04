// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"github.com/zeromicro/go-zero/rest"

	"github.com/291700351/brick-go/pkg/xdao"
)

type Config struct {
	rest.RestConf
	// token 由 pkg/xjwt 签发、pkg/xhttp.JWTAuth 校验；AccessSecret 留空则挂 JWT 的路由一律 401。
	JwtAuth struct {
		AccessSecret string `json:",optional"`
		AccessExpire int64  `json:",default=86400"`
	}

	// DB 直接嵌 xdao.Config：字段、默认值与 yaml 标签都在基础库里。
	// 时间是 time.Duration，yaml 里写 1h / 200ms，不能写 3600。
	DB xdao.Config
}

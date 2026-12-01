//go:build !nosqlite

package xdao

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// sqlite 走纯 Go 实现（glebarez/sqlite -> modernc.org/sqlite），
// 不需要 CGO / gcc，交叉编译和 CI 里不会因为编译器缺失挂掉。
// 内存库测试、单机小服务、CLI 工具的本地缓存都能直接用："Driver: sqlite", Dsn: ":memory:"。
func init() {
	RegisterDriver("sqlite", func(cfg Config) (gorm.Dialector, error) {
		return sqlite.Open(cfg.Dsn), nil
	})
}

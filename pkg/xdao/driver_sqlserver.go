//go:build !nosqlserver

package xdao

import (
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func init() {
	RegisterDriver("sqlserver", func(cfg Config) (gorm.Dialector, error) {
		return sqlserver.Open(cfg.Dsn), nil
	})
}

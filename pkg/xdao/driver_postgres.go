//go:build !nopostgres

package xdao

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func init() {
	RegisterDriver("postgres", func(cfg Config) (gorm.Dialector, error) {
		return postgres.Open(cfg.Dsn), nil
	})
}

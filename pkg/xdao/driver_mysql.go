package xdao

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func init() {
	RegisterDriver("mysql", func(cfg Config) (gorm.Dialector, error) {
		return mysql.Open(cfg.Dsn), nil
	})
}

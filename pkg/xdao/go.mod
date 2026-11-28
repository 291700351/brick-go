module github.com/icelee/brick_server/pkg/xgorm

go 1.26.0

require (
	github.com/icelee/brick_server/pkg/xerr v0.2.0
	github.com/icelee/brick_server/pkg/xresp v0.3.0
	github.com/zeromicro/go-zero v1.6.6
	gorm.io/driver/mysql v1.5.7
	gorm.io/gen v0.3.29
	gorm.io/gorm v1.25.12
)

replace (
	github.com/icelee/brick_server/pkg/xctx => ../xctx
	github.com/icelee/brick_server/pkg/xerr => ../xerr
	github.com/icelee/brick_server/pkg/xresp => ../xresp
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/fatih/color v1.17.0 // indirect
	github.com/go-sql-driver/mysql v1.8.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/icelee/brick_server/pkg/xctx v0.2.0 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/spaolacci/murmur3 v1.1.0 // indirect
	go.opentelemetry.io/otel v1.19.0 // indirect
	go.opentelemetry.io/otel/trace v1.19.0 // indirect
	go.uber.org/automaxprocs v1.5.3 // indirect
	golang.org/x/exp v0.0.0-20240112132812-db7319d0e0e3 // indirect
	golang.org/x/mod v0.43.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.16.0 // indirect
	golang.org/x/tools v0.53.0 // indirect
	gorm.io/datatypes v1.2.4 // indirect
	gorm.io/hints v1.1.0 // indirect
	gorm.io/plugin/dbresolver v1.5.3 // indirect
)

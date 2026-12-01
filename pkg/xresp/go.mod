module github.com/291700351/brick-go/pkg/xresp

go 1.27.3

require (
	github.com/291700351/brick-go/pkg/xctx v0.2.5
	github.com/291700351/brick-go/pkg/xerr v0.2.5
)

replace (
	github.com/291700351/brick-go/pkg/xctx => ../xctx
	github.com/291700351/brick-go/pkg/xerr => ../xerr
)

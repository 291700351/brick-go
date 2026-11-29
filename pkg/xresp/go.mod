module github.com/icelee/brick_server/pkg/xresp

go 1.27.3

require (
	github.com/icelee/brick_server/pkg/xctx v0.1.0
	github.com/icelee/brick_server/pkg/xerr v0.1.0
)

replace (
	github.com/icelee/brick_server/pkg/xctx => ../xctx
	github.com/icelee/brick_server/pkg/xerr => ../xerr
)

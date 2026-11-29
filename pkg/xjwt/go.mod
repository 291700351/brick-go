module github.com/icelee/brick_server/pkg/xjwt

go 1.27.3

require (
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/icelee/brick_server/pkg/xerr v0.1.0
)

replace github.com/icelee/brick_server/pkg/xerr => ../xerr

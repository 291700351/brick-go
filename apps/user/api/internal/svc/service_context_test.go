// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"testing"

	"api/internal/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ServiceContext 构造不连库（xdao.Init 只登记配置），所以这个测试不需要 MySQL。
func TestNewServiceContext(t *testing.T) {
	c := config.Config{}
	c.JwtAuth.AccessSecret = "test-secret"

	svcCtx := NewServiceContext(c)
	require.NotNil(t, svcCtx)
	assert.Equal(t, c, svcCtx.Config)
	assert.NotNil(t, svcCtx.JWT, "登录签发要复用同一个 Manager")
	assert.NotNil(t, svcCtx.JWTAuth)
}

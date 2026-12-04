// Code scaffolded by goctl. Safe to edit.
// goctl {{.version}}
//
// 集成测试：起真服务（真端口、真 svc、真 DB），断言框架层也被 xresp 归一化。
// 未配置 DB.Dsn 时跳过：起服务后 repo 会走 xdao.DB(ctx)，那时才连库。

package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"{{.projectPkg}}/internal/config"
	"{{.projectPkg}}/internal/handler"
	"{{.projectPkg}}/internal/svc"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

func TestServerIntegration(t *testing.T) {
	var c config.Config
	conf.MustLoad("etc/{{.serviceName}}.yaml", &c)

	// 脚手架里的 Dsn 是占位值，真连库会 panic，先跳过
	if c.DB.Dsn == "" || strings.Contains(c.DB.Dsn, "CHANGE_ME") {
		t.Skip("未配置真实 DB.Dsn，跳过集成测试：repo 首次查询时会连库")
	}

	// 先借一个空闲端口再还回去，避免和本地已起的服务撞车
	c.Host = "127.0.0.1"
	c.Port = freePort(t)

	server := rest.MustNewServer(c.RestConf)
	handler.RegisterHandlers(server, svc.NewServiceContext(c))
	go server.Start()
	defer server.Stop()

	base := fmt.Sprintf("http://%s:%d", c.Host, c.Port)
	waitReady(t, base)

	t.Run("未知路由也返回统一响应体", func(t *testing.T) {
		resp, err := http.Get(base + "/__not_exists__")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusNotFound, resp.StatusCode)
		assert.Equal(t, "application/json; charset=utf-8", resp.Header.Get("Content-Type"))

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		assert.Contains(t, string(body), `"code":30001`)
		assert.Contains(t, string(body), `"msg"`)
	})
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := l.Addr().(*net.TCPAddr).Port
	require.NoError(t, l.Close())
	return port
}

func waitReady(t *testing.T, base string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := http.Get(base + "/__not_exists__"); err == nil {
			resp.Body.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("server not ready: %s", base)
}

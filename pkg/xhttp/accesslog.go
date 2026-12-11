package xhttp

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

type accessLogConfig struct {
	slowThreshold time.Duration
	skipPaths     map[string]struct{}
}

// AccessLogOption 访问日志可选项。
type AccessLogOption func(*accessLogConfig)

// WithSlowThreshold 超过该耗时的请求用 slow 级别打点，方便做慢接口告警。
func WithSlowThreshold(d time.Duration) AccessLogOption {
	return func(c *accessLogConfig) {
		if d > 0 {
			c.slowThreshold = d
		}
	}
}

// SkipPaths 健康检查、metrics 这类高频无意义路径不打日志。
func SkipPaths(paths ...string) AccessLogOption {
	return func(c *accessLogConfig) {
		for _, p := range paths {
			c.skipPaths[p] = struct{}{}
		}
	}
}

// AccessLog 访问日志中间件：方法、路径、状态码、耗时、客户端 IP、链路 ID。
func AccessLog(opts ...AccessLogOption) rest.Middleware {
	cfg := accessLogConfig{
		slowThreshold: 500 * time.Millisecond,
		skipPaths:     map[string]struct{}{},
	}
	for _, opt := range opts {
		opt(&cfg)
	}

	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if _, skip := cfg.skipPaths[r.URL.Path]; skip {
				next(w, r)
				return
			}

			start := time.Now()
			ww := &statusWriter{ResponseWriter: w, status: http.StatusOK}
			next(ww, r)

			cost := time.Since(start)
			line := fmt.Sprintf("%s %s %d %s ip=%s", r.Method, r.URL.Path, ww.status, cost, clientIP(r))
			logger := logx.WithContext(r.Context())

			switch {
			case ww.status >= http.StatusInternalServerError:
				logger.Errorf("[HTTP] %s", line)
			case cost > cfg.slowThreshold:
				logger.Slowf("[HTTP] SLOW %s", line)
			default:
				logger.Infof("[HTTP] %s", line)
			}
		}
	}
}

// statusWriter 记录真实写出的状态码，同时保留 Flush 能力（SSE 场景）。
type statusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(status int) {
	if w.wroteHeader {
		return

	}
	w.status = status
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.wroteHeader = true
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap 让 http.ResponseController 能顺着包装层找到底层的 Flusher / Hijacker / SetDeadline。
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Hijack 把底层连接交出去：WebSocket、HTTP/2 升级、长连接都会断言 http.Hijacker，
// 包一层之后断言就失效了（表现为 503 / "response writer does not implement http.Hijacker"）。
func (w *statusWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("xhttp: %T 不支持 Hijack", w.ResponseWriter)
	}
	return hijacker.Hijack()
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if first, _, _ := strings.Cut(xff, ","); first != "" {
			return strings.TrimSpace(first)
		}
	}
	if xrip := r.Header.Get("X-Real-Ip"); xrip != "" {
		return xrip
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

package xhttp

import (
	"bufio"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// hijackableWriter 模拟底层支持连接升级的 ResponseWriter（WebSocket 场景）。
type hijackableWriter struct {
	http.ResponseWriter
	hijacked bool
}

func (h *hijackableWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h.hijacked = true
	return nil, nil, nil
}

func TestStatusWriterKeepsHijacker(t *testing.T) {
	h := AccessLog()(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("包一层之后丢了 http.Hijacker：WebSocket 升级会失败")
		}
		if _, _, err := hj.Hijack(); err != nil {
			t.Fatalf("Hijack: %v", err)
		}
	})

	base := &hijackableWriter{ResponseWriter: httptest.NewRecorder()}
	r := httptest.NewRequest(http.MethodGet, "/ws", nil)
	h(base, r)

	if !base.hijacked {
		t.Fatal("Hijack 没有透到底层 writer")
	}
}

func TestStatusWriterUnwrap(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := &statusWriter{ResponseWriter: rec, status: http.StatusOK}
	if sw.Unwrap() != http.ResponseWriter(rec) {
		t.Fatal("Unwrap 应返回底层 ResponseWriter")
	}
	// 底层不支持 Hijack 时要给出明确错误，而不是 panic。
	if _, _, err := sw.Hijack(); err == nil {
		t.Fatal("底层不支持 Hijack 时应返回错误")
	}
}

func TestStatusWriterRecordsStatusOnce(t *testing.T) {
	rec := httptest.NewRecorder()
	sw := &statusWriter{ResponseWriter: rec, status: http.StatusOK}
	sw.WriteHeader(http.StatusCreated)
	sw.WriteHeader(http.StatusInternalServerError) // 第二次应被忽略
	if sw.status != http.StatusCreated || rec.Code != http.StatusCreated {
		t.Fatalf("status = %d / %d, want 201", sw.status, rec.Code)
	}
}

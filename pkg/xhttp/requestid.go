package xhttp

import (
	crand "crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"github.com/zeromicro/go-zero/rest"

	"github.com/icelee/brick_server/pkg/xctx"
	"github.com/icelee/brick_server/pkg/xresp"
)

// RequestId 给每个请求生成链路 ID：
//   - 网关注入的 X-Request-Id 直接透传
//   - 没有就生成一个 32 位 hex
//
// 写进 context 和响应头，后续 SQL 日志、业务日志都能按它串起来。
func RequestId() rest.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(xresp.HeaderRequestId)
			if id == "" {
				id = NewID()
			}
			w.Header().Set(xresp.HeaderRequestId, id)
			next(w, r.WithContext(xctx.WithRequestId(r.Context(), id)))
		}
	}
}

// NewID 32 位 hex 链路 ID。
func NewID() string {
	var buf [16]byte
	if _, err := crand.Read(buf[:]); err != nil {
		// 理论上不可达；兜底用时间戳，保证不返回空串
		return strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	return hex.EncodeToString(buf[:])
}

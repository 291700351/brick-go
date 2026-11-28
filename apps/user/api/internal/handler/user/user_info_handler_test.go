// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"bytes"

	"net/http"
	"net/http/httptest"
	"testing"

	"api/internal/config"
	"api/internal/svc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserInfoHandler(t *testing.T) {
	c := config.Config{}
	// handler 只把 svcCtx 透传给 logic，这里不连库：直接给个带 Config 的空壳
	svcCtx := &svc.ServiceContext{Config: c}

	tests := []struct {
		name       string
		reqBody    interface{}
		wantStatus int
		wantCode   string // 断言响应体里的业务码，格式统一由 xresp 保证
	}{
		{
			name:       "success",
			wantStatus: http.StatusOK,
			wantCode:   `"code":0`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reqBody []byte

			req, err := http.NewRequest("POST", "/ut", bytes.NewBuffer(reqBody))
			require.NoError(t, err)
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			UserInfoHandler(svcCtx).ServeHTTP(rr, req)
			t.Log(rr.Body.String())
			assert.Equal(t, tt.wantStatus, rr.Code)
			assert.Contains(t, rr.Body.String(), tt.wantCode)
		})
	}
}

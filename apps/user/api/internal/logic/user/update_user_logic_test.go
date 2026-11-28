// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"
	"testing"

	"api/internal/config"
	"api/internal/svc"
	"api/internal/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateUserLogic_UpdateUser(t *testing.T) {
	c := config.Config{}
	// logic 单测不该连库：给个只带 Config 的空壳，需要依赖时自己在 setupMocks 里塞
	mockSvcCtx := &svc.ServiceContext{Config: c}
	// init mock service context here
	// TODO: 补完下面的 mock 与断言后删掉这行 Skip；stub logic 直接返回 (nil, nil)，不 Skip 必红。
	t.Skip("scaffold: 先补 mock 再跑")

	tests := []struct {
		name       string
		ctx        context.Context
		setupMocks func()
		req        *types.UpdateUserReq
		wantErr    bool
		checkResp  func(resp *types.UserInfo, err error)
	}{
		{
			name: "response error",
			ctx:  context.Background(),
			setupMocks: func() {
				// mock data for this test case
			},
			req: &types.UpdateUserReq{
				// TODO: init your request here
			},
			wantErr: true,
			checkResp: func(resp *types.UserInfo, err error) {
				// TODO: Add your check logic here
			},
		},
		{
			name: "successful",
			ctx:  context.Background(),
			setupMocks: func() {
				// Mock data for this test case
			},
			req: &types.UpdateUserReq{
				// TODO: init your request here
			},
			wantErr: false,
			checkResp: func(resp *types.UserInfo, err error) {
				// TODO: Add your check logic here
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMocks()
			l := NewUpdateUserLogic(tt.ctx, mockSvcCtx)
			resp, err := l.UpdateUser(tt.req)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, resp)
			}
			tt.checkResp(resp, err)
		})
	}
}

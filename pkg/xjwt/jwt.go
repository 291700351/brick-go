// Package xjwt JWT 签发与校验，基于 golang-jwt/v4（go-zero 同款实现）。
package xjwt

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/icelee/brick_server/pkg/xerr"
)

// Claims 业务声明，RegisteredClaims 负责过期时间/签发者校验。
type Claims struct {
	UserID int64  `json:"uid"`
	Role   string `json:"role,omitempty"`
	gojwt.RegisteredClaims
}

// Manager 一个服务一个实例，线程安全（只读字段）。
type Manager struct {
	secret []byte
	expire time.Duration
	issuer string
	prefix string
}

func NewManager(
	cfg Config,
) *Manager {
	if cfg.Prefix == "" {
		cfg.Prefix = "Bearer"
	}
	return &Manager{
		secret: []byte(cfg.Secret),
		expire: time.Duration(cfg.Expire),
		issuer: cfg.Issuer,
		prefix: cfg.Prefix,
	}
}

// Expire 返回有效期，登录响应里的 expiresIn 直接用它算。
func (m *Manager) Expire() time.Duration { return m.expire }

// Generate 签发 access token。
func (m *Manager) Generate(userId int64,
	role string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: userId,
		Role:   role,
		RegisteredClaims: gojwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", userId),
			IssuedAt:  gojwt.NewNumericDate(now),
			NotBefore: gojwt.NewNumericDate(now.Add(-time.Minute)),
			ExpiresAt: gojwt.NewNumericDate(now.Add(m.expire)),
		},
	}
	token, err := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", xerr.WithCause(xerr.ErrInternal, err)
	}
	return token, nil
}

// Parse 校验并解析 token，失败一律返回 401 业务错误。
func (m *Manager) Parse(raw string) (*Claims, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, xerr.WithCause(xerr.ErrUnauthorized, errors.New("missing token"))
	}

	token, err := gojwt.ParseWithClaims(raw, &Claims{}, func(t *gojwt.Token) (any, error) {
		// 防算法混淆：只接受签发时用的 HS256
		if t.Method.Alg() != gojwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %s", t.Method.Alg())
		}
		return m.secret, nil
	})
	if err != nil {
		return nil, xerr.WithCause(xerr.ErrUnauthorized, err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, xerr.WithCause(xerr.ErrUnauthorized, gojwt.ErrTokenInvalidClaims)
	}
	return claims, nil
}

// ParseRequest 从 header 取 token 并校验。
func (m *Manager) ParseRequest(r *http.Request) (*Claims, error) {
	return m.Parse(m.Extract(r))
}

// Extract 兼容 "Bearer xxx" 和裸 token 两种写法。
func (m *Manager) Extract(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("Authorization"))
	if raw == "" {
		return ""
	}
	parts := strings.SplitN(raw, " ", 2)
	if len(parts) == 2 {
		if strings.EqualFold(parts[0], m.prefix) {
			return strings.TrimSpace(parts[1])
		}
		return ""
	}
	return raw
}

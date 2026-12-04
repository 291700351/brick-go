// Package xjwt JWT 签发与校验，基于 golang-jwt/v4（go-zero 同款实现）。
package xjwt

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/291700351/brick-go/pkg/xerr"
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

func NewManager(cfg Config) *Manager {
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
//
// 没配 secret 时直接报错：用空密钥签出来的 token 任何人都能伪造，
// 不能让它静默地"看起来正常"。
func (m *Manager) Generate(userId int64, role string) (string, error) {
	if len(m.secret) == 0 {
		return "", xerr.WithCause(xerr.ErrInternal, errors.New("jwt secret is empty"))
	}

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

	// 没配 secret 时一律 401：否则空密钥签的 token 也能通过校验（等于没有鉴权）。
	// 模板里 AccessSecret 是 optional，这条判断就是"没配密钥不裸奔"的兜底。
	if len(m.secret) == 0 {
		return nil, xerr.WithCause(xerr.ErrUnauthorized, errors.New("jwt secret is empty"))
	}

	opts := []gojwt.ParserOption{
		// 防算法混淆：只接受签发时用的 HS256（防 alg=none / RS256 混淆攻击）
		gojwt.WithValidMethods([]string{gojwt.SigningMethodHS256.Alg()}),
	}
	// 配了 issuer 就顺带校验 iss；没配时不校验，兼容老 token。
	if m.issuer != "" {
		opts = append(opts, gojwt.WithIssuer(m.issuer))
	}

	token, err := gojwt.ParseWithClaims(raw, &Claims{}, func(t *gojwt.Token) (any, error) {
		if t.Method.Alg() != gojwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %s", t.Method.Alg())
		}
		return m.secret, nil
	}, opts...)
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

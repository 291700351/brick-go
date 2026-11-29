package xjwt

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"

	"github.com/icelee/brick_server/pkg/xerr"
)

func newManager(secret string, ttl time.Duration) *Manager {
	return NewManager(Config{Secret: secret, Expire: int64(ttl), Issuer: "brick"})
}

func TestGenerateAndParse(t *testing.T) {
	m := newManager("secret", time.Hour)

	token, err := m.Generate(42, "admin")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if token == "" {
		t.Fatalf("token 为空")
	}

	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if claims.UserID != 42 || claims.Role != "admin" {
		t.Fatalf("claims = %+v", claims)
	}
	if claims.Issuer != "brick" {
		t.Fatalf("issuer = %q", claims.Issuer)
	}
}

func TestExpire(t *testing.T) {
	m := newManager("secret", 2*time.Hour)
	if m.Expire() != 2*time.Hour {
		t.Fatalf("Expire = %v", m.Expire())
	}
}

func TestParse_WrongSecret(t *testing.T) {
	token, err := newManager("a", time.Hour).Generate(1, "")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	_, err = newManager("b", time.Hour).Parse(token)
	if !errors.Is(err, xerr.ErrUnauthorized) {
		t.Fatalf("错误 secret 应返回 401，实际 %v", err)
	}
	if xerr.Code(err) != xerr.CodeUnauthorized {
		t.Fatalf("code = %d", xerr.Code(err))
	}
}

func TestParse_Expired(t *testing.T) {
	m := newManager("secret", -time.Minute) // 签发即过期
	token, err := m.Generate(1, "")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	if _, err := m.Parse(token); !errors.Is(err, xerr.ErrUnauthorized) {
		t.Fatalf("过期 token 应返回 401，实际 %v", err)
	}
}

func TestParse_Empty(t *testing.T) {
	if _, err := newManager("secret", time.Hour).Parse("  "); !errors.Is(err, xerr.ErrUnauthorized) {
		t.Fatalf("空 token 应返回 401，实际 %v", err)
	}
}

func TestParse_RejectsAlgNone(t *testing.T) {
	raw, err := gojwt.NewWithClaims(gojwt.SigningMethodNone, Claims{
		UserID: 99,
		RegisteredClaims: gojwt.RegisteredClaims{
			Issuer:    "brick",
			ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString(gojwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("构造 none token: %v", err)
	}

	if _, err := newManager("secret", time.Hour).Parse(raw); !errors.Is(err, xerr.ErrUnauthorized) {
		t.Fatalf("alg=none 必须被拒绝，实际 %v", err)
	}
}

func TestExtract(t *testing.T) {
	m := newManager("secret", time.Hour)

	tests := []struct {
		name   string
		auth   string
		wanted string
	}{
		{"Bearer", "Bearer tok", "tok"},
		{"小写 bearer", "bearer tok", "tok"},
		{"裸 token", "tok", "tok"},
		{"空", "", ""},
		{"只有空格", "   ", ""},
		{"其它方案", "Digest tok", ""},
		{"Bearer 后带空格", "Bearer   tok  ", "tok"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.auth != "" {
				r.Header.Set("Authorization", tt.auth)
			}
			if got := m.Extract(r); got != tt.wanted {
				t.Fatalf("Extract = %q, want %q", got, tt.wanted)
			}
		})
	}
}

func TestParseRequest(t *testing.T) {
	m := newManager("secret", time.Hour)
	token, err := m.Generate(7, "user")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)

	claims, err := m.ParseRequest(r)
	if err != nil {
		t.Fatalf("ParseRequest: %v", err)
	}
	if claims.UserID != 7 || claims.Role != "user" {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestNewManager_DefaultPrefix(t *testing.T) {
	m := NewManager(Config{Secret: "s", Expire: int64(time.Hour)})
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Authorization", "Basic tok")
	if got := m.Extract(r); got != "" {
		t.Fatalf("默认前缀 Bearer，Basic 不该被识别，实际 %q", got)
	}
}

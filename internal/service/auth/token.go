package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/ukaans/information-center-backend/internal/config"
	"github.com/ukaans/information-center-backend/internal/platform/apperr"
)

// Claims 只放鉴权必需字段：身份（uid）、租户（tid）、角色。
// 不放权限列表，角色映射在服务端做，改权限不用重签 token。
type Claims struct {
	UserID   uint64 `json:"uid"`
	TenantID uint64 `json:"tid"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

type TokenIssuer struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

func NewTokenIssuer(cfg config.JWT) *TokenIssuer {
	return &TokenIssuer{secret: []byte(cfg.Secret), issuer: cfg.Issuer, ttl: cfg.TTL}
}

// Issue 签发 token。
func (t *TokenIssuer) Issue(userID, tenantID uint64, role string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(t.ttl)
	claims := Claims{
		UserID:   userID,
		TenantID: tenantID,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    t.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-30 * time.Second)),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	if err != nil {
		return "", time.Time{}, apperr.Wrap(apperr.CodeInternal, "签发 token 失败", err)
	}
	return token, exp, nil
}

// Parse 校验 token，并把过期与其他错误区分开（前端据此决定是否跳登录页）。
func (t *TokenIssuer) Parse(tokenStr string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(tk *jwt.Token) (interface{}, error) {
		if _, ok := tk.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return t.secret, nil
	}, jwt.WithIssuer(t.issuer), jwt.WithExpirationRequired())

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, apperr.Wrap(apperr.CodeTokenExpired, "登录已过期", err)
		}
		return nil, apperr.Wrap(apperr.CodeUnauthorized, "无效的凭证", err)
	}
	if !token.Valid {
		return nil, apperr.New(apperr.CodeUnauthorized, "无效的凭证")
	}
	return claims, nil
}

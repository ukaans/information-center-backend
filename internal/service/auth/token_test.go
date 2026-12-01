package auth

import (
	"testing"
	"time"

	"github.com/ukaans/information-center-backend/internal/config"
	"github.com/ukaans/information-center-backend/internal/platform/apperr"
)

func newIssuer(ttl time.Duration) *TokenIssuer {
	return NewTokenIssuer(config.JWT{Secret: "test-secret-at-least-16", Issuer: "test", TTL: ttl})
}

func TestIssueAndParse(t *testing.T) {
	is := newIssuer(time.Hour)
	tok, _, err := is.Issue(7, 2, "tenant_admin")
	if err != nil {
		t.Fatal(err)
	}
	c, err := is.Parse(tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != 7 || c.TenantID != 2 || c.Role != "tenant_admin" {
		t.Fatalf("claims 不符: %+v", c)
	}
}

func TestParseExpired(t *testing.T) {
	is := newIssuer(-time.Minute) // 立即过期
	tok, _, err := is.Issue(1, 1, "member")
	if err != nil {
		t.Fatal(err)
	}
	_, err = is.Parse(tok)
	if e := apperr.From(err); e == nil || e.Code != apperr.CodeTokenExpired {
		t.Fatalf("期望 CodeTokenExpired，实际 %v", err)
	}
}

func TestParseWrongSecret(t *testing.T) {
	tok, _, _ := newIssuer(time.Hour).Issue(1, 1, "member")
	other := NewTokenIssuer(config.JWT{Secret: "another-secret-16chars", Issuer: "test", TTL: time.Hour})
	if _, err := other.Parse(tok); err == nil {
		t.Fatal("不同密钥应校验失败")
	}
}


package tests

import (
	"crypto/rand"
	"testing"
	"time"

	"kekehaha/urlshortener/internal/lib/api/authjwt"
)

func TestTokens(t *testing.T) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	token, err := authjwt.GenerateAccessToken(42, "user", key, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := authjwt.ValidateAccessToken(token, key)
	if err != nil || claims.UserID != 42 || claims.Role != "user" {
		t.Fatal("invalid access claims", err)
	}
	if _, err := authjwt.ValidateAccessToken(token, key[:16]); err == nil {
		t.Fatal("accepted incorrect key")
	}
	expired, err := authjwt.GenerateAccessToken(42, "user", key, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := authjwt.ValidateAccessToken(expired, key); err == nil {
		t.Fatal("accepted expired token")
	}
	refresh, err := authjwt.GenerateRefreshToken(42, key, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := authjwt.ValidateAccessToken(refresh, key); err == nil {
		t.Fatal("accepted refresh token as access token")
	}
	again, err := authjwt.GenerateRefreshToken(42, key, time.Hour)
	if err != nil || refresh == again {
		t.Fatal("expected unique refresh token", err)
	}
}

package admin

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"studio/internal/model"
)

func TestSignAndParse(t *testing.T) {
	secret := "studio-dev-secret-please-change-01"
	token, err := Sign(secret, model.Manager{ID: 3, Username: "admin", RoleID: 1})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := Parse(secret, token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != 3 || claims.Username != "admin" || claims.RoleID != 1 {
		t.Fatalf("got %+v", claims)
	}
	if _, err := Parse(secret, token+"x"); err == nil {
		t.Fatal("篡改后的 token 不应该通过")
	}
	expired := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"uid": float64(1), "username": "a", "role_id": float64(1),
		"exp": time.Now().Add(-time.Minute).Unix(),
	})
	signed, err := expired.SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(secret, signed); err == nil {
		t.Fatal("过期 token 不应该通过")
	}
}

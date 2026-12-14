package auth

import (
	"testing"
	"time"
)

func TestSignAndParseAdminToken(t *testing.T) {
	secret := "test-secret-key-for-jwt"
	token, _, err := SignAdminToken(42, "a@test.com", AdminRoleAdmin, secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := ParseAdminToken(token, secret)
	if err != nil {
		t.Fatal(err)
	}
	if claims.AdminID != 42 || claims.Email != "a@test.com" || claims.Role != AdminRoleAdmin {
		t.Fatalf("%+v", claims)
	}
}
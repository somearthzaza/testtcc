package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func generateTestToken(userID uint, secret string, expired bool) string {
	exp := time.Now().Add(24 * time.Hour)
	if expired {
		exp = time.Now().Add(-1 * time.Hour)
	}

	claims := jwt.MapClaims{
		"user_id": float64(userID),
		"exp":     exp.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(secret))
	return signed
}

const testSecret = "test-secret"

func setupApp() *fiber.App {
	app := fiber.New()
	app.Use(AuthJWT(testSecret))
	app.Get("/protected", func(c fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"userID": c.Locals("userID")})
	})
	return app
}

func TestGenerateJWT(t *testing.T) {
	userID := uint(123)
	secretKey := "mysecretkey"
	token, err := GenerateJWT(userID, secretKey)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if token == "" {
		t.Error("expected token, got empty")
	}
}

func TestVerifyJWT(t *testing.T) {
	userID := uint(123)
	secretKey := "mysecretkey"
	token, _ := GenerateJWT(userID, secretKey)

	claims, err := verifyJWT(token, secretKey)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if claims["userId"] != float64(userID) { // JWT claims are float64
		t.Errorf("expected userId %v, got %v", userID, claims["userId"])
	}
}

func TestVerifyJWT_invalidToken(t *testing.T) {
	secretKey := "mysecretkey"
	_, err := verifyJWT("invalidtoken", secretKey)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestVerifyJWT_wrongSecret(t *testing.T) {
	userID := uint(123)
	secretKey := "mysecretkey"
	token, _ := GenerateJWT(userID, secretKey)

	_, err := verifyJWT(token, "wrongsecret")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestAuthJWT_noCookie(t *testing.T) {
	app := setupApp()

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)

	res, _ := app.Test(req)
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", res.StatusCode)
	}
}

func TestAuthJWT_expiredToken(t *testing.T) {
	app := setupApp()
	token := generateTestToken(1, testSecret, true)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "jwt", Value: token})

	res, _ := app.Test(req)
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", res.StatusCode)
	}
}

func TestAuthJWT_invalidSecret(t *testing.T) {
	app := setupApp()
	token := generateTestToken(1, "wrong-secret", false)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "jwt", Value: token})

	res, _ := app.Test(req)
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", res.StatusCode)
	}
}

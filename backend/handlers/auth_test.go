package handlers

import (
	"backend/models"
	"backend/services"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

type mockAuthService struct {
	err error
}

func (m mockAuthService) Login(loginReq models.LoginRequest) (models.LoginResponse, error) {
	return models.LoginResponse{AccessToken: "mocked_token"}, m.err
}

func (m mockAuthService) Register(user models.User) error {
	return m.err
}

func (m mockAuthService) GetUserByID(userID int) (models.User, error) {
	return models.User{UserName: "existinguser", Password: "password"}, m.err
}

func TestLogin_Success(t *testing.T) {
	mock := mockAuthService{err: nil}
	handler := NewAuthHandler(mock)

	app := fiber.New()
	app.Post("/login", handler.Login)

	body, _ := json.Marshal(models.LoginRequest{
		UserName: "testuser",
		Password: "testpassword",
	})

	req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("expected status %d, got %d", fiber.StatusOK, resp.StatusCode)
	}
}

func TestLogin_Failure(t *testing.T) {
	mock := mockAuthService{err: services.ErrorInvalidCredential}
	handler := NewAuthHandler(mock)

	app := fiber.New()
	app.Post("/login", handler.Login)

	body, _ := json.Marshal(models.LoginRequest{
		UserName: "testuser",
		Password: "wrongpassword",
	})

	req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf("expected status %d, got %d", fiber.StatusUnauthorized, resp.StatusCode)
	}
}

func TestLogin_MissingFields(t *testing.T) {
	mock := mockAuthService{err: nil}
	handler := NewAuthHandler(mock)

	app := fiber.New()
	app.Post("/login", handler.Login)

	body, _ := json.Marshal(models.LoginRequest{
		UserName: "",
		Password: "",
	})

	req := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("expected status %d, got %d", fiber.StatusBadRequest, resp.StatusCode)
	}
}

func TestRegister_Success(t *testing.T) {
	mock := mockAuthService{err: nil}
	handler := NewAuthHandler(mock)

	app := fiber.New()
	app.Post("/register", handler.Register)

	body, _ := json.Marshal(models.RegisterRequest{
		UserName: "newuser",
		Password: "newpassword",
	})

	req := httptest.NewRequest("POST", "/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("expected status %d, got %d", fiber.StatusOK, resp.StatusCode)
	}
}

func TestRegister_Failure(t *testing.T) {
	mock := mockAuthService{err: fmt.Errorf("user already exists")}
	handler := NewAuthHandler(mock)

	app := fiber.New()
	app.Post("/register", handler.Register)

	body, _ := json.Marshal(models.RegisterRequest{
		UserName: "existinguser",
		Password: "password",
	})

	req := httptest.NewRequest("POST", "/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", fiber.StatusInternalServerError, resp.StatusCode)
	}
}

func TestRegister_MissingFields(t *testing.T) {
	mock := mockAuthService{err: nil}
	handler := NewAuthHandler(mock)

	app := fiber.New()
	app.Post("/register", handler.Register)

	body, _ := json.Marshal(models.RegisterRequest{
		UserName: "",
		Password: "",
	})

	req := httptest.NewRequest("POST", "/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("expected status %d, got %d", fiber.StatusBadRequest, resp.StatusCode)
	}
}

func TestMe_Success(t *testing.T) {
}

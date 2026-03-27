package services

import (
	"backend/models"
	"bytes"
	"fmt"
	"testing"

	"golang.org/x/crypto/argon2"
)

type mockAuthRepo struct {
	loginReq models.LoginRequest
	user     *models.User
	err      error
}

func (mc mockAuthRepo) FindByUserName(user string) (*models.User, error) {
	return mc.user, mc.err
}

func (mc mockAuthRepo) CreateUser(user *models.User) error {
	return mc.err
}

func (mc mockAuthRepo) GetUserByID(userID int) (*models.User, error) {
	return mc.user, mc.err
}

func TestLogin_success(t *testing.T) {
	hashed, _ := hashPassword("123456")
	fmt.Printf("Hashed password: %s\n", hashed)
	mock := mockAuthRepo{
		user:     &models.User{UserName: "earth", Password: hashed},
		loginReq: models.LoginRequest{UserName: "earth", Password: "123456"},
	}
	svc := NewAuthServices(mock, "secret")

	res, err := svc.Login(mock.loginReq)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if res.AccessToken == "" {
		t.Error("expected token, got empty")
	}
}

func TestLogin_failed(t *testing.T) {
	mock := mockAuthRepo{
		user:     &models.User{UserName: "earth", Password: "password"},
		loginReq: models.LoginRequest{UserName: "earth", Password: "wrongpassword"},
	}
	svc := NewAuthServices(mock, "secret")

	_, err := svc.Login(mock.loginReq)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLogin_userNotFound(t *testing.T) {
	mock := mockAuthRepo{
		user: &models.User{UserName: "earth", Password: "password"},
		err:  fmt.Errorf("user not found"),
	}
	svc := NewAuthServices(mock, "secret")

	_, err := svc.Login(models.LoginRequest{UserName: "nonexistent", Password: "password"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRegister_success(t *testing.T) {
	mock := mockAuthRepo{
		user: nil,
		err:  nil,
	}
	svc := NewAuthServices(mock, "secret")

	err := svc.Register(models.User{UserName: "newuser", Password: "newpassword"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestRegister_failed(t *testing.T) {
	mock := mockAuthRepo{
		err: fmt.Errorf("user already exists"),
	}
	svc := NewAuthServices(mock, "secret")

	err := svc.Register(models.User{UserName: "existinguser", Password: "password"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRegister_userAlreadyExists(t *testing.T) {
	mock := mockAuthRepo{
		user: &models.User{UserName: "existinguser", Password: "password"},
		err:  nil,
	}
	svc := NewAuthServices(mock, "secret")

	err := svc.Register(models.User{UserName: "existinguser", Password: "password"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err != ErrorUserExists {
		t.Fatalf("expected error %v, got %v", ErrorUserExists, err)
	}
}

func TestGetUserByID_success(t *testing.T) {
	mock := mockAuthRepo{
		user: &models.User{ID: 1, UserName: "existinguser", Password: "password"},
		err:  nil,
	}
	svc := NewAuthServices(mock, "secret")

	_, err := svc.GetUserByID(mock.user.ID)
	if err != nil {
		t.Fatalf("expected result, got error: %v", err)
	}
}

func TestGetUserByID_notfound(t *testing.T) {
	mock := mockAuthRepo{
		user: &models.User{ID: 1, UserName: "existinguser", Password: "password"},
		err:  ErrorNotFound,
	}
	svc := NewAuthServices(mock, "secret")

	_, err := svc.GetUserByID(mock.user.ID)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err != ErrorNotFound {
		t.Fatalf("expected error %v, got %v", ErrorNotFound, err)
	}
}

func TestArgon2Consistency(t *testing.T) {
	password := []byte("my_secure_password")
	salt := []byte("random_salt_value")
	timeCost := uint32(3)
	memoryCost := uint32(64 * 1024)
	threads := uint8(4)
	keyLength := uint32(32)

	hash1 := argon2.IDKey(password, salt, timeCost, memoryCost, threads, keyLength)
	hash2 := argon2.IDKey(password, salt, timeCost, memoryCost, threads, keyLength)

	if !bytes.Equal(hash1, hash2) {
		t.Error("Identical inputs produced inconsistent hashes")
	}

	differentPassword := []byte("my_secure_password2")
	hash3 := argon2.IDKey(differentPassword, salt, timeCost, memoryCost, threads, keyLength)

	if bytes.Equal(hash1, hash3) {
		t.Error("Different passwords produced the same hash")
	}
}

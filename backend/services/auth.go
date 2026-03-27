package services

import (
	"backend/middleware"
	"backend/models"
	"backend/repository"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

var (
	ErrorNotFound          = errors.New("user not found")
	ErrorInvalidCredential = errors.New("password is not correct")
	ErrorUserExists        = errors.New("user already exists")
)

const (
	argonMemory  = 64 * 1024
	Threads      = 4
	timeCost     = 2
	argonSaltLen = 16
	argonKeyLen  = 32
)

type argon2Configuration struct {
	HashRaw    []byte
	Salt       []byte
	TimeCost   uint32
	MemoryCost uint32
	Threads    uint8
	KeyLength  uint32
}

type authServices struct {
	repo      repository.AuthRepository
	secretKey string
}

type AuthServices interface {
	Login(models.LoginRequest) (models.LoginResponse, error)
	Register(models.User) error
	GetUserByID(int) (models.User, error)
}

func NewAuthServices(repo repository.AuthRepository, secretKey string) AuthServices {
	return &authServices{repo: repo, secretKey: secretKey}
}

func (au *authServices) Login(user models.LoginRequest) (models.LoginResponse, error) {
	authUser, err := au.repo.FindByUserName(user.UserName)
	if authUser == nil {
		return models.LoginResponse{}, ErrorNotFound
	}
	if err != nil {
		return models.LoginResponse{}, err
	}

	comparePassword, err := verifyPassword(user.Password, authUser.Password)
	if err != nil {
		return models.LoginResponse{}, err
	}
	if !comparePassword {
		return models.LoginResponse{}, ErrorInvalidCredential
	}

	generatedToken, err := middleware.GenerateJWT(uint(authUser.ID), au.secretKey)
	if err != nil {
		return models.LoginResponse{}, err
	}

	return models.LoginResponse{AccessToken: generatedToken}, nil
}

func (au *authServices) Register(user models.User) error {
	User, _ := au.repo.FindByUserName(user.UserName)
	if User != nil {
		return ErrorUserExists
	}

	hashedPassword, err := hashPassword(user.Password)
	if err != nil {
		return err
	}

	user.Password = hashedPassword
	err = au.repo.CreateUser(&user)
	if err != nil {
		return err
	}

	return nil
}

func (au *authServices) GetUserByID(userID int) (models.User, error) {
	result, err := au.repo.GetUserByID(userID)
	if result == nil {
		return models.User{}, ErrorNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	return *result, nil
}

func verifyPassword(providedPassword, storedPassword string) (bool, error) {
	providedConfig, err := parseArgonHash(storedPassword)
	if err != nil {
		return false, fmt.Errorf("hash parsing failed: %w", err)
	}

	computedHash := argon2.IDKey(
		[]byte(providedPassword),
		providedConfig.Salt,
		providedConfig.TimeCost,
		providedConfig.MemoryCost,
		providedConfig.Threads,
		providedConfig.KeyLength,
	)

	match := subtle.ConstantTimeCompare(providedConfig.HashRaw, computedHash) == 1
	return match, nil
}

func parseArgonHash(encodedHash string) (*argon2Configuration, error) {
	components := strings.Split(encodedHash, "$")
	if len(components) != 6 {
		return nil, errors.New("invalid hash format structure")
	}

	if !strings.HasPrefix(components[1], "argon2id") {
		return nil, errors.New("unsupported hash type")
	}

	var version int
	fmt.Sscanf(components[2], "v=%d", &version)

	config := &argon2Configuration{}
	fmt.Sscanf(components[3], "m=%d,t=%d,p=%d", &config.MemoryCost, &config.TimeCost, &config.Threads)

	salt, err := base64.RawStdEncoding.DecodeString(components[4])
	if err != nil {
		return nil, err
	}
	config.Salt = salt

	hash, err := base64.RawStdEncoding.DecodeString(components[5])
	if err != nil {
		return nil, err
	}
	config.HashRaw = hash
	config.KeyLength = uint32(len(hash))

	return config, nil
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey(
		[]byte(password), salt,
		timeCost, argonMemory, Threads, argonKeyLen,
	)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encodedHash := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, timeCost, Threads,
		b64Salt, b64Hash,
	)

	return encodedHash, nil
}

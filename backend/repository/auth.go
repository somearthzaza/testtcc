package repository

import (
	"backend/models"

	"gorm.io/gorm"
)

type authRepository struct {
	db *gorm.DB
}

type AuthRepository interface {
	FindByUserName(user string) (*models.User, error)
	CreateUser(user *models.User) error
	GetUserByID(userID int) (*models.User, error)
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{db: db}
}

func (re *authRepository) FindByUserName(user string) (*models.User, error) {
	var authUser models.User
	result := re.db.Where("username = ?", user).First(&authUser)
	if result.Error != nil {
		return nil, result.Error
	}
	return &authUser, nil
}

func (re *authRepository) CreateUser(user *models.User) error {
	return re.db.Create(user).Error
}

func (re *authRepository) GetUserByID(userID int) (*models.User, error) {
	var user models.User
	result := re.db.Where("id = ?", userID).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

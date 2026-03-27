package models

import (
	"time"
)

type User struct {
	ID       int    `gorm:"not null" json:"ID"`
	UserName string `gorm:"column:username;not null" json:"username"`
	Password string `gorm:"column:password;not null" json:"-"`
}

func (tb User) TableName() string {
	return "user"
}

type LoginRequest struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken  string
	RefreshToken string
	exp          time.Time
}

type RegisterRequest struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

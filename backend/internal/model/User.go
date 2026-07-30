package model

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model

	Username        string `json:"username" gorm:"unique;not null"`
	Email           string `json:"email" gorm:"unique;not null"`
	Password        string `json:"password" gorm:"not null"`
	FirstName       string `json:"firstname" gorm:"not null"`
	LastName        string `json:"lastname" gorm:"not null"`
	ProfileImageURL string `json:"profile_image_url"`
	Role            Role   `json:"role" gorm:"not null"`
	IsActive        bool   `json:"is_active" gorm:"default:true"`
	Tasks           []Task `json:"tasks" gorm:"foreignKey:AssigneeID"`
}

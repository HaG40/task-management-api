package model

import (
	"gorm.io/gorm"
)

type Workspace struct {
	gorm.Model
	Name        string `json:"name" gorm:"not_null"`
	Description string `json:"description"`
	OwnerID     uint   `json:"owner_id" gorm:"not null"`
	Owner       User   `json:"owner" gorm:"foreignKey:OwnerID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
}

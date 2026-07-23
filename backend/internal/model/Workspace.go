package model

import (
	"gorm.io/gorm"
)

type Workspace struct {
	gorm.Model
	Name        string    `json:"name" gorm:"not null"`
	Description string    `json:"description"`
	Projects    []Project `json:"projects"`
	Tasks       []Task    `json:"tasks"`
}

package model

import (
	"time"

	"gorm.io/gorm"
)

type Project struct {
	gorm.Model

	WorkspaceID uint          `json:"workspace_id" gorm:"not null"`
	Workspace   Workspace     `json:"workspace" gorm:"foreignKey:WorkspaceID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Name        string        `json:"name" gorm:"not null"`
	Description string        `json:"description"`
	Status      ProjectStatus `json:"status" gorm:"not null;default:0"`
	StartDate   time.Time     `json:"start_date"`
	EndDate     time.Time     `json:"end_date"`
	Tasks       []Task        `json:"tasks"`
}

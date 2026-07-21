package model

import (
	"time"

	"gorm.io/gorm"
)

type ProjectStatus int

const (
	Active ProjectStatus = iota
	Archived
	Completed
)

type Project struct {
	gorm.Model

	WorkspaceID uint          `json:"workspace_id" gorm:"not_null"`
	Workspace   Workspace     `json:"workspace" gorm:"foreignkey:WorkspaceID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Name        string        `json:"name" gorm:"not_null"`
	Description string        `json:"description"`
	Status      ProjectStatus `json:"status" gorm:"not_null"`
	StartDate   time.Time     `json:"start_date"`
	EndDate     time.Time     `json:"end_date"`
}

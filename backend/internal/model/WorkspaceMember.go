package model

import (
	"gorm.io/gorm"
)

type WorkspaceMember struct {
	gorm.Model
	WorkspaceID uint      `json:"workspace_id" gorm:"not null"`
	Workspace   Workspace `json:"workspace" gorm:"foreignKey:WorkspaceID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	UserID      uint      `json:"user_id" gorm:"not null"`
	User        User      `json:"user" gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Role        Role      `json:"role" gorm:"not null"`
}

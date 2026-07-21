package model

import (
	"time"

	"gorm.io/gorm"
)

type WorkspaceMember struct {
	gorm.Model
	WorkspaceID uint
	UserID      uint
	Role        Role
	JoinedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}
